package subq

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestAskLive(t *testing.T) {
	if os.Getenv("SUBQ_LIVE_TEST") == "" {
		t.Skip("set SUBQ_LIVE_TEST=1 with SUBQ_API_KEY to run the live SubQ Savant check")
	}
	client, err := NewClient("")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	answer, err := Ask(ctx, client, "Explain what an SMTP relay is in one clear sentence.")
	if err != nil {
		t.Fatalf("Ask: %v", err)
	}
	if answer == "" {
		t.Fatal("empty answer from SubQ Savant")
	}
	t.Logf("SubQ Savant (%s): %s", DefaultModel, answer)
}
