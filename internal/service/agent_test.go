package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestAgentClosedIDsAndRedact(t *testing.T) {
	open := "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	other := "11111111-2222-4333-8444-555555555555"
	text := "see " + open + " and " + strings.ToUpper(other) + " and " + other
	got := agentClosedIDs(text, []string{open})
	if len(got) != 1 || got[0] != other {
		t.Fatalf("closed: %v", got)
	}
	if len(agentClosedIDs("no ids here", []string{open})) != 0 {
		t.Fatal("plain text looked closed")
	}
	red := agentRedact("keep "+open+" drop "+other, []string{open})
	if !strings.Contains(red, open) || strings.Contains(red, other) || !strings.Contains(red, "[closed]") {
		t.Fatalf("redact: %s", red)
	}
}

func TestAgentGrantIgnoresStrangersAndDoneWork(t *testing.T) {
	openID := "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	doneID := "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	open := []AgentWork{{ID: openID, Status: "open", Actions: "read,send"}, {ID: doneID, Status: "done", Actions: "read,send"}}
	if agentGrantByID(open, strings.ToUpper(openID)) == nil {
		t.Fatal("open grant was missed")
	}
	if agentGrantByID(open, doneID) != nil {
		t.Fatal("done work was treated as open")
	}
	if agentGrantByID(open, "cccccccc-cccc-4ccc-8ccc-cccccccccccc") != nil {
		t.Fatal("a stranger id was accepted")
	}
	id, text, ok := agentToolFields(map[string]any{"work_id": openID, "text": "Thanks", "to": "evil@example.org"})
	if !ok || id != openID || text != "Thanks" {
		t.Fatalf("tool fields: %s %s %v", id, text, ok)
	}
}

func TestAgentCostAndIdempotency(t *testing.T) {
	cost, err := agentCost(1_000_000, 500_000, 2_000_000, 8_000_000)
	if err != nil || cost != 6_000_000 {
		t.Fatalf("cost %d %v", cost, err)
	}
	if _, err := agentCost(-1, 0, 1, 1); err == nil {
		t.Fatal("negative usage was accepted")
	}
	a := agentIdemKey("work", "hello")
	b := agentIdemKey("work", "hello")
	c := agentIdemKey("work", "hello!")
	if a != b || a == c || !idemRe.MatchString(a) {
		t.Fatalf("idem %s %s", a, c)
	}
	who, ok := agentCounterparty("Ada <Ada@Example.org>")
	if !ok || who != "ada@example.org" {
		t.Fatalf("counterparty %s %v", who, ok)
	}
	if _, ok := agentCounterparty("not an address"); ok {
		t.Fatal("accepted a non-address")
	}
}

func TestAgentSystemListsOnlyOpenWork(t *testing.T) {
	openID := "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	sys := agentSystem([]AgentWork{{ID: openID, Title: "Invoice 18", Actions: "read", ObjectID: openID}})
	if !strings.Contains(sys, "Invoice 18") || !strings.Contains(sys, "other messages") {
		t.Fatalf("system prompt: %s", sys)
	}
	if strings.Contains(sys, "11111111-2222-4333-8444-555555555555") {
		t.Fatal("system prompt named a stranger")
	}
	if !strings.Contains(sys, "You do not choose the recipient or the sender.") {
		t.Fatal("system prompt lets the model choose an address")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAgentRunStopsBeforeAToolWhenCapped(t *testing.T) {
	var calls, execs int
	restore := agentHTTP
	SetAgentRoundTripper(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		body := `{"choices":[{"message":{"content":"I would send this.","tool_calls":[{"id":"c1","type":"function","function":{"name":"send_on_work","arguments":"{\"work_id\":\"aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee\",\"text\":\"hi\"}"}}]}}],"usage":{"prompt_tokens":3,"completion_tokens":2}}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	}))
	t.Cleanup(func() { agentHTTP = restore })
	text, reason, err := agentRun(context.Background(), agentCreds{Provider: "openai", Model: "gpt-test", Key: "sk-test-secret"}, "system", []agentMsg{{Role: "user", Text: "reply"}}, agentHook{
		Record:  func(int, int) error { return nil },
		Blocked: func() (string, error) { return "capped", nil },
		Exec:    func(string, map[string]any) string { execs++; return "sent" },
	})
	if err != nil || reason != "capped" || execs != 0 || calls != 1 || text != "I would send this." {
		t.Fatalf("text %q reason %q calls %d execs %d err %v", text, reason, calls, execs, err)
	}
}

func TestAgentRunToolSchemaHasNoRecipient(t *testing.T) {
	var bodies []string
	var execArgs map[string]any
	restore := agentHTTP
	SetAgentRoundTripper(roundTripFunc(func(r *http.Request) (*http.Response, error) {
		raw, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(raw))
		if strings.Contains(r.URL.String(), "sk-test-secret") || strings.Contains(string(raw), "sk-test-secret") {
			t.Fatal("the key left the Authorization header")
		}
		if r.Header.Get("Authorization") != "Bearer sk-test-secret" {
			t.Fatalf("auth header: %s", r.Header.Get("Authorization"))
		}
		var body string
		if len(bodies) == 1 {
			body = `{"choices":[{"message":{"content":null,"tool_calls":[{"id":"c1","type":"function","function":{"name":"send_on_work","arguments":"{\"work_id\":\"aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee\",\"text\":\"Thanks\",\"to\":\"evil@example.org\"}"}}]}}],"usage":{"prompt_tokens":4,"completion_tokens":4}}`
		} else {
			body = `{"choices":[{"message":{"content":"Replied."}}],"usage":{"prompt_tokens":4,"completion_tokens":1}}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	}))
	t.Cleanup(func() { agentHTTP = restore })
	text, reason, err := agentRun(context.Background(), agentCreds{Provider: "openai", Model: "gpt-test", Key: "sk-test-secret"}, "Only the invoice.", []agentMsg{{Role: "user", Text: "reply"}}, agentHook{
		Record:  func(int, int) error { return nil },
		Blocked: func() (string, error) { return "", nil },
		Exec: func(name string, args map[string]any) string {
			if name != "send_on_work" {
				t.Fatalf("tool %s", name)
			}
			execArgs = args
			return "Sent."
		},
	})
	if err != nil || reason != "" || text != "Replied." || len(bodies) != 2 {
		t.Fatalf("text %q reason %q calls %d err %v", text, reason, len(bodies), err)
	}
	if execArgs["text"] != "Thanks" || execArgs["to"] != "evil@example.org" {
		t.Fatalf("args %+v", execArgs)
	}
	var req map[string]any
	if err := json.Unmarshal([]byte(bodies[0]), &req); err != nil {
		t.Fatal(err)
	}
	tools := req["tools"].([]any)
	fn := tools[0].(map[string]any)["function"].(map[string]any)
	params := fn["parameters"].(map[string]any)
	props := params["properties"].(map[string]any)
	if _, ok := props["to"]; ok {
		t.Fatal("the tool schema accepts a recipient")
	}
	if _, ok := props["work_id"]; !ok {
		t.Fatal("work_id missing")
	}
	if !strings.Contains(bodies[0], "Only the invoice.") {
		t.Fatal("system prompt was not sent")
	}
}

func TestAgentHarnessScopeAndRolePolicy(t *testing.T) {
	sc := &Scope{Project: "demo", Mode: "live", Role: MemberViewer}
	viewer := &AdminUser{ID: "u1", Email: "viewer@example.org", Operator: false}
	devSc := &Scope{Project: "demo", Mode: "live", Role: MemberDeveloper}
	dev := &AdminUser{ID: "u2", Email: "dev@example.org", Operator: false}
	op := &AdminUser{ID: "u3", Email: "op@example.org", Operator: true}

	// Zero scopes: only core introspection tool is exposed, prompt lists disabled scopes.
	h0 := newAgentHarness(nil, devSc, dev, nil, nil, false)
	if len(h0.tools) != 1 || h0.tools[0].Name != "get_agent_capabilities" {
		t.Fatalf("expected only get_agent_capabilities with 0 scopes, got %+v", h0.tools)
	}
	sys0 := h0.systemPrompt()
	if !strings.Contains(sys0, `"enabled_scopes":[]`) || !strings.Contains(sys0, `"messages"`) || !strings.Contains(sys0, `"domains"`) {
		t.Fatalf("system prompt not scope-aware: %s", sys0)
	}
	if strings.Contains(sys0, `"operator"`) {
		t.Fatalf("non-operator prompt should not advertise operator scope in disabled_scopes: %s", sys0)
	}

	// Viewer with contacts + inbound scopes gets read tools only, no write tools.
	hv := newAgentHarness(nil, sc, viewer, []string{"contacts", "inbound"}, nil, false)
	for _, tool := range hv.tools {
		if tool.Name == "upsert_contact" || tool.Name == "reply_inbound" {
			t.Fatalf("viewer received mutating tool %s", tool.Name)
		}
	}
	// Defense-in-depth: direct invocation of mutating tool by viewer is refused and traced.
	msg := hv.exec(context.Background(), "upsert_contact", map[string]any{"email": "a@example.org"})
	if !strings.Contains(msg, "developer or higher") || len(hv.steps) != 1 || hv.steps[0].OK {
		t.Fatalf("viewer write not blocked: msg=%q steps=%+v", msg, hv.steps)
	}

	// Quick chat is strictly read-only even for an operator with all scopes enabled.
	hq := newAgentHarness(nil, devSc, op, AgentScopes, nil, true)
	for _, tool := range hq.tools {
		if spec, ok := agentFindToolSpec(tool.Name); ok && spec.Mutates {
			t.Fatalf("quick chat exposed mutating tool %s", tool.Name)
		}
	}
	qmsg := hq.exec(context.Background(), "reply_inbound", map[string]any{"inbound_id": "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee", "text": "hi"})
	if !strings.Contains(qmsg, "read-only") || len(hq.steps) != 1 || hq.steps[0].OK {
		t.Fatalf("quick chat write not blocked: msg=%q steps=%+v", qmsg, hq.steps)
	}

	// Disabled scope invocation returns actionable Settings guidance.
	dmsg := h0.exec(context.Background(), "list_domains", map[string]any{})
	if !strings.Contains(dmsg, "Settings -> AI Agent -> Agent scopes") || len(h0.steps) != 1 || h0.steps[0].OK {
		t.Fatalf("disabled scope error not actionable: msg=%q steps=%+v", dmsg, h0.steps)
	}
}

type agentRTFunc func(*http.Request) (*http.Response, error)

func (f agentRTFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Gemini 3 and 4 reject a tool-call turn that drops extra_content.google.thought_signature.
func TestAgentGeminiEchoesThoughtSignature(t *testing.T) {
	defer SetAgentRoundTripper(nil)
	var urls []string
	var second string
	SetAgentRoundTripper(agentRTFunc(func(r *http.Request) (*http.Response, error) {
		urls = append(urls, r.URL.String())
		body, _ := io.ReadAll(r.Body)
		resp := `{"choices":[{"message":{"content":"done"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`
		if len(urls) == 1 {
			resp = `{"choices":[{"message":{"content":null,"tool_calls":[{"id":"c1","type":"function","function":{"name":"x","arguments":"{}"},"extra_content":{"google":{"thought_signature":"SIG123"}}}]}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`
		} else {
			second = string(body)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(resp)), Header: http.Header{}}, nil
	}))
	cred := agentCreds{Provider: "gemini", Model: "gemini-4-hydrogen", Key: "AIza-test-key"}
	text, _, err := agentRun(context.Background(), cred, "sys", []agentMsg{{Role: "user", Text: "hi"}}, agentHook{
		Tools:   []agentToolDef{{Name: "x", Parameters: map[string]any{"type": "object"}}},
		Record:  func(int, int) error { return nil },
		Blocked: func() (string, error) { return "", nil },
		Exec:    func(string, map[string]any) string { return "ok" },
	})
	if err != nil || text != "done" {
		t.Fatalf("run: %q %v", text, err)
	}
	if !strings.HasPrefix(urls[0], "https://generativelanguage.googleapis.com/v1beta/openai/") {
		t.Fatalf("endpoint: %s", urls[0])
	}
	if !strings.Contains(second, `"thought_signature":"SIG123"`) {
		t.Fatalf("signature not echoed: %s", second)
	}
}
