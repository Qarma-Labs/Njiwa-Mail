package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Official endpoints only. A saved key cannot be pointed at another host.
const (
	agentOpenAIURL    = "https://api.openai.com/v1/chat/completions"
	agentGrokURL      = "https://api.x.ai/v1/chat/completions"
	agentGeminiURL    = "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions"
	agentSubQURL      = "https://api.subq.ai/v1/chat/completions"
	agentAnthropicURL = "https://api.anthropic.com/v1/messages"
	agentToolDesc     = "Send plain text to the person on one open work item whose actions include send. You do not choose the recipient or the sender."
)

func agentNoRedirect(*http.Request, []*http.Request) error { return errors.New("redirect") }

// agentHTTP is the provider client. Tests replace it so a call never leaves the machine.
var agentHTTP = &http.Client{Timeout: 45 * time.Second, CheckRedirect: agentNoRedirect}

// SetAgentRoundTripper replaces the provider client. Tests use it.
func SetAgentRoundTripper(rt http.RoundTripper) {
	if rt == nil {
		agentHTTP = &http.Client{Timeout: 45 * time.Second, CheckRedirect: agentNoRedirect}
		return
	}
	agentHTTP = &http.Client{Timeout: 45 * time.Second, Transport: rt, CheckRedirect: agentNoRedirect}
}

type agentMsg struct {
	Role string
	Text string
}

type agentCall struct {
	ID   string
	Name string
	Args map[string]any
	// Extra is provider metadata that must be echoed back unchanged on the next
	// request. Gemini puts its thought signature here (extra_content.google).
	Extra json.RawMessage
}

type agentToolDef struct {
	Name        string
	Description string
	Parameters  map[string]any
}

type agentStep struct {
	Text  string
	Calls []agentCall
	In    int
	Out   int
}

type agentHook struct {
	Tools   []agentToolDef
	Record  func(in, out int) error
	Blocked func() (string, error)
	Exec    func(name string, args map[string]any) string
}

type agentProviderError struct {
	Status int
	// Detail is the provider's own error message (never the key), shortened.
	Detail string
}

// agentErrDetail pulls error.message out of a provider error body.
// Gemini's OpenAI-compatible endpoint wraps errors in a JSON array ([{ "error": ... }]).
func agentErrDetail(raw []byte) string {
	trimmed := strings.TrimSpace(string(raw))
	if strings.HasPrefix(trimmed, "[") {
		var arr []json.RawMessage
		if json.Unmarshal([]byte(trimmed), &arr) == nil && len(arr) > 0 {
			raw = arr[0]
		}
	}
	var v struct {
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(raw, &v) != nil || len(v.Error) == 0 {
		if len(raw) > 200 {
			raw = raw[:200]
		}
		return strings.TrimSpace(string(raw))
	}
	var e struct {
		Message string `json:"message"`
	}
	msg := ""
	if json.Unmarshal(v.Error, &e) == nil {
		msg = e.Message
	} else {
		var s string
		_ = json.Unmarshal(v.Error, &s)
		msg = s
	}
	msg = strings.TrimSpace(msg)
	if len(msg) > 240 {
		msg = msg[:240]
	}
	return msg
}

func (e *agentProviderError) Error() string {
	if e.Status > 0 {
		if e.Detail != "" {
			return fmt.Sprintf("provider status %d: %s", e.Status, e.Detail)
		}
		return fmt.Sprintf("provider status %d", e.Status)
	}
	return "provider"
}

func agentToolParameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"work_id": map[string]any{"type": "string"},
			"text":    map[string]any{"type": "string"},
		},
		"required":             []string{"work_id", "text"},
		"additionalProperties": false,
	}
}

func defaultAgentTools(tools []agentToolDef) []agentToolDef {
	if len(tools) > 0 {
		return tools
	}
	return []agentToolDef{{
		Name:        agentToolName,
		Description: agentToolDesc,
		Parameters:  agentToolParameters(),
	}}
}

// agentMaxTokens is the reply cap. Gemini counts thinking tokens against it, and
// Gemini 3 and 4 cannot turn thinking off, so it needs far more room.
func agentMaxTokens(provider string) int {
	if provider == "gemini" || provider == "subq" {
		return 8192
	}
	return 1200
}

func agentOpenAIEndpoint(provider string) string {
	switch provider {
	case "grok":
		return agentGrokURL
	case "gemini":
		return agentGeminiURL
	case "subq":
		return agentSubQURL
	default:
		return agentOpenAIURL
	}
}

func agentNormalize(history []agentMsg) ([]agentMsg, error) {
	var out []agentMsg
	for _, m := range history {
		text := strings.TrimSpace(m.Text)
		if len(text) > 2000 {
			text = strings.ToValidUTF8(text[:2000], "")
		}
		if text == "" {
			continue
		}
		role := "assistant"
		if m.Role == "user" || m.Role == "member" {
			role = "user"
		}
		if len(out) > 0 && out[len(out)-1].Role == role {
			out[len(out)-1].Text += "\n" + text
			continue
		}
		out = append(out, agentMsg{Role: role, Text: text})
	}
	for len(out) > 0 && out[0].Role != "user" {
		out = out[1:]
	}
	if len(out) == 0 {
		return nil, errors.New("no user message")
	}
	return out, nil
}

func agentRun(ctx context.Context, cred agentCreds, system string, history []agentMsg, hook agentHook) (string, string, error) {
	msgs, err := agentNormalize(history)
	if err != nil {
		return "", "", err
	}
	if hook.Tools == nil {
		hook.Tools = defaultAgentTools(nil)
	}
	switch cred.Provider {
	case "anthropic":
		return agentRunAnthropic(ctx, cred, system, msgs, hook)
	case "openai", "grok", "gemini", "subq":
		return agentRunOpenAI(ctx, cred, system, msgs, hook)
	default:
		return "", "", errors.New("provider")
	}
}

func agentPing(ctx context.Context, cred agentCreds) (int, int, error) {
	var step agentStep
	var err error
	switch cred.Provider {
	case "anthropic":
		step, err = agentOnceAnthropic(ctx, cred, "Reply with the single word ready.", []anthMsg{{Role: "user", Content: "ready"}}, nil, 16)
	case "openai", "grok", "gemini", "subq":
		maxTok := 16
		if cred.Provider == "gemini" || cred.Provider == "subq" {
			maxTok = 256
		}
		step, err = agentOnceOpenAI(ctx, cred, "Reply with the single word ready.", []oaiMsg{{Role: "user", Content: "ready"}}, nil, maxTok)
	default:
		err = errors.New("provider")
	}
	if err != nil {
		return 0, 0, err
	}
	return step.In, step.Out, nil
}

func agentRunOpenAI(ctx context.Context, cred agentCreds, system string, history []agentMsg, hook agentHook) (string, string, error) {
	var conv []oaiMsg
	conv = append(conv, oaiMsg{Role: "system", Content: system})
	for _, m := range history {
		conv = append(conv, oaiMsg{Role: m.Role, Content: m.Text})
	}
	for round := 0; round < 6; round++ {
		step, err := agentOnceOpenAI(ctx, cred, "", conv, hook.Tools, agentMaxTokens(cred.Provider))
		if err != nil {
			return "", "", err
		}
		if err := hook.Record(step.In, step.Out); err != nil {
			return "", "", err
		}
		if len(step.Calls) == 0 {
			return step.Text, "", nil
		}
		reason, err := hook.Blocked()
		if err != nil || reason != "" {
			return step.Text, reason, err
		}
		callMsg := oaiMsg{Role: "assistant", Content: step.Text}
		for _, c := range step.Calls {
			raw, _ := json.Marshal(c.Args)
			callMsg.ToolCalls = append(callMsg.ToolCalls, oaiCall{ID: c.ID, Type: "function", Function: oaiFn{Name: c.Name, Arguments: string(raw)}, ExtraContent: c.Extra})
		}
		conv = append(conv, callMsg)
		for _, c := range step.Calls {
			if reason, berr := hook.Blocked(); berr != nil || reason != "" {
				return step.Text, reason, berr
			}
			conv = append(conv, oaiMsg{Role: "tool", ToolCallID: c.ID, Content: hook.Exec(c.Name, c.Args)})
		}
	}
	step, err := agentOnceOpenAI(ctx, cred, "", conv, nil, agentMaxTokens(cred.Provider))
	if err != nil {
		return "", "", err
	}
	if err := hook.Record(step.In, step.Out); err != nil {
		return "", "", err
	}
	return step.Text, "", nil
}

type oaiMsg struct {
	Role       string    `json:"role"`
	Content    string    `json:"content,omitempty"`
	ToolCalls  []oaiCall `json:"tool_calls,omitempty"`
	ToolCallID string    `json:"tool_call_id,omitempty"`
}

type oaiCall struct {
	ID           string          `json:"id"`
	Type         string          `json:"type"`
	Function     oaiFn           `json:"function"`
	ExtraContent json.RawMessage `json:"extra_content,omitempty"`
}

type oaiFn struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

func agentOnceOpenAI(ctx context.Context, cred agentCreds, system string, conv []oaiMsg, tools []agentToolDef, maxTokens int) (agentStep, error) {
	msgs := conv
	if system != "" {
		msgs = append([]oaiMsg{{Role: "system", Content: system}}, conv...)
	}
	body := map[string]any{"model": cred.Model, "messages": msgs, "max_tokens": maxTokens}
	if len(tools) > 0 {
		arr := make([]any, 0, len(tools))
		for _, t := range tools {
			arr = append(arr, map[string]any{
				"type": "function",
				"function": map[string]any{
					"name": t.Name, "description": t.Description, "parameters": t.Parameters,
				},
			})
		}
		body["tools"] = arr
	}
	raw, status, err := agentPost(ctx, agentOpenAIEndpoint(cred.Provider), body, map[string]string{
		"Authorization": "Bearer " + cred.Key,
	})
	if err != nil {
		return agentStep{}, err
	}
	if status != http.StatusOK {
		return agentStep{}, &agentProviderError{Status: status, Detail: agentErrDetail(raw)}
	}
	var resp struct {
		Choices []struct {
			Message struct {
				Content   json.RawMessage `json:"content"`
				ToolCalls []struct {
					ID           string          `json:"id"`
					ExtraContent json.RawMessage `json:"extra_content"`
					Function     struct {
						Name      string          `json:"name"`
						Arguments json.RawMessage `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil || len(resp.Choices) == 0 {
		return agentStep{}, &agentProviderError{}
	}
	msg := resp.Choices[0].Message
	step := agentStep{Text: oaiText(msg.Content), In: resp.Usage.PromptTokens, Out: resp.Usage.CompletionTokens}
	for i, c := range msg.ToolCalls {
		id := c.ID
		if id == "" {
			id = fmt.Sprintf("call_%d", i+1)
		}
		step.Calls = append(step.Calls, agentCall{ID: id, Name: c.Function.Name, Args: agentArgs(c.Function.Arguments), Extra: c.ExtraContent})
	}
	return step, nil
}

func oaiText(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return ""
}

func agentArgs(raw json.RawMessage) map[string]any {
	if len(raw) == 0 || string(raw) == "null" {
		return map[string]any{}
	}
	var m map[string]any
	if json.Unmarshal(raw, &m) == nil && m != nil {
		return m
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		_ = json.Unmarshal([]byte(s), &m)
	}
	if m == nil {
		return map[string]any{}
	}
	return m
}

func agentRunAnthropic(ctx context.Context, cred agentCreds, system string, history []agentMsg, hook agentHook) (string, string, error) {
	var conv []anthMsg
	for _, m := range history {
		conv = append(conv, anthMsg{Role: m.Role, Content: m.Text})
	}
	for round := 0; round < 6; round++ {
		step, err := agentOnceAnthropic(ctx, cred, system, conv, hook.Tools, 1200)
		if err != nil {
			return "", "", err
		}
		if err := hook.Record(step.In, step.Out); err != nil {
			return "", "", err
		}
		if len(step.Calls) == 0 {
			return step.Text, "", nil
		}
		reason, err := hook.Blocked()
		if err != nil || reason != "" {
			return step.Text, reason, err
		}
		var blocks []any
		if step.Text != "" {
			blocks = append(blocks, map[string]any{"type": "text", "text": step.Text})
		}
		for _, c := range step.Calls {
			blocks = append(blocks, map[string]any{"type": "tool_use", "id": c.ID, "name": c.Name, "input": c.Args})
		}
		conv = append(conv, anthMsg{Role: "assistant", Content: blocks})
		var results []any
		for _, c := range step.Calls {
			if reason, berr := hook.Blocked(); berr != nil || reason != "" {
				return step.Text, reason, berr
			}
			results = append(results, map[string]any{"type": "tool_result", "tool_use_id": c.ID, "content": hook.Exec(c.Name, c.Args)})
		}
		conv = append(conv, anthMsg{Role: "user", Content: results})
	}
	step, err := agentOnceAnthropic(ctx, cred, system, conv, nil, 1200)
	if err != nil {
		return "", "", err
	}
	if err := hook.Record(step.In, step.Out); err != nil {
		return "", "", err
	}
	return step.Text, "", nil
}

type anthMsg struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

func agentOnceAnthropic(ctx context.Context, cred agentCreds, system string, conv []anthMsg, tools []agentToolDef, maxTokens int) (agentStep, error) {
	body := map[string]any{"model": cred.Model, "max_tokens": maxTokens, "system": system, "messages": conv}
	if len(tools) > 0 {
		arr := make([]any, 0, len(tools))
		for _, t := range tools {
			arr = append(arr, map[string]any{
				"name": t.Name, "description": t.Description, "input_schema": t.Parameters,
			})
		}
		body["tools"] = arr
	}
	raw, status, err := agentPost(ctx, agentAnthropicURL, body, map[string]string{
		"x-api-key":         cred.Key,
		"anthropic-version": "2023-06-01",
	})
	if err != nil {
		return agentStep{}, err
	}
	if status != http.StatusOK {
		return agentStep{}, &agentProviderError{Status: status, Detail: agentErrDetail(raw)}
	}
	var resp struct {
		Content []struct {
			Type  string         `json:"type"`
			Text  string         `json:"text"`
			ID    string         `json:"id"`
			Name  string         `json:"name"`
			Input map[string]any `json:"input"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return agentStep{}, &agentProviderError{}
	}
	step := agentStep{In: resp.Usage.InputTokens, Out: resp.Usage.OutputTokens}
	var texts []string
	for i, c := range resp.Content {
		switch c.Type {
		case "text":
			if c.Text != "" {
				texts = append(texts, c.Text)
			}
		case "tool_use":
			id := c.ID
			if id == "" {
				id = fmt.Sprintf("tool_%d", i+1)
			}
			args := c.Input
			if args == nil {
				args = map[string]any{}
			}
			step.Calls = append(step.Calls, agentCall{ID: id, Name: c.Name, Args: args})
		}
	}
	step.Text = strings.TrimSpace(strings.Join(texts, "\n"))
	return step, nil
}

func agentPost(ctx context.Context, url string, body any, headers map[string]string) ([]byte, int, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := agentHTTP.Do(req)
	if err != nil {
		return nil, 0, &agentProviderError{}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, resp.StatusCode, &agentProviderError{Status: resp.StatusCode}
	}
	return raw, resp.StatusCode, nil
}
