package test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestStorageCheckFindsOrphansAndRepairRemovesThem(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	e.provision("sacas")
	e.admOK(e.user("admin@njiwa.co.tz", "admin"), "POST", "/admin/v1/inbound-addresses", map[string]any{"project": "sacas", "mode": "live", "local_part": "support"})
	addr := e.listener("127.0.0.0/8")
	to := "support@" + inDomain
	e.must(smtpSend(addr, "asha@customer.example", []string{to}, inboundMail(to)))
	e.process()

	var rel string
	e.must(e.pool.QueryRow(ctx, `SELECT storage_path FROM inbound_attachments`).Scan(&rel))
	full := filepath.Join(e.svc.Opts.DataDir, rel)
	if _, err := os.Stat(full); err != nil {
		t.Fatalf("stored attachment: %v", err)
	}

	orphan := filepath.Join(e.svc.Opts.DataDir, "attachments", "orphan-file", "x")
	e.must(os.MkdirAll(filepath.Dir(orphan), 0o700))
	e.must(os.WriteFile(orphan, []byte("leftover"), 0o600))
	tmp := full + ".tmp"
	e.must(os.WriteFile(tmp, []byte("partial"), 0o600))
	spoolOrphan := filepath.Join(e.svc.Opts.DataDir, "spool", "00000000-0000-4000-8000-000000000099.eml")
	e.must(os.MkdirAll(filepath.Dir(spoolOrphan), 0o700))
	e.must(os.WriteFile(spoolOrphan, []byte("From: x\r\n\r\n"), 0o600))

	rep, err := e.svc.CheckStorage(ctx)
	e.must(err)
	kinds := map[string]int{}
	for _, iss := range rep.Issues {
		kinds[iss.Kind]++
	}
	if kinds["orphan_file"] < 1 || kinds["leftover_tmp"] < 1 || kinds["orphan_spool"] < 1 {
		t.Fatalf("check missed leftovers: %+v", rep.Issues)
	}

	n, after, err := e.svc.RepairStorage(ctx)
	e.must(err)
	if n < 3 {
		t.Fatalf("removed %d leftovers", n)
	}
	if !after.OK() {
		t.Fatalf("repair left issues: %+v", after.Issues)
	}
	if _, err := os.Stat(full); err != nil {
		t.Fatal("repair removed a live attachment")
	}

	e.must(os.Remove(full))
	missing, err := e.svc.CheckStorage(ctx)
	e.must(err)
	found := false
	for _, iss := range missing.Issues {
		if iss.Kind == "missing_file" && iss.Path == rel {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing attachment not reported: %+v", missing.Issues)
	}
	_, still, err := e.svc.RepairStorage(ctx)
	e.must(err)
	if still.OK() {
		t.Fatal("repair must not hide a missing attachment")
	}
}

func TestBackupRefusesDatabaseOnlyCopy(t *testing.T) {
	script := filepath.Join("..", "scripts", "backup.sh")
	if _, err := os.Stat(script); err != nil {
		t.Skip(err)
	}
	cmd := exec.Command("sh", script, t.TempDir()+"/out")
	cmd.Env = append(os.Environ(), "DATABASE_URL=postgres://invalid", "DATA_DIR=", "DATA_VOLUME=", "BACKUP_DB_ONLY=")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("backup without DATA_DIR succeeded: %s", out)
	}
	if !strings.Contains(string(out), "database dump alone is not a complete backup") {
		t.Fatalf("unexpected refusal: %s", out)
	}
}
