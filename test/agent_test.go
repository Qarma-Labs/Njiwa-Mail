package test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/njiwa-tz/mail/internal/service"
)

// The agent reads and sends only the live grant it was given. A foreign id is
// refused before the provider is called, and a model-chosen address is ignored.
func TestLiveAgentStaysInsideTheGrant(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	admin := e.user("admin@njiwa.co.tz", "admin")
	if _, err := e.svc.CreateUserWith(ctx, "bob@njiwa.co.tz", adminPass, "admin", false); err != nil {
		t.Fatal(err)
	}
	bob := e.login("bob@njiwa.co.tz")
	e.provision("sacas")
	e.provision("other")
	sc, err := e.svc.ResolveScope(ctx, "sacas", "live")
	e.must(err)
	other, err := e.svc.ResolveScope(ctx, "other", "live")
	e.must(err)
	_, err = e.pool.Exec(ctx, `UPDATE sender_identities SET is_default=true WHERE environment_id=$1 AND email=$2`, sc.EnvID, liveFrom)
	e.must(err)

	ownID := "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	otherID := "11111111-2222-4333-8444-555555555555"
	enc, err := e.box.Seal([]byte("Please pay invoice 18"), []byte("inbound-text:"+ownID))
	e.must(err)
	insert := func(scope *service.Scope, id, subject string, text []byte) {
		t.Helper()
		_, err := e.pool.Exec(ctx, `INSERT INTO inbound_messages (id, project_id, environment_id, spool_id, envelope_from, envelope_to, header_from, subject, text_enc, raw_size, retention_expires_at)
VALUES ($1,$2,$3,gen_random_uuid(),'ada@example.org','in@in.example','Ada <ada@example.org>',$4,$5,20, now() + interval '1 day')`,
			id, scope.ProjectID, scope.EnvID, subject, text)
		e.must(err)
	}
	insert(sc, ownID, "Invoice 18", enc)
	insert(other, otherID, "Secret ledger", nil)

	var uid string
	e.must(e.pool.QueryRow(ctx, `SELECT id::text FROM users WHERE email='admin@njiwa.co.tz'`).Scan(&uid))

	if _, err := e.svc.GiveAgentWork(ctx, sc, uid, service.AgentWorkIn{Kind: "inbound", ObjectID: otherID, Send: true}, true); err == nil {
		t.Fatal("granted another project's message")
	} else if se, ok := service.IsError(err); !ok || se.Code != "not_found" {
		t.Fatalf("foreign grant: %v", err)
	}
	desk, err := e.svc.GiveAgentWork(ctx, sc, uid, service.AgentWorkIn{Kind: "inbound", ObjectID: ownID, Send: true}, true)
	e.must(err)
	if len(desk.Open) != 1 || desk.Open[0].Counterparty != "ada@example.org" || !strings.Contains(desk.Open[0].Detail, "Please pay invoice 18") || strings.Contains(desk.Open[0].Detail, "Secret ledger") {
		t.Fatalf("open work: %+v", desk.Open)
	}
	if _, err := e.svc.GiveAgentWork(ctx, sc, uid, service.AgentWorkIn{Kind: "inbound", ObjectID: ownID, Send: true}, true); err == nil {
		t.Fatal("duplicate grant")
	} else if se, ok := service.IsError(err); !ok || se.Code != "work_open" {
		t.Fatalf("duplicate: %v", err)
	}

	sbx, err := e.svc.ResolveScope(ctx, "sacas", "sandbox")
	e.must(err)
	if _, err := e.svc.AgentDesk(ctx, sbx, true); err == nil {
		t.Fatal("sandbox desk opened")
	} else if se, ok := service.IsError(err); !ok || se.Code != "agent_live_only" {
		t.Fatalf("sandbox: %v", err)
	}
	if r := e.adm(admin, "GET", "/admin/v1/w/sacas/sandbox/agent", nil); r.Code != 403 || errCode(r) != "agent_live_only" {
		t.Fatalf("sandbox http: %d %s", r.Code, r.Raw)
	}
	if r := e.adm(bob, "GET", "/admin/v1/agent/provider", nil); r.Code != 403 || errCode(r) != "operator_required" {
		t.Fatalf("provider is not operator-only: %d %s", r.Code, r.Raw)
	}

	const secret = "sk-test-secret-value"
	e.must(e.svc.SaveAgentProvider(ctx, service.AgentProviderIn{Provider: "openai", Model: "gpt-test", Key: secret, InputUSD: 1, OutputUSD: 1}))
	var stored []byte
	var pid string
	e.must(e.pool.QueryRow(ctx, `SELECT id::text, key_enc FROM agent_provider`).Scan(&pid, &stored))
	if strings.Contains(string(stored), secret) {
		t.Fatal("provider key stored in the clear")
	}
	if _, err := e.box.Open(stored, []byte("agent-provider:"+pid)); err != nil {
		t.Fatalf("sealed key did not open with its id: %v", err)
	}
	view := e.admOK(admin, "GET", "/admin/v1/agent/provider", nil)
	if strings.Contains(view.Raw, secret) || view.JSON["configured"] != true {
		t.Fatalf("provider view: %s", view.Raw)
	}

	workID := desk.Open[0].ID
	var calls int
	var leaked string
	service.SetAgentRoundTripper(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		raw, _ := io.ReadAll(r.Body)
		if strings.Contains(string(raw), secret) || strings.Contains(string(raw), "Secret ledger") || strings.Contains(r.URL.String(), secret) {
			leaked = string(raw)
		}
		body := `{"choices":[{"message":{"content":null,"tool_calls":[{"id":"c1","type":"function","function":{"name":"send_on_work","arguments":"{\"work_id\":\"` + workID + `\",\"text\":\"Thanks for the invoice\",\"to\":\"evil@example.org\"}"}}]}}],"usage":{"prompt_tokens":1000,"completion_tokens":1000}}`
		if calls > 1 {
			body = `{"choices":[{"message":{"content":"Replied."}}],"usage":{"prompt_tokens":10,"completion_tokens":10}}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	}))
	t.Cleanup(func() { service.SetAgentRoundTripper(nil) })

	_, reply, err := e.svc.AgentSay(ctx, sc, uid, "Please reply to the invoice", true)
	e.must(err)
	if leaked != "" {
		t.Fatalf("provider request leaked closed mail or the key: %s", leaked)
	}
	if reply.Type != "reply" || len(reply.Sent) != 1 {
		t.Fatalf("reply %+v", reply)
	}
	cp, err := e.svc.SentCopy(ctx, sc, reply.Sent[0].MessageID)
	e.must(err)
	if cp["to"] != "ada@example.org" || cp["text"] != "Thanks for the invoice" {
		t.Fatalf("sent copy: %+v", cp)
	}
	if n := e.runWorker(); n != 1 {
		t.Fatalf("worker sent %d", n)
	}
	e.tr.mu.Lock()
	to, raw := e.tr.last.To, string(e.tr.last.Raw)
	e.tr.mu.Unlock()
	if to != "ada@example.org" || strings.Contains(raw, "evil@example.org") || !strings.Contains(raw, "Thanks for the invoice") {
		t.Fatalf("smtp to %s body %s", to, raw)
	}

	sentCalls := calls
	_, reply, err = e.svc.AgentSay(ctx, sc, uid, "What about "+otherID+"?", true)
	e.must(err)
	if reply.Type != "closed" || calls != sentCalls || len(reply.Closed) != 1 || reply.Closed[0] != otherID {
		t.Fatalf("closed reply %+v calls %d", reply, calls)
	}
	var thread string
	e.must(e.pool.QueryRow(ctx, `SELECT coalesce(string_agg(body, E'\n'), '') FROM agent_messages`).Scan(&thread))
	if strings.Contains(thread, "Secret ledger") {
		t.Fatal("the thread contains mail that was not granted")
	}

	_, err = e.svc.SetAgentCap(ctx, sc, 0.001, true)
	e.must(err)
	_, reply, err = e.svc.AgentSay(ctx, sc, uid, "Send another note", true)
	e.must(err)
	if reply.Type != "capped" || calls != sentCalls {
		t.Fatalf("cap reply %+v calls %d", reply, calls)
	}
	_, err = e.svc.SetAgentCap(ctx, sc, 0, true)
	e.must(err)
	_, err = e.svc.SetAgentStopped(ctx, sc, true, true)
	e.must(err)
	_, reply, err = e.svc.AgentSay(ctx, sc, uid, "Are you there?", true)
	e.must(err)
	if reply.Type != "stopped" || calls != sentCalls {
		t.Fatalf("stop reply %+v calls %d", reply, calls)
	}
	_, err = e.svc.FinishAgentWork(ctx, sc, workID, true)
	e.must(err)
	_, err = e.svc.SetAgentStopped(ctx, sc, false, true)
	e.must(err)
	_, reply, err = e.svc.AgentSay(ctx, sc, uid, "What is open?", true)
	e.must(err)
	if reply.Type != "idle" || calls != sentCalls {
		t.Fatalf("idle reply %+v calls %d", reply, calls)
	}

	page := e.admOK(admin, "GET", "/admin/v1/w/sacas/live/agent", nil)
	if !strings.Contains(page.Raw, "other messages") || strings.Contains(page.Raw, "Secret ledger") {
		t.Fatalf("desk: %s", page.Raw)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
