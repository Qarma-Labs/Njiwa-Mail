package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

// StorageIssue is one mismatch between DATA_DIR and the database.
type StorageIssue struct {
	Kind string `json:"kind"` // orphan_file, missing_file, orphan_spool, missing_spool, leftover_tmp
	Path string `json:"path"`
}

// StorageReport lists files that a crash, a full disk, or a partial restore left behind.
type StorageReport struct {
	Issues []StorageIssue `json:"issues"`
}

func (r StorageReport) OK() bool { return len(r.Issues) == 0 }

// CheckStorage compares attachment and spool files on disk with the database.
// It does not change anything. Missing files are reported so an operator can
// restore them from backup; repair only removes leftovers that have no row.
func (s *Service) CheckStorage(ctx context.Context) (StorageReport, error) {
	var out StorageReport
	if s.Opts.DataDir == "" {
		return out, nil
	}
	knownAttach := map[string]bool{}
	rows, err := s.Pool.Query(ctx, `SELECT storage_path FROM inbound_attachments`)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var rel string
		if err := rows.Scan(&rel); err != nil {
			rows.Close()
			return out, err
		}
		knownAttach[filepath.ToSlash(rel)] = true
		if !s.attachmentPresent(ctx, rel) {
			out.Issues = append(out.Issues, StorageIssue{Kind: "missing_file", Path: rel})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}

	attachRoot := filepath.Join(s.Opts.DataDir, "attachments")
	_ = filepath.WalkDir(attachRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(s.Opts.DataDir, path)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if strings.HasSuffix(rel, ".tmp") {
			out.Issues = append(out.Issues, StorageIssue{Kind: "leftover_tmp", Path: rel})
			return nil
		}
		if !knownAttach[rel] {
			out.Issues = append(out.Issues, StorageIssue{Kind: "orphan_file", Path: rel})
		}
		return nil
	})

	knownSpool := map[string]bool{}
	srows, err := s.Pool.Query(ctx, `SELECT id::text FROM inbound_spool WHERE state IN ('pending','processing','failed')`)
	if err != nil {
		return out, err
	}
	for srows.Next() {
		var id string
		if err := srows.Scan(&id); err != nil {
			srows.Close()
			return out, err
		}
		knownSpool[id] = true
		if _, err := os.Stat(s.SpoolFile(id)); err != nil {
			out.Issues = append(out.Issues, StorageIssue{Kind: "missing_spool", Path: filepath.ToSlash(filepath.Join("spool", id+".eml"))})
		}
	}
	srows.Close()
	if err := srows.Err(); err != nil {
		return out, err
	}

	spoolRoot := filepath.Join(s.Opts.DataDir, "spool")
	entries, _ := os.ReadDir(spoolRoot)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		rel := filepath.ToSlash(filepath.Join("spool", name))
		if strings.HasSuffix(name, ".tmp") {
			out.Issues = append(out.Issues, StorageIssue{Kind: "leftover_tmp", Path: rel})
			continue
		}
		id := strings.TrimSuffix(name, ".eml")
		if id == name || !knownSpool[id] {
			out.Issues = append(out.Issues, StorageIssue{Kind: "orphan_spool", Path: rel})
		}
	}
	return out, nil
}

func (s *Service) attachmentPresent(ctx context.Context, rel string) bool {
	if s.Opts.ObjectStore != nil {
		if _, err := s.Opts.ObjectStore.Get(ctx, rel); err == nil {
			return true
		}
	}
	full, err := attachmentPath(s.Opts.DataDir, rel)
	if err != nil {
		return false
	}
	_, err = os.Stat(full)
	return err == nil
}

// RepairStorage removes orphan files, orphan spool files and leftover temp
// files. Rows whose files are missing are left in place: restore those from
// backup. Returns how many files were removed and the report after the repair.
func (s *Service) RepairStorage(ctx context.Context) (int, StorageReport, error) {
	rep, err := s.CheckStorage(ctx)
	if err != nil {
		return 0, rep, err
	}
	removed := 0
	for _, iss := range rep.Issues {
		switch iss.Kind {
		case "orphan_file", "orphan_spool", "leftover_tmp":
			full, err := attachmentPath(s.Opts.DataDir, iss.Path)
			if err != nil {
				continue
			}
			if err := os.Remove(full); err == nil {
				removed++
			}
		}
	}
	after, err := s.CheckStorage(ctx)
	return removed, after, err
}
