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
