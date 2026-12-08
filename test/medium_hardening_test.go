package test

import (
	"context"
	"net"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/njiwa-tz/mail/internal/service"
)

func TestMFADisableRateLimitAndSessionAccuracy(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	s1 := e.user("mfa-rl@njiwa.co.tz", "admin")
	secret, recovery := e.enrol(s1)
	// Create a second session (after MFA enrollment).
	r2 := e.loginWith("mfa-rl@njiwa.co.tz", totpCode(t, secret, 1))
	if r2.Code != 200 {
		t.Fatalf("second login: %d %s", r2.Code, r2.Raw)
	}
	s2 := session{cookie: strings.SplitN(r2.Hdr.Get("Set-Cookie"), ";", 2)[0], csrf: str(r2.JSON, "csrf_token")}

	// Repeated wrong passwords on MFADisable are rate-limited (429).
	throttled := false
	for i := 0; i < 15; i++ {
		r := e.adm(s2, "POST", "/admin/v1/auth/mfa/disable", map[string]any{"password": "wrong-password", "code": recovery[0]})
		if r.Code == 429 {
			throttled = true
			break
		}
	}
	if !throttled {
		t.Fatal("MFADisable password attempts were not rate-limited")
	}

	// Reset the rate bucket and perform a valid disable from s2:
	// s2 stays valid, s1 is revoked, and GET /admin/v1/auth/sessions lists only s2.
	_, err := e.pool.Exec(ctx, `DELETE FROM rate_limit_buckets`)
	e.must(err)
	e.admOK(s2, "POST", "/admin/v1/auth/mfa/disable", map[string]any{"password": adminPass, "code": recovery[0]})

	if r := e.adm(s1, "GET", "/admin/v1/auth/me", nil); r.Code != 401 {
		t.Fatalf("other session stayed valid after MFADisable: %d", r.Code)
	}
	e.admOK(s2, "GET", "/admin/v1/auth/me", nil)
	sessList := items(e.admOK(s2, "GET", "/admin/v1/auth/sessions", nil))
	if len(sessList) != 1 {
		t.Fatalf("expected 1 live session after MFADisable, got %d: %v", len(sessList), sessList)
	}

	// Even if a stale session row with an outdated auth_version exists in DB,
	// ListSessions / MySessions must not report it as active.
	_, err = e.pool.Exec(ctx, `INSERT INTO sessions(token_hash, user_id, ip, user_agent, auth_version, expires_at)
SELECT decode('deadbeef','hex'), id, '1.2.3.4', 'stale', auth_version - 1, now() + interval '1 hour' FROM users WHERE email='mfa-rl@njiwa.co.tz'`)
	e.must(err)
	sessList = items(e.admOK(s2, "GET", "/admin/v1/auth/sessions", nil))
	if len(sessList) != 1 {
		t.Fatalf("stale auth_version session leaked into MySessions: %d %v", len(sessList), sessList)
	}
}

func TestSSEStreamDisconnectsOnRevocation(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	op := e.user("op@njiwa.co.tz", "admin")
	uid, err := e.svc.CreateUserWith(ctx, "stream-user@njiwa.co.tz", adminPass, "admin", false)
	e.must(err)
	u := e.login("stream-user@njiwa.co.tz")
	e.provision("stream-proj")
	e.admOK(op, "POST", "/admin/v1/w/stream-proj/sandbox/members", map[string]any{"email": "stream-user@njiwa.co.tz", "role": "viewer"})

	// Long StreamMax so the stream only terminates early if auth re-validation fires.
	e.srv.StreamMax = 5 * time.Second
	e.srv.StreamPoll = 50 * time.Millisecond
	e.h = e.srv.App()

	// Remove the user's membership shortly after the stream opens.
	go func() {
		time.Sleep(150 * time.Millisecond)
		_ = e.adm(op, "DELETE", "/admin/v1/w/stream-proj/sandbox/members/"+uid, nil)
	}()

	start := time.Now()
	r := e.adm(u, "GET", "/admin/v1/w/stream-proj/sandbox/inbox/stream", nil)
	elapsed := time.Since(start)
	if r.Code != 200 || !strings.Contains(r.Raw, `"code":"unauthenticated"`) {
		t.Fatalf("expected unauthenticated stream termination, got %d %q", r.Code, r.Raw)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("stream did not close promptly after membership removal (took %v)", elapsed)
	}
}

func TestAssigneeMembershipAndOriginNullRejection(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	e.svc.Opts.FormsEnabled = true
	e.svc.Opts.ChatEnabled = true

	op := e.user("op@njiwa.co.tz", "admin")
	devID, err := e.svc.CreateUserWith(ctx, "dev@njiwa.co.tz", adminPass, "admin", false)
	e.must(err)
	outsiderID, err := e.svc.CreateUserWith(ctx, "outsider@njiwa.co.tz", adminPass, "admin", false)
	e.must(err)
	dev := e.login("dev@njiwa.co.tz")

	e.provision("proj-a")
	e.admOK(op, "POST", "/admin/v1/w/proj-a/sandbox/members", map[string]any{"email": "dev@njiwa.co.tz", "role": "developer"})

	// Create a form with an explicit allowed origin.
	formID := str(e.admOK(op, "POST", "/admin/v1/w/proj-a/sandbox/forms", map[string]any{
		"name":            "Contact",
		"allowed_origins": []string{"https://app.example.com"},
	}).JSON, "id")

	// Origin: null and malformed Origin must fail closed with 403 origin_not_allowed.
	for _, badOrigin := range []string{"null", "not-a-url"} {
		r := e.raw("POST", "/v1/forms/"+formID, map[string]string{"Origin": badOrigin}, map[string]any{"message": "hi"})
		if r.Code != 403 || errCode(r) != "origin_not_allowed" {
			t.Fatalf("form accepted Origin=%q: %d %s", badOrigin, r.Code, r.Raw)
		}
	}
	// Legitimate origin succeeds.
	sub := e.raw("POST", "/v1/forms/"+formID, map[string]string{"Origin": "https://app.example.com"}, map[string]any{"email": "visitor@example.org", "message": "hello"})
	if sub.Code != 200 && sub.Code != 201 && sub.Code != 202 {
		t.Fatalf("form legitimate submit: %d %s", sub.Code, sub.Raw)
	}
	subID := str(sub.JSON, "id")

	// Assigning a form submission to a non-member user must fail (400), while a member succeeds.
	if r := e.adm(dev, "PATCH", "/admin/v1/w/proj-a/sandbox/forms/submissions/"+subID, map[string]any{"assigned_to": outsiderID}); r.Code != 400 {
		t.Fatalf("form assigned to non-member: %d %s", r.Code, r.Raw)
	}
	e.admOK(dev, "PATCH", "/admin/v1/w/proj-a/sandbox/forms/submissions/"+subID, map[string]any{"assigned_to": devID})

	// Create a chat widget with an explicit allowed origin.
	widgetID := str(e.admOK(op, "POST", "/admin/v1/w/proj-a/sandbox/chat/widgets", map[string]any{
		"name":            "Support",
		"allowed_origins": []string{"https://app.example.com"},
	}).JSON, "id")

	// Origin: null must fail closed on chat too.
	if r := e.raw("POST", "/v1/chat/"+widgetID+"/conversations", map[string]string{"Origin": "null"}, map[string]any{"message": "hi"}); r.Code != 403 || errCode(r) != "origin_not_allowed" {
		t.Fatalf("chat accepted Origin=null: %d %s", r.Code, r.Raw)
	}
	conv := e.raw("POST", "/v1/chat/"+widgetID+"/conversations", map[string]string{"Origin": "https://app.example.com"}, map[string]any{"message": "hello"})
	if conv.Code != 200 && conv.Code != 201 {
		t.Fatalf("chat legitimate start: %d %s", conv.Code, conv.Raw)
	}
	convID := str(conv.JSON, "conversation_id")
	if convID == "" {
		convID = str(conv.JSON, "id")
	}

	// Assigning a chat conversation to a non-member must fail (400), while a member succeeds.
	if r := e.adm(dev, "PATCH", "/admin/v1/w/proj-a/sandbox/chat/conversations/"+convID, map[string]any{"assigned_to": outsiderID}); r.Code != 400 {
		t.Fatalf("chat assigned to non-member: %d %s", r.Code, r.Raw)
	}
	e.admOK(dev, "PATCH", "/admin/v1/w/proj-a/sandbox/chat/conversations/"+convID, map[string]any{"assigned_to": devID})
}

func TestDNSOAuthCallbackRechecksProjectRole(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	e.svc.Opts.PublicURL = "https://mail.example.com"
	e.svc.Opts.DNSOAuth = service.DNSOAuth{
		ClientID:     "cf-client",
		ClientSecret: "cf-secret",
		AuthURL:      "https://dash.cloudflare.com/oauth2/auth",
		TokenURL:     "https://dash.cloudflare.com/oauth2/token",
	}

	op := e.user("op@njiwa.co.tz", "admin")
	adminID, err := e.svc.CreateUserWith(ctx, "padmin@njiwa.co.tz", adminPass, "admin", false)
	e.must(err)
	padmin := e.login("padmin@njiwa.co.tz")

	e.provision("dns-proj")
	e.admOK(op, "POST", "/admin/v1/w/dns-proj/sandbox/members", map[string]any{"email": "padmin@njiwa.co.tz", "role": "admin"})

	// Start DNS OAuth while the user is a project admin.
	start := e.admOK(padmin, "POST", "/admin/v1/w/dns-proj/sandbox/dns/oauth/start", map[string]any{})
	authURL, err := url.Parse(str(start.JSON, "url"))
	e.must(err)
	state := authURL.Query().Get("state")
	if state == "" {
		t.Fatalf("missing OAuth state in %s", start.Raw)
	}

	// Demote the user to developer before the OAuth callback arrives.
	e.admOK(op, "PATCH", "/admin/v1/w/dns-proj/sandbox/members/"+adminID, map[string]any{"role": "developer"})

	cb := e.adm(padmin, "GET", "/admin/v1/dns/oauth/callback?code=fake-code&state="+url.QueryEscape(state), nil)
	if cb.Code != 302 || !strings.Contains(cb.Hdr.Get("Location"), "insufficient_role") {
		t.Fatalf("demoted user completed DNS OAuth: %d %v", cb.Code, cb.Hdr)
	}
}

func TestPublicIPUsesNetguardRanges(t *testing.T) {
	blocked := []string{
		"0.0.0.0", "0.0.0.1", "127.0.0.1", "10.0.0.1", "169.254.169.254",
		"100.64.0.1", "::1", "::ffff:127.0.0.1", "::ffff:10.0.0.1",
		"64:ff9b::1.2.3.4", "64:ff9b:1::1", "100::1", "fc00::1", "fe80::1",
	}
	for _, s := range blocked {
		if service.PublicIP(net.ParseIP(s)) {
			t.Errorf("PublicIP(%q) = true, want false", s)
		}
	}
	allowed := []string{"8.8.8.8", "1.1.1.1", "2606:4700:4700::1111"}
	for _, s := range allowed {
		if !service.PublicIP(net.ParseIP(s)) {
			t.Errorf("PublicIP(%q) = false, want true", s)
		}
	}
}
