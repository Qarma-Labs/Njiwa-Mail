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
	if reply.Type != "reply" || calls != sentCalls+1 {
		t.Fatalf("scope-aware reply with 0 scopes failed: %+v calls %d", reply, calls)
	}

	page := e.admOK(admin, "GET", "/admin/v1/w/sacas/live/agent", nil)
	if !strings.Contains(page.Raw, "other messages") || strings.Contains(page.Raw, "Secret ledger") {
		t.Fatalf("desk: %s", page.Raw)
	}
}

// TestAgentGrokAndScopedTools verifies that Grok (xAI) targets api.x.ai,
// scopes enable the corresponding workspace/project/operator tools while keeping
// non-operators from enabling or using the operator scope, and DELETE /agent/messages
// clears the thread.
func TestAgentGrokAndScopedTools(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	op := e.user("op@njiwa.co.tz", "admin")
	if _, err := e.svc.CreateUserWith(ctx, "padmin@njiwa.co.tz", adminPass, "admin", false); err != nil {
		t.Fatal(err)
	}
	padmin := e.login("padmin@njiwa.co.tz")
	e.provision("alpha")
	e.provision("beta")
	e.admOK(op, "POST", "/admin/v1/w/alpha/live/members", map[string]any{"email": "padmin@njiwa.co.tz", "role": "admin"})

	// Non-operator project admin cannot enable the operator scope.
	if r := e.adm(padmin, "PUT", "/admin/v1/w/alpha/live/agent/scopes", map[string]any{"scopes": []string{"domains", "operator"}}); r.Code != 403 || errCode(r) != "operator_required" {
		t.Fatalf("non-operator enabled operator scope: %d %s", r.Code, r.Raw)
	}
	// Non-operator project admin CAN enable workspace scopes (domains, projects, messages, etc.).
	e.admOK(padmin, "PUT", "/admin/v1/w/alpha/live/agent/scopes", map[string]any{"scopes": []string{"domains", "projects"}})

	// Operator configures Grok (xAI) as the AI provider.
	e.admOK(op, "PUT", "/admin/v1/agent/provider", map[string]any{
		"provider": "grok", "model": "grok-3-mini", "key": "xai-test-secret-key", "input_usd": 0.3, "output_usd": 0.5,
	})

	var hitHost string
	var toolResultSeen string
	calls := 0
	service.SetAgentRoundTripper(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		hitHost = r.URL.String()
		raw, _ := io.ReadAll(r.Body)
		if calls == 1 {
			body := `{"choices":[{"message":{"content":null,"tool_calls":[{"id":"c1","type":"function","function":{"name":"list_projects","arguments":"{}"}}]}}],"usage":{"prompt_tokens":10,"completion_tokens":10}}`
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
		}
		toolResultSeen = string(raw)
		body := `{"choices":[{"message":{"content":"You have access to alpha."}}],"usage":{"prompt_tokens":20,"completion_tokens":8}}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	}))
	t.Cleanup(func() { service.SetAgentRoundTripper(nil) })

	// Scoped chat works even with no open work grants, hits api.x.ai, and list_projects
	// returns only alpha (not beta) for padmin.
	res := e.admOK(padmin, "POST", "/admin/v1/w/alpha/live/agent/messages", map[string]any{"text": "Which projects can I see?"})
	if hitHost != "https://api.x.ai/v1/chat/completions" {
		t.Fatalf("grok hit wrong endpoint: %q", hitHost)
	}
	if !strings.Contains(toolResultSeen, "alpha") || strings.Contains(toolResultSeen, `"beta"`) {
		t.Fatalf("list_projects leaked unauthorized project or missed alpha: %s", toolResultSeen)
	}
	if !strings.Contains(res.Raw, "You have access to alpha.") {
		t.Fatalf("expected agent reply in desk: %s", res.Raw)
	}

	// Clearing the thread starts a fresh chat.
	cleared := e.admOK(padmin, "DELETE", "/admin/v1/w/alpha/live/agent/messages", nil)
	if msgs, _ := cleared.JSON["messages"].([]any); len(msgs) != 0 {
		t.Fatalf("thread not cleared: %s", cleared.Raw)
	}

	// Quick chat runs independently without adding to agent_messages or requiring work grants.
	calls = 0
	service.SetAgentRoundTripper(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body := `{"choices":[{"message":{"content":"Quick answer from Grok."}}],"usage":{"prompt_tokens":5,"completion_tokens":5}}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	}))
	quick := e.admOK(padmin, "POST", "/admin/v1/w/alpha/live/agent/quick", map[string]any{
		"messages": []map[string]string{{"role": "user", "text": "Hello quick chat"}},
	})
	if !strings.Contains(quick.Raw, "Quick answer from Grok.") {
		t.Fatalf("quick chat reply missing: %s", quick.Raw)
	}
	if n := e.count(`SELECT count(*) FROM agent_messages`); n != 0 {
		t.Fatalf("quick chat polluted main agent_messages thread: %d", n)
	}
}

// TestAgentScopedHarnessEndToEnd verifies that the agent is fully scope-aware with
// 0 scopes enabled (never dead-ending with "idle"), executes scoped read/write tools
// with step traces and audit logs, enforces project isolation, and keeps quick chat
// strictly read-only.
func TestAgentScopedHarnessEndToEnd(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	op := e.user("harness-op@njiwa.co.tz", "admin")
	e.provision("mainproj")
	e.provision("otherproj")

	sc, err := e.svc.ResolveScope(ctx, "mainproj", "live")
	e.must(err)
	otherSc, err := e.svc.ResolveScope(ctx, "otherproj", "live")
	e.must(err)
	_, err = e.pool.Exec(ctx, `UPDATE sender_identities SET is_default=true WHERE environment_id=$1 AND email=$2`, sc.EnvID, liveFrom)
	e.must(err)

	ownInbound := "aaaaaaaa-1111-4222-8333-444444444444"
	otherInbound := "bbbbbbbb-1111-4222-8333-444444444444"
	enc, err := e.box.Seal([]byte("Need help with DNS"), []byte("inbound-text:"+ownInbound))
	e.must(err)
	_, err = e.pool.Exec(ctx, `INSERT INTO inbound_messages (id, project_id, environment_id, spool_id, envelope_from, envelope_to, header_from, subject, text_enc, raw_size, retention_expires_at)
VALUES ($1,$2,$3,gen_random_uuid(),'client@example.org','in@in.example','Client <client@example.org>','DNS Help',$4,20, now() + interval '1 day')`,
		ownInbound, sc.ProjectID, sc.EnvID, enc)
	e.must(err)
	_, err = e.pool.Exec(ctx, `INSERT INTO inbound_messages (id, project_id, environment_id, spool_id, envelope_from, envelope_to, header_from, subject, text_enc, raw_size, retention_expires_at)
VALUES ($1,$2,$3,gen_random_uuid(),'secret@other.org','in@in.example','Secret <secret@other.org>','Other Project',NULL,20, now() + interval '1 day')`,
		otherInbound, otherSc.ProjectID, otherSc.EnvID)
	e.must(err)

	e.admOK(op, "PUT", "/admin/v1/agent/provider", map[string]any{
		"provider": "openai", "model": "gpt-4o-mini", "key": "sk-harness-secret-key", "input_usd": 0.15, "output_usd": 0.6,
	})

	// 1. With 0 scopes enabled, chatting still calls the LLM with a scope-aware manifest
	// and can run get_agent_capabilities (no "idle" dead-end).
	var zeroPrompt string
	zeroCalls := 0
	service.SetAgentRoundTripper(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		zeroCalls++
		raw, _ := io.ReadAll(r.Body)
		if zeroCalls == 1 {
			zeroPrompt = string(raw)
			body := `{"choices":[{"message":{"content":null,"tool_calls":[{"id":"c0","type":"function","function":{"name":"get_agent_capabilities","arguments":"{}"}}]}}],"usage":{"prompt_tokens":10,"completion_tokens":8}}`
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
		}
		body := `{"choices":[{"message":{"content":"No scopes are enabled yet. Enable scopes in Settings."}}],"usage":{"prompt_tokens":12,"completion_tokens":10}}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	}))
	t.Cleanup(func() { service.SetAgentRoundTripper(nil) })

	r0 := e.admOK(op, "POST", "/admin/v1/w/mainproj/live/agent/messages", map[string]any{"text": "What can you access?"})
	if !strings.Contains(zeroPrompt, `\"enabled_scopes\":[]`) || !strings.Contains(zeroPrompt, `\"disabled_scopes\"`) {
		t.Fatalf("missing scope manifest in prompt: %s", zeroPrompt)
	}
	if !strings.Contains(r0.Raw, "get_agent_capabilities") || strings.Contains(r0.Raw, `"type":"idle"`) {
		t.Fatalf("expected step trace and no idle reply: %s", r0.Raw)
	}

	// 2. Enable contacts + inbound scopes; run upsert_contact and reply_inbound, and verify
	// cross-project inbound reply is refused.
	e.admOK(op, "PUT", "/admin/v1/w/mainproj/live/agent/scopes", map[string]any{"scopes": []string{"contacts", "inbound"}})
	var toolOutputs []string
	stepCalls := 0
	service.SetAgentRoundTripper(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		stepCalls++
		raw, _ := io.ReadAll(r.Body)
		if stepCalls > 1 {
			toolOutputs = append(toolOutputs, string(raw))
		}
		switch stepCalls {
		case 1:
			body := `{"choices":[{"message":{"content":null,"tool_calls":[{"id":"t1","type":"function","function":{"name":"upsert_contact","arguments":"{\"email\":\"newcontact@example.org\",\"name\":\"New Contact\"}"}},{"id":"t2","type":"function","function":{"name":"reply_inbound","arguments":"{\"inbound_id\":\"` + ownInbound + `\",\"text\":\"We checked your DNS.\"}"}},{"id":"t3","type":"function","function":{"name":"reply_inbound","arguments":"{\"inbound_id\":\"` + otherInbound + `\",\"text\":\"Should fail\"}"}}]}}],"usage":{"prompt_tokens":20,"completion_tokens":20}}`
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
		default:
			body := `{"choices":[{"message":{"content":"Saved contact and replied to client."}}],"usage":{"prompt_tokens":30,"completion_tokens":10}}`
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
		}
	}))

	r1 := e.admOK(op, "POST", "/admin/v1/w/mainproj/live/agent/messages", map[string]any{"text": "Save newcontact@example.org and reply to DNS Help"})
	if !strings.Contains(r1.Raw, "upsert_contact") || !strings.Contains(r1.Raw, "reply_inbound") {
		t.Fatalf("missing tool step traces in desk: %s", r1.Raw)
	}
	if len(toolOutputs) == 0 || !strings.Contains(toolOutputs[0], "not in this live environment") {
		t.Fatalf("cross-project inbound reply was not refused: %v", toolOutputs)
	}
	if n := e.count(`SELECT count(*) FROM audit_log WHERE action='agent.tool.upsert_contact'`); n != 1 {
		t.Fatalf("expected 1 upsert_contact audit log, got %d", n)
	}
	if n := e.count(`SELECT count(*) FROM audit_log WHERE action='agent.tool.reply_inbound'`); n != 1 {
		t.Fatalf("expected 1 reply_inbound audit log, got %d", n)
	}

	// 3. Quick chat can list contacts (returning steps) but refuses upsert_contact.
	qCalls := 0
	var qToolSeen string
	service.SetAgentRoundTripper(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		qCalls++
		raw, _ := io.ReadAll(r.Body)
		if qCalls == 1 {
			body := `{"choices":[{"message":{"content":null,"tool_calls":[{"id":"q1","type":"function","function":{"name":"list_contacts","arguments":"{}"}},{"id":"q2","type":"function","function":{"name":"upsert_contact","arguments":"{\"email\":\"blocked@example.org\"}"}}]}}],"usage":{"prompt_tokens":10,"completion_tokens":10}}`
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
		}
		qToolSeen = string(raw)
		body := `{"choices":[{"message":{"content":"Found 1 contact; writes require the workbench."}}],"usage":{"prompt_tokens":15,"completion_tokens":10}}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	}))

	qRes := e.admOK(op, "POST", "/admin/v1/w/mainproj/live/agent/quick", map[string]any{
		"messages": []map[string]string{{"role": "user", "text": "List contacts and add blocked@example.org"}},
	})
	if !strings.Contains(qToolSeen, "n***@example.org") || !strings.Contains(qToolSeen, "read-only in quick chat") {
		t.Fatalf("quick chat tool enforcement unexpected: %s", qToolSeen)
	}
	if !strings.Contains(qRes.Raw, "list_contacts") {
		t.Fatalf("quick chat response missing steps trace: %s", qRes.Raw)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
