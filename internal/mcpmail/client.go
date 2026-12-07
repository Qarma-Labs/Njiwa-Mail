// Package mcpmail is a local MCP server that forwards tool calls to a
// Njiwa-Mail instance's public /v1 API. It does not open the database and it
// does not call the operator API.
package mcpmail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxResponseBytes = 8 << 20

// Client calls one instance's public API with a single project key.
type Client struct {
	base string
	key  string
	http *http.Client
}

// NewClient builds a client for origin (no path) and a project API key.
// httpClient may be nil.
func NewClient(origin, apiKey string, httpClient *http.Client) (*Client, error) {
	base, err := parseOrigin(origin)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("NJIWA_MAIL_API_KEY is required")
	}
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 60 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}
	return &Client{base: base, key: apiKey, http: httpClient}, nil
}

func parseOrigin(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return "", errors.New("NJIWA_MAIL_URL must be an http(s) origin with no path")
	}
	if u.RawQuery != "" || u.Fragment != "" || strings.TrimRight(u.Path, "/") != "" {
		return "", errors.New("NJIWA_MAIL_URL must be an origin with no path")
	}
	return u.Scheme + "://" + u.Host, nil
}

// APIError is a non-2xx response from /v1. Tool handlers return it as a tool
// error; it is not a process failure.
type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string {
	switch {
	case e.Code != "" && e.Message != "":
		return fmt.Sprintf("%s (%d): %s", e.Code, e.Status, e.Message)
	case e.Code != "":
		return fmt.Sprintf("%s (%d)", e.Code, e.Status)
	default:
		return fmt.Sprintf("api error %d", e.Status)
	}
}

func (c *Client) call(ctx context.Context, method, path, idempotencyKey string, query url.Values, body any) (json.RawMessage, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rdr = bytes.NewReader(b)
	}
	u := c.base + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rdr)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxResponseBytes {
		return nil, errors.New("api response is too large")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, apiError(resp.StatusCode, raw)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return json.RawMessage(`{}`), nil
	}
	if !json.Valid(raw) {
		return nil, fmt.Errorf("api response is not JSON (%d)", resp.StatusCode)
	}
	return json.RawMessage(raw), nil
}

func apiError(status int, raw []byte) error {
	var parsed struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(raw, &parsed)
	return &APIError{Status: status, Code: parsed.Error.Code, Message: parsed.Error.Message}
}
