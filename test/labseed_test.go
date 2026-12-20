package test

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/njiwa-tz/mail/scripts/labseed"
)

func TestLabSeedRecipientFind(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	admin := e.user("admin@njiwa.co.tz", "admin")
	e.provision("sacas")
	var pid, eid string
	e.must(e.pool.QueryRow(ctx, `SELECT e.project_id::text, e.id::text FROM environments e JOIN projects p ON p.id=e.project_id WHERE p.name='sacas' AND e.mode='sandbox'`).Scan(&pid, &eid))
	e.must(labseed.Insert(ctx, e.pool, e.box, pid, eid, 3))

	found := e.admOK(admin, "GET", wsBase+"/messages?recipient="+url.QueryEscape("u2@example.org"), nil)
	got := items(found)
	if len(got) != 1 || str(got[0], "subject") != "Perf note 2" {
		t.Fatalf("Find by seeded recipient: %s", found.Raw)
	}
	search := e.admOK(admin, "GET", wsBase+"/search?q="+url.QueryEscape("u2@example.org"), nil)
	if !containsLabel(search, "Perf note 2") {
		t.Fatalf("search by seeded recipient: %s", search.Raw)
	}
}

func containsLabel(r resp, label string) bool {
	items, _ := r.JSON["items"].([]any)
	for _, item := range items {
		row, _ := item.(map[string]any)
		if strings.Contains(str(row, "label"), label) {
			return true
		}
	}
	return false
}
