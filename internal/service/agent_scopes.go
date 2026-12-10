package service

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
)

// AgentScopes is the canonical list of optional read/inspect scopes that a
// project admin (or installation operator, for "operator") can enable on the
// project's live agent. Sending email remains strictly bounded by open work
// grants via send_on_work.
var AgentScopes = []string{
	"messages",
	"inbound",
	"contacts",
	"campaigns",
	"domains",
	"projects",
	"operator",
}

var agentScopeAreaLabel = map[string]string{
	"messages":  "other messages",
	"inbound":   "other inbound mail",
	"contacts":  "contacts",
	"campaigns": "campaigns",
	"domains":   "domains",
	"projects":  "other projects",
	"operator":  "the operator API",
}

func normalizeAgentScopes(raw []string, operator bool) ([]string, error) {
	seen := map[string]bool{}
	for _, s := range raw {
		k := strings.ToLower(strings.TrimSpace(s))
		if k == "" {
			continue
		}
		if !slices.Contains(AgentScopes, k) {
			return nil, badRequest("unknown agent scope: " + k)
		}
		if k == "operator" && !operator {
			return nil, &Error{Status: 403, Code: "operator_required", Message: "only an installation operator can enable the operator scope"}
		}
		seen[k] = true
	}
	out := make([]string, 0, len(seen))
	for _, k := range AgentScopes {
		if seen[k] {
			out = append(out, k)
		}
	}
	return out, nil
}

func agentClosedFor(scopes []string) []string {
	has := map[string]bool{}
	for _, s := range scopes {
		has[s] = true
	}
	out := make([]string, 0, len(agentClosedAreas))
	for _, area := range agentClosedAreas {
		open := false
		for k, label := range agentScopeAreaLabel {
			if label == area && has[k] {
				open = true
				break
			}
		}
		if !open {
			out = append(out, area)
		}
	}
	return out
}

func hasScope(scopes []string, name string) bool {
	return slices.Contains(scopes, name)
}

func agentToolsFor(scopes []string, operator bool) []agentToolDef {
	tools := []agentToolDef{{
		Name:        agentToolName,
		Description: agentToolDesc,
		Parameters:  agentToolParameters(),
	}}
	if hasScope(scopes, "messages") {
		tools = append(tools,
			agentToolDef{
				Name:        "list_messages",
				Description: "List recent sent messages in this project's live environment. Optional state (queued, submitted, failed, bounced) and limit (1-20).",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"state": map[string]any{"type": "string"},
						"limit": map[string]any{"type": "integer"},
					},
					"additionalProperties": false,
				},
			},
			agentToolDef{
				Name:        "get_message",
				Description: "Read details of a single sent message by UUID in this project's live environment.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id": map[string]any{"type": "string"},
					},
					"required":             []string{"id"},
					"additionalProperties": false,
				},
			},
		)
	}
	if hasScope(scopes, "inbound") {
		tools = append(tools,
			agentToolDef{
				Name:        "list_inbound",
				Description: "List recent inbound emails in this project's live environment. Optional query and limit (1-20).",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"query": map[string]any{"type": "string"},
						"limit": map[string]any{"type": "integer"},
					},
					"additionalProperties": false,
				},
			},
			agentToolDef{
				Name:        "get_inbound",
				Description: "Read a single inbound email by UUID in this project's live environment.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id": map[string]any{"type": "string"},
					},
					"required":             []string{"id"},
					"additionalProperties": false,
				},
			},
		)
	}
	if hasScope(scopes, "contacts") {
		tools = append(tools, agentToolDef{
			Name:        "list_contacts",
			Description: "List or search contacts in this project's live environment. Optional query, status, and limit (1-20).",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":  map[string]any{"type": "string"},
					"status": map[string]any{"type": "string"},
					"limit":  map[string]any{"type": "integer"},
				},
				"additionalProperties": false,
			},
		})
	}
	if hasScope(scopes, "campaigns") {
		tools = append(tools, agentToolDef{
			Name:        "list_campaigns",
			Description: "List bulk campaigns in this project's live environment. Optional limit (1-20).",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{"type": "integer"},
				},
				"additionalProperties": false,
			},
		})
	}
	if hasScope(scopes, "domains") {
		tools = append(tools, agentToolDef{
			Name:        "list_domains",
			Description: "List domains and their DNS verification status (SPF, DKIM, DMARC, MX) for this project.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{"type": "string"},
					"limit": map[string]any{"type": "integer"},
				},
				"additionalProperties": false,
			},
		})
	}
	if hasScope(scopes, "projects") {
		tools = append(tools, agentToolDef{
			Name:        "list_projects",
			Description: "List projects the signed-in user belongs to, along with their role and recent volume.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{"type": "integer"},
				},
				"additionalProperties": false,
			},
		})
	}
	if hasScope(scopes, "operator") && operator {
		tools = append(tools, agentToolDef{
			Name:        "operator_overview",
			Description: "Read the installation-wide platform health snapshot, queue status, and open alerts (installation operators only).",
			Parameters: map[string]any{
				"type":                 "object",
				"properties":           map[string]any{},
				"additionalProperties": false,
			},
		})
	}
	return tools
}

func agentIntArg(args map[string]any, key string, def, max int) int {
	v, ok := args[key]
	if !ok {
		return def
	}
	n := def
	switch x := v.(type) {
	case float64:
		n = int(x)
	case int:
		n = x
	}
	if n < 1 {
		return 1
	}
	if n > max {
		return max
	}
	return n
}

func agentStrArg(args map[string]any, key string) string {
	s, _ := args[key].(string)
	return strings.TrimSpace(s)
}

func agentJSONResult(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return `{"error":"encode"}`
	}
	if len(b) > 8000 {
		return string(b[:8000]) + "...(truncated)"
	}
	return string(b)
}

func (s *Service) agentExecScopedTool(ctx context.Context, sc *Scope, u *AdminUser, scopes []string, name string, args map[string]any) (string, bool) {
	switch name {
	case "list_messages":
		if !hasScope(scopes, "messages") {
			return "Scope messages is not enabled.", true
		}
		items, _, err := s.WSMessages(ctx, sc, WSMessageFilter{State: agentStrArg(args, "state")}, Page{Limit: agentIntArg(args, "limit", 10, 20)})
		if err != nil {
			return "Could not list messages.", true
		}
		return agentJSONResult(items), true

	case "get_message":
		if !hasScope(scopes, "messages") {
			return "Scope messages is not enabled.", true
		}
		id := strings.ToLower(agentStrArg(args, "id"))
		if !uuidRe.MatchString(id) {
			return "Invalid message id.", true
		}
		title, detail, who, missing, err := s.agentFacts(ctx, sc, "message", id)
		if err != nil || missing {
			return "Message not found in this live environment.", true
		}
		return agentJSONResult(map[string]any{"id": id, "title": title, "counterparty": who, "detail": detail}), true

	case "list_inbound":
		if !hasScope(scopes, "inbound") {
			return "Scope inbound is not enabled.", true
		}
		items, _, err := s.ListInbound(ctx, sc.EnvID, sc.Project, sc.Mode, agentStrArg(args, "query"), Page{Limit: agentIntArg(args, "limit", 10, 20)})
		if err != nil {
			return "Could not list inbound mail.", true
		}
		return agentJSONResult(items), true

	case "get_inbound":
		if !hasScope(scopes, "inbound") {
			return "Scope inbound is not enabled.", true
		}
		id := strings.ToLower(agentStrArg(args, "id"))
		if !uuidRe.MatchString(id) {
			return "Invalid inbound id.", true
		}
		title, detail, who, missing, err := s.agentFacts(ctx, sc, "inbound", id)
		if err != nil || missing {
			return "Inbound message not found in this live environment.", true
		}
		return agentJSONResult(map[string]any{"id": id, "title": title, "counterparty": who, "detail": detail}), true

	case "list_contacts":
		if !hasScope(scopes, "contacts") {
			return "Scope contacts is not enabled.", true
		}
		items, _, err := s.ListContacts(ctx, sc, ContactFilter{Query: agentStrArg(args, "query"), Status: agentStrArg(args, "status")}, Page{Limit: agentIntArg(args, "limit", 10, 20)})
		if err != nil {
			return "Could not list contacts.", true
		}
		return agentJSONResult(items), true

	case "list_campaigns":
		if !hasScope(scopes, "campaigns") {
			return "Scope campaigns is not enabled.", true
		}
		items, _, err := s.ListCampaigns(ctx, sc, Page{Limit: agentIntArg(args, "limit", 10, 20)})
		if err != nil {
			return "Could not list campaigns.", true
		}
		return agentJSONResult(items), true

	case "list_domains":
		if !hasScope(scopes, "domains") {
			return "Scope domains is not enabled.", true
		}
		items, _, err := s.WSDomains(ctx, sc, agentStrArg(args, "query"), false, Page{Limit: agentIntArg(args, "limit", 20, 20)})
		if err != nil {
			return "Could not list domains.", true
		}
		return agentJSONResult(items), true

	case "list_projects":
		if !hasScope(scopes, "projects") || u == nil {
			return "Scope projects is not enabled.", true
		}
		items, _, err := s.ProjectsOf(ctx, u, false, Page{Limit: agentIntArg(args, "limit", 20, 30)})
		if err != nil {
			return "Could not list projects.", true
		}
		return agentJSONResult(items), true

	case "operator_overview":
		if !hasScope(scopes, "operator") || u == nil || !u.Operator {
			return "Scope operator is not enabled or caller is not an operator.", true
		}
		snap, err := s.PlatformSnapshot(ctx)
		if err != nil {
			return "Could not load operator overview.", true
		}
		return agentJSONResult(snap), true
	}
	return "", false
}
