package test

import (
	"context"
	"net/netip"
	"testing"

	"github.com/njiwa-tz/mail/internal/api"
)

// TestClientIPAntiSpoofing verifies that:
//  1. With TrustProxy=true and no TrustedProxies, X-Forwarded-For is walked
//     right-to-left (using the rightmost entry added by the proxy), so a client
//     cannot spoof its IP by prepending an allowlisted IP in X-Forwarded-For.
//  2. With TrustedProxies configured, X-Forwarded-For is only trusted when the
//     immediate peer is in TrustedProxies, and known proxy hops are stripped
//     from the right.
func TestClientIPAntiSpoofing(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	k := e.provision("ip-guard")
	// Restrict the sandbox key to 203.0.113.50 only.
	var keyID string
	e.must(e.pool.QueryRow(ctx, `SELECT ak.id::text FROM api_keys ak JOIN environments env ON env.id=ak.environment_id
		JOIN projects p ON p.id=env.project_id WHERE p.name='ip-guard' AND env.mode='sandbox' LIMIT 1`).Scan(&keyID))
	_, err := e.pool.Exec(ctx, `UPDATE api_keys SET ip_allowlist = ARRAY['203.0.113.50/32'] WHERE id=$1`, keyID)
	e.must(err)

	// Case 1: TrustProxy=true, no TrustedProxies (single-proxy mode -> rightmost IP).
	srv1 := &api.Server{Svc: e.svc, MaxBodyBytes: 32 * 1024, TrustProxy: true}
	e.h = srv1.App()

	// Client prepends allowed IP 203.0.113.50, real proxy appends attacker IP 198.51.100.9.
	r := e.raw("POST", "/v1/emails", map[string]string{
		"Authorization":   "Bearer " + k.sbx,
		"Idempotency-Key": idem("xff-spoof-1"),
		"X-Forwarded-For": "203.0.113.50, 198.51.100.9",
	}, otpBody(testRcpt))
	if r.Code != 403 || errCode(r) != "ip_not_allowed" {
		t.Fatalf("spoofed XFF bypassed allowlist: %d %s", r.Code, r.Raw)
	}
	// Legitimate client 203.0.113.50 as the rightmost entry succeeds.
	r = e.raw("POST", "/v1/emails", map[string]string{
		"Authorization":   "Bearer " + k.sbx,
		"Idempotency-Key": idem("xff-ok-1"),
		"X-Forwarded-For": "198.51.100.9, 203.0.113.50",
	}, otpBody(testRcpt))
	if r.Code != 202 {
		t.Fatalf("legitimate rightmost IP refused: %d %s", r.Code, r.Raw)
	}

	// Case 2: TrustedProxies configured. Fiber test peer is 0.0.0.0.
	// If peer is NOT in TrustedProxies, X-Forwarded-For must be completely ignored.
	srv2 := &api.Server{
		Svc:            e.svc,
		MaxBodyBytes:   32 * 1024,
		TrustProxy:     true,
		TrustedProxies: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")},
	}
	e.h = srv2.App()
	r = e.raw("POST", "/v1/emails", map[string]string{
		"Authorization":   "Bearer " + k.sbx,
		"Idempotency-Key": idem("xff-untrusted-peer"),
		"X-Forwarded-For": "203.0.113.50",
	}, otpBody(testRcpt))
	if r.Code != 403 || errCode(r) != "ip_not_allowed" {
		t.Fatalf("XFF from untrusted peer bypassed allowlist: %d %s", r.Code, r.Raw)
	}

	// If peer IS in TrustedProxies (0.0.0.0/8 for fiber.Test + 10.0.0.0/8 proxy chain),
	// strip trusted proxy hops from the right and stop at the first untrusted IP.
	srv3 := &api.Server{
		Svc:            e.svc,
		MaxBodyBytes:   32 * 1024,
		TrustedProxies: []netip.Prefix{netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("10.0.0.0/8")},
	}
	e.h = srv3.App()
	// Chain: spoofed 203.0.113.50, real attacker 198.51.100.7, internal proxy 10.1.2.3 -> must resolve to 198.51.100.7 (403).
	r = e.raw("POST", "/v1/emails", map[string]string{
		"Authorization":   "Bearer " + k.sbx,
		"Idempotency-Key": idem("xff-chain-spoof"),
		"X-Forwarded-For": "203.0.113.50, 198.51.100.7, 10.1.2.3",
	}, otpBody(testRcpt))
	if r.Code != 403 || errCode(r) != "ip_not_allowed" {
		t.Fatalf("multi-hop spoofed XFF bypassed allowlist: %d %s", r.Code, r.Raw)
	}
	// Chain: real client 203.0.113.50, internal proxy 10.1.2.3 -> must resolve to 203.0.113.50 (202).
	r = e.raw("POST", "/v1/emails", map[string]string{
		"Authorization":   "Bearer " + k.sbx,
		"Idempotency-Key": idem("xff-chain-ok"),
		"X-Forwarded-For": "203.0.113.50, 10.1.2.3",
	}, otpBody(testRcpt))
	if r.Code != 202 {
		t.Fatalf("multi-hop legitimate IP refused: %d %s", r.Code, r.Raw)
	}
}

// TestPasswordResetHardeningAndRetention verifies IP throttling, disabled-sender
// skipping, single active token per user, disabled-user refusal, audit logging,
// and retention cleanup of expired auth tokens.
func TestPasswordResetHardeningAndRetention(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	e.svc.Opts.PublicURL = "https://mail.example.com"
	e.provision("reset-proj")
	op := e.user("op@njiwa.co.tz", "admin")
	_, err := e.svc.CreateUserWith(ctx, "alice@njiwa.co.tz", adminPass, "admin", false)
	e.must(err)

	// Disabled live sender must not be used for reset mail.
	_, err = e.pool.Exec(ctx, `UPDATE sender_identities SET disabled_at = now()`)
	e.must(err)
	e.must(e.svc.RequestPasswordResetFrom(ctx, "alice@njiwa.co.tz", "198.51.100.1"))
	if n := e.count(`SELECT count(*) FROM password_resets`); n != 0 {
		t.Fatalf("reset created with disabled sender: %d", n)
	}
	_, err = e.pool.Exec(ctx, `UPDATE sender_identities SET disabled_at = NULL`)
	e.must(err)

	// Re-requesting a reset invalidates the previous token (only 1 row kept per user).
	e.must(e.svc.RequestPasswordResetFrom(ctx, "alice@njiwa.co.tz", "198.51.100.2"))
	e.must(e.svc.RequestPasswordResetFrom(ctx, "alice@njiwa.co.tz", "198.51.100.3"))
	if n := e.count(`SELECT count(*) FROM password_resets`); n != 1 {
		t.Fatalf("expected 1 active reset token for user, got %d", n)
	}

	// Extract the latest reset token from the queued message's sealed payload.
	var msgID string
	var sealed []byte
	e.must(e.pool.QueryRow(ctx, `SELECT id::text, payload_enc FROM messages ORDER BY created_at DESC LIMIT 1`).Scan(&msgID, &sealed))
	plain, err := e.box.Open(sealed, []byte(msgID))
	e.must(err)
	tok := resetToken(string(plain))
	if tok == "" {
		t.Fatalf("reset token not found in payload: %s", string(plain))
	}

	// Too-short password must fail WITHOUT consuming the token.
	if r := e.raw("POST", "/admin/v1/auth/reset", nil, map[string]any{"token": tok, "password": "short"}); r.Code != 400 {
		t.Fatalf("short password status: %d %s", r.Code, r.Raw)
	}
	if n := e.count(`SELECT count(*) FROM password_resets`); n != 1 {
		t.Fatal("failed password validation consumed reset token")
	}

	// Disabled user cannot complete password reset.
	var aliceID string
	e.must(e.pool.QueryRow(ctx, `SELECT id::text FROM users WHERE email='alice@njiwa.co.tz'`).Scan(&aliceID))
	e.admOK(op, "PATCH", "/admin/v1/users/"+aliceID, map[string]any{"disabled": true})
	if r := e.raw("POST", "/admin/v1/auth/reset", nil, map[string]any{"token": tok, "password": "brand-new-password-123!"}); r.Code != 400 {
		t.Fatalf("disabled user reset succeeded: %d %s", r.Code, r.Raw)
	}
	// Re-enable alice, issue a fresh reset, and verify success + audit entry.
	e.admOK(op, "PATCH", "/admin/v1/users/"+aliceID, map[string]any{"disabled": false})
	e.must(e.svc.RequestPasswordResetFrom(ctx, "alice@njiwa.co.tz", "198.51.100.4"))
	e.must(e.pool.QueryRow(ctx, `SELECT id::text, payload_enc FROM messages ORDER BY created_at DESC LIMIT 1`).Scan(&msgID, &sealed))
	plain, err = e.box.Open(sealed, []byte(msgID))
	e.must(err)
	tok2 := resetToken(string(plain))
	if tok2 == "" {
		t.Fatalf("reset token 2 not found in payload: %s", string(plain))
	}

	if r := e.raw("POST", "/admin/v1/auth/reset", nil, map[string]any{"token": tok2, "password": "brand-new-password-123!"}); r.Code != 200 {
		t.Fatalf("reset failed: %d %s", r.Code, r.Raw)
	}
	if n := e.count(`SELECT count(*) FROM audit_log WHERE action='auth.password_reset'`); n != 1 {
		t.Fatalf("expected auth.password_reset audit entry, got %d", n)
	}

	// IP throttling on /admin/v1/auth/forgot returns 429 after limit.
	throttled := false
	for i := 0; i < 15; i++ {
		r := e.raw("POST", "/admin/v1/auth/forgot", nil, map[string]any{"email": "nobody@njiwa.co.tz"})
		if r.Code == 429 {
			throttled = true
			break
		}
	}
	if !throttled {
		t.Fatal("forgot-password endpoint was not IP rate-limited")
	}

	// IP throttling on /admin/v1/auth/reset returns 429 after limit.
	throttledReset := false
	for i := 0; i < 25; i++ {
		r := e.raw("POST", "/admin/v1/auth/reset", nil, map[string]any{"token": "invalid-token", "password": "brand-new-password-123!"})
		if r.Code == 429 {
			throttledReset = true
			break
		}
	}
	if !throttledReset {
		t.Fatal("reset-password endpoint was not IP rate-limited")
	}

	// RunRetention purges expired password_resets, sso_states, and sso_pending.
	_, err = e.pool.Exec(ctx, `INSERT INTO password_resets(token_hash, user_id, expires_at) VALUES (decode('010203','hex'), $1, now() - interval '1 hour')`, aliceID)
	e.must(err)
	_, err = e.pool.Exec(ctx, `INSERT INTO sso_pending(token_hash, user_id, expires_at) VALUES (decode('040506','hex'), $1, now() - interval '1 hour')`, aliceID)
	e.must(err)
	_, err = e.svc.RunRetention(ctx)
	e.must(err)
	if n := e.count(`SELECT count(*) FROM password_resets`); n != 0 {
		t.Fatalf("expired password_resets not purged: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM sso_pending`); n != 0 {
		t.Fatalf("expired sso_pending not purged: %d", n)
	}
}
