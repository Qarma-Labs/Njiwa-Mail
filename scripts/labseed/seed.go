// Package labseed inserts lab messages with the same recipient hash the app uses.
package labseed

import (
	"context"
	"fmt"

	"github.com/njiwa-tz/mail/internal/db"
	"github.com/njiwa-tz/mail/internal/secure"
	"github.com/njiwa-tz/mail/internal/service"
)

// RecipientHash is the app's recipient fingerprint: normalize the address the
// same way Find does, then call Box.MAC. Lab seeds must use this instead of
// hashing the address themselves.
func RecipientHash(box *secure.Box, email string) []byte {
	normalized, ok := service.NormalizeEmail(email)
	if !ok {
		normalized = email
	}
	return box.MAC("recipient", []byte(normalized))
}

// Insert writes n submitted messages for one project environment. Recipients
// are u1@example.org through uN@example.org, subjects "Perf note N".
func Insert(ctx context.Context, pool *db.DB, box *secure.Box, projectID, envID string, n int) error {
	if n < 1 {
		return fmt.Errorf("n must be at least 1")
	}
	for i := 1; i <= n; i++ {
		email := fmt.Sprintf("u%d@example.org", i)
		_, err := pool.Exec(ctx, `INSERT INTO messages (
  id, project_id, environment_id, template, template_version, state,
  recipient_hash, request_hmac, idempotency_key, expires_at,
  sender, recipient_masked, subject, source, created_at, updated_at
) VALUES (
  gen_random_uuid(), $1, $2, 'otp', 1, 'submitted',
  $3, $4, $5, now() + interval '1 day',
  'noreply@example.com', $6, $7, 'api', now() - ($8 || ' seconds')::interval, now()
)`, projectID, envID, RecipientHash(box, email), box.MAC("request", []byte(fmt.Sprintf("lab-%d", i))),
			fmt.Sprintf("lab-%d", i), email, fmt.Sprintf("Perf note %d", i), fmt.Sprint(i))
		if err != nil {
			return fmt.Errorf("insert message %d: %w", i, err)
		}
	}
	return nil
}
