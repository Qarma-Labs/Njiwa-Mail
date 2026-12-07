package mcpmail

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// rules is repeated on every tool so an agent sees them in tools/list.
const rules = "One Idempotency-Key per logical send; reuse that same key on retry. submitted is not delivery. Sandbox keys never leave the server."

const rawRule = "Raw subject, html, and text are forwarded only when the key has emails:send_raw; otherwise the API rejects them. This server does not hide tools or fields locally."

// Register adds the public /v1 tools. The key is not decoded here, so every
// tool is offered; a missing scope comes back as the API's 403.
func Register(server *mcp.Server, c *Client) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "send_email",
		Description: "POST /v1/emails. Requires emails:send. " + rawRule + " " + rules,
	}, c.sendEmail)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "send_batch",
		Description: "POST /v1/emails/batch. Up to 100 messages; each item has its own idempotency_key and its own result. One rejection does not undo the others. " + rawRule + " " + rules,
	}, c.sendBatch)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_email",
		Description: "GET /v1/emails/{id} (emails:read). Returns the API's metadata only (state, attempts, safe reason codes). The API does not return the recipient or the body, and this tool does not invent them. " + rules,
	}, c.getEmail)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "cancel_email",
		Description: "POST /v1/emails/{id}/cancel. Only a queued or scheduled message can be cancelled. A submitted message cannot. " + rules,
	}, c.cancelEmail)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "verify_addresses",
		Description: "POST /v1/addresses/verify (addresses:verify, or a key that can send). Checks up to 100 addresses and sends no mail. deliverable means the domain accepts mail, not that the mailbox exists. " + rules,
	}, c.verifyAddresses)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "upsert_contact",
		Description: "POST /v1/contacts (contacts:manage). Creates or updates a contact and adds it to the given lists. It never resubscribes someone who unsubscribed. " + rules,
	}, c.upsertContact)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_contact",
		Description: "DELETE /v1/contacts/{ref} (contacts:manage). ref is the contact id or the address. Suppressions and unsubscribes stay. " + rules,
	}, c.deleteContact)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_lists",
		Description: "GET /v1/lists (contacts:manage). Subscriber lists for this key's environment. " + rules,
	}, c.listLists)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_suppressions",
		Description: "GET /v1/suppressions (suppressions:manage). Addresses are masked in the response. " + rules,
	}, c.listSuppressions)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "add_suppression",
		Description: "POST /v1/suppressions (suppressions:manage). Suppress an address so mail to it is refused. " + rules,
	}, c.addSuppression)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "remove_suppression",
		Description: "DELETE /v1/suppressions/{id} (suppressions:manage). id is the suppression id or the email address. " + rules,
	}, c.removeSuppression)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_inbound",
		Description: "GET /v1/inbound (inbound:read). JSON metadata only. Attachment bytes are not returned. " + rules,
	}, c.listInbound)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_inbound",
		Description: "GET /v1/inbound/{id} (inbound:read). Returns the JSON metadata the API already returns, including text and HTML. Attachment bytes stay out; this tool does not download files. " + rules,
	}, c.getInbound)
}

type emailFields struct {
	From            string            `json:"from,omitempty" jsonschema:"Approved sender for this key's project and environment."`
	To              string            `json:"to,omitempty" jsonschema:"One recipient. Together with cc and bcc, at most 10 addresses."`
	Template        string            `json:"template,omitempty" jsonschema:"Built-in or project template. Omit for a raw send."`
	TemplateVersion int               `json:"template_version,omitempty" jsonschema:"Omit to use the newest published version."`
	Locale          string            `json:"locale,omitempty" jsonschema:"Language tag such as en or sw. Defaults to en."`
	Variables       map[string]any    `json:"variables,omitempty" jsonschema:"Template variables. HTML is escaped."`
	TTLSeconds      int               `json:"ttl_seconds,omitempty" jsonschema:"Do not start submission after this many seconds."`
	Metadata        *emailMetadata    `json:"metadata,omitempty"`
	Subject         string            `json:"subject,omitempty" jsonschema:"Raw send only. Requires emails:send_raw; the API enforces that."`
	HTML            string            `json:"html,omitempty" jsonschema:"Raw send only. Requires emails:send_raw; the API enforces that."`
	Text            string            `json:"text,omitempty" jsonschema:"Raw send only. Requires emails:send_raw; the API enforces that."`
	ReplyTo         string            `json:"reply_to,omitempty"`
	CC              []string          `json:"cc,omitempty"`
	BCC             []string          `json:"bcc,omitempty"`
	Priority        string            `json:"priority,omitempty" jsonschema:"high or normal."`
	SendAt          string            `json:"send_at,omitempty" jsonschema:"RFC3339 time, at most 7 days ahead."`
	WebView         bool              `json:"web_view,omitempty" jsonschema:"Add a view-in-browser link. Not allowed with priority high."`
	Attachments     []emailAttachment `json:"attachments,omitempty" jsonschema:"At most 5 files, base64 content, 5 MiB total."`
	Headers         map[string]string `json:"headers,omitempty"`
}

type emailMetadata struct {
	RequestID string `json:"request_id,omitempty" jsonschema:"Correlation id. Not a secret."`
}

type emailAttachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type" jsonschema:"application/pdf, image/png, image/jpeg, or text/plain."`
	Content     string `json:"content" jsonschema:"Standard base64."`
}

type sendEmailIn struct {
	IdempotencyKey string `json:"idempotency_key" jsonschema:"One key per logical send (8-128 of A-Za-z0-9._:-). Reuse it on every retry of that send. A new send gets a new key."`
	emailFields
}

type batchItem struct {
	IdempotencyKey string `json:"idempotency_key" jsonschema:"Idempotency key for this item only. Reuse it on retry of this item."`
	emailFields
}

type sendBatchIn struct {
	Messages []batchItem `json:"messages" jsonschema:"1 to 100 messages."`
}

type idIn struct {
	ID string `json:"id" jsonschema:"Message id returned by send."`
}

type verifyIn struct {
	Email  string   `json:"email,omitempty" jsonschema:"One address."`
	Emails []string `json:"emails,omitempty" jsonschema:"Up to 100 addresses."`
}

type upsertContactIn struct {
	Email      string         `json:"email" jsonschema:"Contact address."`
	Name       string         `json:"name,omitempty"`
	Attributes map[string]any `json:"attributes,omitempty" jsonschema:"Plain segmenting values, not secrets. Names are lower case letters, digits, and _."`
	Lists      []string       `json:"lists,omitempty" jsonschema:"List ids to add the contact to."`
}

type refIn struct {
	Ref string `json:"ref" jsonschema:"Contact id or email address."`
}

type pageIn struct {
	Limit  int `json:"limit,omitempty" jsonschema:"Page size from 1 to 100. Default 50."`
	Offset int `json:"offset,omitempty" jsonschema:"Number of items to skip."`
}

type listInboundIn struct {
	Q      string `json:"q,omitempty" jsonschema:"Search text."`
	Limit  int    `json:"limit,omitempty" jsonschema:"Page size from 1 to 100. Default 50."`
	Offset int    `json:"offset,omitempty" jsonschema:"Number of items to skip."`
}

type addSuppressionIn struct {
	Email  string `json:"email"`
	Reason string `json:"reason"`
}

type suppressionIDIn struct {
	ID string `json:"id" jsonschema:"Suppression id or the email address."`
}

func (c *Client) sendEmail(ctx context.Context, _ *mcp.CallToolRequest, in sendEmailIn) (*mcp.CallToolResult, any, error) {
	if strings.TrimSpace(in.IdempotencyKey) == "" {
		return nil, nil, errors.New("idempotency_key is required")
	}
	raw, err := c.call(ctx, http.MethodPost, "/v1/emails", in.IdempotencyKey, nil, in.emailFields)
	return done(raw, err)
}

func (c *Client) sendBatch(ctx context.Context, _ *mcp.CallToolRequest, in sendBatchIn) (*mcp.CallToolResult, any, error) {
	raw, err := c.call(ctx, http.MethodPost, "/v1/emails/batch", "", nil, in)
	return done(raw, err)
}

func (c *Client) getEmail(ctx context.Context, _ *mcp.CallToolRequest, in idIn) (*mcp.CallToolResult, any, error) {
	if err := needID(in.ID); err != nil {
		return nil, nil, err
	}
	raw, err := c.call(ctx, http.MethodGet, "/v1/emails/"+url.PathEscape(in.ID), "", nil, nil)
	return done(raw, err)
}

func (c *Client) cancelEmail(ctx context.Context, _ *mcp.CallToolRequest, in idIn) (*mcp.CallToolResult, any, error) {
	if err := needID(in.ID); err != nil {
		return nil, nil, err
	}
	raw, err := c.call(ctx, http.MethodPost, "/v1/emails/"+url.PathEscape(in.ID)+"/cancel", "", nil, nil)
	return done(raw, err)
}

func (c *Client) verifyAddresses(ctx context.Context, _ *mcp.CallToolRequest, in verifyIn) (*mcp.CallToolResult, any, error) {
	raw, err := c.call(ctx, http.MethodPost, "/v1/addresses/verify", "", nil, in)
	return done(raw, err)
}

func (c *Client) upsertContact(ctx context.Context, _ *mcp.CallToolRequest, in upsertContactIn) (*mcp.CallToolResult, any, error) {
	raw, err := c.call(ctx, http.MethodPost, "/v1/contacts", "", nil, in)
	return done(raw, err)
}

func (c *Client) deleteContact(ctx context.Context, _ *mcp.CallToolRequest, in refIn) (*mcp.CallToolResult, any, error) {
	if strings.TrimSpace(in.Ref) == "" {
		return nil, nil, errors.New("ref is required")
	}
	raw, err := c.call(ctx, http.MethodDelete, "/v1/contacts/"+url.PathEscape(in.Ref), "", nil, nil)
	return done(raw, err)
}

func (c *Client) listLists(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	raw, err := c.call(ctx, http.MethodGet, "/v1/lists", "", nil, nil)
	return done(raw, err)
}

func (c *Client) listSuppressions(ctx context.Context, _ *mcp.CallToolRequest, in pageIn) (*mcp.CallToolResult, any, error) {
	raw, err := c.call(ctx, http.MethodGet, "/v1/suppressions", "", pageQuery(in.Limit, in.Offset), nil)
	return done(raw, err)
}

func (c *Client) addSuppression(ctx context.Context, _ *mcp.CallToolRequest, in addSuppressionIn) (*mcp.CallToolResult, any, error) {
	raw, err := c.call(ctx, http.MethodPost, "/v1/suppressions", "", nil, in)
	return done(raw, err)
}

func (c *Client) removeSuppression(ctx context.Context, _ *mcp.CallToolRequest, in suppressionIDIn) (*mcp.CallToolResult, any, error) {
	if err := needID(in.ID); err != nil {
		return nil, nil, err
	}
	raw, err := c.call(ctx, http.MethodDelete, "/v1/suppressions/"+url.PathEscape(in.ID), "", nil, nil)
	return done(raw, err)
}

func (c *Client) listInbound(ctx context.Context, _ *mcp.CallToolRequest, in listInboundIn) (*mcp.CallToolResult, any, error) {
	q := pageQuery(in.Limit, in.Offset)
	if in.Q != "" {
		q.Set("q", in.Q)
	}
	raw, err := c.call(ctx, http.MethodGet, "/v1/inbound", "", q, nil)
	return done(raw, err)
}

func (c *Client) getInbound(ctx context.Context, _ *mcp.CallToolRequest, in idIn) (*mcp.CallToolResult, any, error) {
	if err := needID(in.ID); err != nil {
		return nil, nil, err
	}
	raw, err := c.call(ctx, http.MethodGet, "/v1/inbound/"+url.PathEscape(in.ID), "", nil, nil)
	return done(raw, err)
}

func needID(id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("id is required")
	}
	return nil
}

func pageQuery(limit, offset int) url.Values {
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if offset > 0 {
		q.Set("offset", strconv.Itoa(offset))
	}
	return q
}

func done(raw json.RawMessage, err error) (*mcp.CallToolResult, any, error) {
	if err != nil {
		return nil, nil, err
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, nil, err
	}
	return nil, v, nil
}
