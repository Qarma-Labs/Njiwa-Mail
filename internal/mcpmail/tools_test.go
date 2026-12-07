package mcpmail

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestRunExitsBeforeHandshakeWhenEnvMissing(t *testing.T) {
	t.Setenv("NJIWA_MAIL_URL", "")
	t.Setenv("NJIWA_MAIL_API_KEY", "")
	err := Run(context.Background())
	if err == nil {
		t.Fatal("expected missing env to fail before the MCP handshake")
	}

	t.Setenv("NJIWA_MAIL_URL", "https://mail.example.com")
	t.Setenv("NJIWA_MAIL_API_KEY", "")
	if err := Run(context.Background()); err == nil {
		t.Fatal("expected missing API key to fail")
	}

	t.Setenv("NJIWA_MAIL_URL", "")
	t.Setenv("NJIWA_MAIL_API_KEY", "dmk_sbx_test")
	if err := Run(context.Background()); err == nil {
		t.Fatal("expected missing URL to fail")
	}

	t.Setenv("NJIWA_MAIL_URL", "https://mail.example.com/v1")
	t.Setenv("NJIWA_MAIL_API_KEY", "dmk_sbx_test")
	if err := Run(context.Background()); err == nil {
		t.Fatal("expected a URL with a path to fail before the handshake")
	}
}

func TestToolsForwardAuthIdempotencyAndErrors(t *testing.T) {
	var (
		gotMethod string
		gotPath   string
		gotAuth   string
		gotIdem   string
		gotQuery  string
		gotBody   []byte
	)
	status := 202
	response := `{"id":"6f1c2d0e-3b52-4d49-9a43-7d1f0c5e8a11","status":"queued"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotIdem = r.Header.Get("Idempotency-Key")
		gotQuery = r.URL.RawQuery
		b, _ := io.ReadAll(r.Body)
		gotBody = b
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(srv.Close)

	session := connect(t, srv)
	names := map[string]bool{}
	for tool, err := range session.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		names[tool.Name] = true
		if tool.Description == "" || !containsAll(tool.Description, "Idempotency-Key", "reuse", "submitted", "Sandbox keys") {
			t.Errorf("tool %s description missing the send rules: %s", tool.Name, tool.Description)
		}
	}
	want := []string{
		"send_email", "send_batch", "get_email", "cancel_email", "verify_addresses",
		"upsert_contact", "delete_contact", "list_lists", "list_suppressions",
		"add_suppression", "remove_suppression", "list_inbound", "get_inbound",
	}
	if len(names) != len(want) {
		t.Fatalf("tools = %v", names)
	}
	for _, name := range want {
		if !names[name] {
			t.Errorf("missing tool %s", name)
		}
	}

	res := call(t, session, "send_email", map[string]any{
		"idempotency_key": "evt-login-1",
		"from":            "noreply@notify.example.com",
		"to":              "user@example.org",
		"template":        "otp",
		"variables":       map[string]any{"code": "482913", "expires_in_minutes": 5},
	})
	if res.IsError {
		t.Fatalf("send_email tool error: %s", textOf(t, res))
	}
	if gotMethod != http.MethodPost || gotPath != "/v1/emails" {
		t.Fatalf("send path = %s %s", gotMethod, gotPath)
	}
	if gotAuth != "Bearer dmk_sbx_testkey" {
		t.Fatalf("authorization = %q", gotAuth)
	}
	if gotIdem != "evt-login-1" {
		t.Fatalf("idempotency key = %q", gotIdem)
	}
	var sent map[string]any
	if err := json.Unmarshal(gotBody, &sent); err != nil {
		t.Fatal(err)
	}
	if _, ok := sent["idempotency_key"]; ok {
		t.Fatalf("idempotency key leaked into the body: %s", gotBody)
	}
	if sent["to"] != "user@example.org" || sent["template"] != "otp" {
		t.Fatalf("body = %s", gotBody)
	}
	assertJSON(t, textOf(t, res), response)

	status = 200
	response = `{"results":[{"index":0,"id":"6f1c2d0e-3b52-4d49-9a43-7d1f0c5e8a11","status":202,"state":"queued"}]}`
	res = call(t, session, "send_batch", map[string]any{
		"messages": []any{map[string]any{
			"idempotency_key": "evt-batch-1",
			"from":            "noreply@notify.example.com",
			"to":              "a@example.org",
			"template":        "account-notice",
		}},
	})
	if res.IsError {
		t.Fatalf("send_batch tool error: %s", textOf(t, res))
	}
	if gotMethod != http.MethodPost || gotPath != "/v1/emails/batch" {
		t.Fatalf("batch path = %s %s", gotMethod, gotPath)
	}
	if gotIdem != "" {
		t.Fatalf("batch must put the key on each item, header = %q", gotIdem)
	}
	var batch struct {
		Messages []struct {
			Key string `json:"idempotency_key"`
			To  string `json:"to"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(gotBody, &batch); err != nil {
		t.Fatal(err, string(gotBody))
	}
	if len(batch.Messages) != 1 || batch.Messages[0].Key != "evt-batch-1" || batch.Messages[0].To != "a@example.org" {
		t.Fatalf("batch body = %s", gotBody)
	}

	status = 200
	response = `{"id":"6f1c2d0e-3b52-4d49-9a43-7d1f0c5e8a11","status":"queued","attempts":0}`
	res = call(t, session, "get_email", map[string]any{"id": "6f1c2d0e-3b52-4d49-9a43-7d1f0c5e8a11"})
	if res.IsError {
		t.Fatalf("get_email tool error: %s", textOf(t, res))
	}
	if gotMethod != http.MethodGet || gotPath != "/v1/emails/6f1c2d0e-3b52-4d49-9a43-7d1f0c5e8a11" {
		t.Fatalf("get path = %s %s", gotMethod, gotPath)
	}
	if gotAuth != "Bearer dmk_sbx_testkey" {
		t.Fatalf("authorization = %q", gotAuth)
	}
	got := textOf(t, res)
	assertJSON(t, got, response)
	if containsAny(got, "user@example.org", `"html"`, `"text"`, `"recipient"`) {
		t.Fatalf("get_email invented a recipient or body: %s", got)
	}

	status = 403
	response = `{"error":{"code":"missing_scope","message":"emails:send_raw is required"}}`
	res = call(t, session, "send_email", map[string]any{
		"idempotency_key": "evt-raw-1",
		"from":            "noreply@notify.example.com",
		"to":              "user@example.org",
		"subject":         "Hello",
		"text":            "Hi",
	})
	if !res.IsError {
		t.Fatal("403 should be a tool error")
	}
	if !containsAll(textOf(t, res), "missing_scope", "403") {
		t.Fatalf("403 error text = %s", textOf(t, res))
	}

	status = 409
	response = `{"error":{"code":"idempotency_conflict"}}`
	res = call(t, session, "send_email", map[string]any{
		"idempotency_key": "evt-login-1",
		"from":            "noreply@notify.example.com",
		"to":              "other@example.org",
		"template":        "otp",
	})
	if !res.IsError {
		t.Fatal("409 should be a tool error")
	}
	if !containsAll(textOf(t, res), "idempotency_conflict", "409") {
		t.Fatalf("409 error text = %s", textOf(t, res))
	}

	status = 409
	response = `{"error":{"code":"not_cancellable","message":"submission already started"}}`
	res = call(t, session, "cancel_email", map[string]any{"id": "6f1c2d0e-3b52-4d49-9a43-7d1f0c5e8a11"})
	if !res.IsError {
		t.Fatal("cancel 409 should be a tool error")
	}
	if gotMethod != http.MethodPost || gotPath != "/v1/emails/6f1c2d0e-3b52-4d49-9a43-7d1f0c5e8a11/cancel" {
		t.Fatalf("cancel path = %s %s", gotMethod, gotPath)
	}
	if !containsAll(textOf(t, res), "not_cancellable", "409") {
		t.Fatalf("cancel error text = %s", textOf(t, res))
	}

	status = 200
	response = `{"items":[],"has_more":false,"limit":10,"offset":5}`
	res = call(t, session, "list_inbound", map[string]any{"q": "invoice", "limit": 10, "offset": 5})
	if res.IsError {
		t.Fatalf("list_inbound tool error: %s", textOf(t, res))
	}
	if gotMethod != http.MethodGet || gotPath != "/v1/inbound" {
		t.Fatalf("inbound path = %s %s", gotMethod, gotPath)
	}
	if gotQuery != "limit=10&offset=5&q=invoice" {
		t.Fatalf("query = %q", gotQuery)
	}
	if gotAuth != "Bearer dmk_sbx_testkey" {
		t.Fatalf("authorization = %q", gotAuth)
	}
}

func connect(t *testing.T, srv *httptest.Server) *mcp.ClientSession {
	t.Helper()
	c, err := NewClient(srv.URL, "dmk_sbx_testkey", srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "njiwa-mail", Version: "test"}, nil)
	Register(server, c)
	serverSide, clientSide := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := server.Connect(ctx, serverSide, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "test"}, nil).Connect(ctx, clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func call(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool %s: %v", name, err)
	}
	return res
}

func textOf(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if len(res.Content) == 0 {
		t.Fatal("empty tool result")
	}
	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content type %T", res.Content[0])
	}
	return text.Text
}

func assertJSON(t *testing.T, got, want string) {
	t.Helper()
	var a, b any
	if err := json.Unmarshal([]byte(got), &a); err != nil {
		t.Fatalf("result is not JSON: %s", got)
	}
	if err := json.Unmarshal([]byte(want), &b); err != nil {
		t.Fatal(err)
	}
	ab, _ := json.Marshal(a)
	bb, _ := json.Marshal(b)
	if string(ab) != string(bb) {
		t.Fatalf("result %s, want %s", ab, bb)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !strings.Contains(s, p) {
			return false
		}
	}
	return true
}

func containsAny(s string, parts ...string) bool {
	for _, p := range parts {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}
