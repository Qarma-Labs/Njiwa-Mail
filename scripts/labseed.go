// Command labseed inserts lab messages whose recipient hashes match the app.
//
//	DATABASE_URL=... ENCRYPTION_KEY=... HMAC_KEY=... go run scripts/labseed.go -project perf -mode live -n 10000
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/njiwa-tz/mail/internal/config"
	"github.com/njiwa-tz/mail/internal/db"
	"github.com/njiwa-tz/mail/internal/secure"
	"github.com/njiwa-tz/mail/scripts/labseed"
)

func main() {
	project := flag.String("project", "perf", "project name")
	mode := flag.String("mode", "live", "sandbox or live")
	n := flag.Int("n", 10000, "number of messages")
	flag.Parse()
	if err := run(*project, *mode, *n); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(project, mode string, n int) error {
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	box, err := secure.New(cfg.EncryptionKey, cfg.HMACKey)
	if err != nil {
		return err
	}
	var projectID, envID string
	err = pool.QueryRow(ctx, `SELECT p.id::text, e.id::text FROM projects p JOIN environments e ON e.project_id=p.id WHERE p.name=$1 AND e.mode=$2`, project, mode).Scan(&projectID, &envID)
	if err != nil {
		return fmt.Errorf("project %s/%s: %w", project, mode, err)
	}
	if err := labseed.Insert(ctx, pool, box, projectID, envID, n); err != nil {
		return err
	}
	fmt.Printf("seeded %d messages for %s/%s\n", n, project, mode)
	return nil
}
