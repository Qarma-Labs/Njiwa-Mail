package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/njiwa-tz/mail/internal/db"
)

// AgentScopes is the canonical list of optional workspace/operator scopes that
// a project admin (or installation operator, for "operator") can enable on the
// project's live agent.
var AgentScopes = []string{
	"sending",
	"messages",
	"inbound",
	"contacts",
	"campaigns",
	"domains",
	"templates",
	"webhooks",
	"deliverability",
	"mailboxes",
	"automations",
	"channels",
	"team",
	"projects",
	"operator",
}

var agentScopeAreaLabel = map[string]string{
	"sending":        "sending new email",
	"messages":       "other messages",
	"inbound":        "other inbound mail",
	"contacts":       "contacts",
	"campaigns":      "campaigns",
	"domains":        "domains",
	"templates":      "templates & newsletters",
	"webhooks":       "webhooks & deliveries",
	"deliverability": "deliverability & suppressions",
	"mailboxes":      "mailboxes & drafts",
	"automations":    "automations & segments",
	"channels":       "forms & live chat",
	"team":           "members & API keys",
	"projects":       "other projects",
	"operator":       "the operator API",
}

var agentScopeDisplayName = map[string]string{
	"sending":        "Send email",
	"messages":       "Other messages",
	"inbound":        "Other inbound mail",
	"contacts":       "Contacts",
	"campaigns":      "Campaigns",
	"domains":        "Domains",
	"templates":      "Templates & newsletters",
	"webhooks":       "Webhooks & deliveries",
	"deliverability": "Deliverability & suppressions",
	"mailboxes":      "Mailboxes & drafts",
	"automations":    "Automations & segments",
	"channels":       "Forms & live chat",
	"team":           "Members & API keys",
	"projects":       "Other projects",
	"operator":       "The operator API",
}

const (
	agentMaxToolCallsPerTurn  = 12
	agentMaxWriteCallsPerTurn = 3
)

// AgentStepTrace records one scoped tool invocation made by the agent harness.
type AgentStepTrace struct {
	Tool    string `json:"tool"`
	Scope   string `json:"scope"`
	Summary string `json:"summary,omitempty"`
	OK      bool   `json:"ok"`
}

type agentToolSpec struct {
	Name           string
	Scope          string // "core", "work", or one of AgentScopes
	Mutates        bool
	MinRole        string // MemberViewer / MemberDeveloper / MemberAdmin
	OperatorOnly   bool
	AllowQuickChat bool
	Description    string
	Parameters     map[string]any
}

var agentScopedToolSpecs = []agentToolSpec{
	{
		Name:           "get_agent_capabilities",
		Scope:          "core",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "Inspect the agent's current workspace context, caller role, enabled scopes, disabled scopes, and active tools.",
		Parameters: map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		},
	},
	// messages scope
	{
		Name:           "list_messages",
		Scope:          "messages",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List recent sent messages in this project's Live environment. Optional state (queued, scheduled, submitted, failed, expired, cancelled), sender, template, recipient (full email), and limit (1-20).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"state":     map[string]any{"type": "string"},
				"sender":    map[string]any{"type": "string"},
				"template":  map[string]any{"type": "string"},
				"recipient": map[string]any{"type": "string"},
				"limit":     map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "get_message",
		Scope:          "messages",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "Read full delivery status, events, bounces, replies, and copy excerpt of a single sent message by UUID in this project's Live environment.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
			},
			"required":             []string{"id"},
			"additionalProperties": false,
		},
	},
	{
		Name:           "cancel_message",
		Scope:          "messages",
		Mutates:        true,
		MinRole:        MemberDeveloper,
		AllowQuickChat: false,
		Description:    "Cancel a queued or scheduled sent message by UUID in this project's Live environment (requires developer+ role).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
			},
			"required":             []string{"id"},
			"additionalProperties": false,
		},
	},
	// inbound scope
	{
		Name:           "list_inbound",
		Scope:          "inbound",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List or search recent inbound emails in this project's Live environment. Optional query and limit (1-20).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string"},
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "get_inbound",
		Scope:          "inbound",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "Read a single inbound email by UUID in this project's Live environment, including sender, subject, and text excerpt.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
			},
			"required":             []string{"id"},
			"additionalProperties": false,
		},
	},
	{
		Name:           "reply_inbound",
		Scope:          "inbound",
		Mutates:        true,
		MinRole:        MemberDeveloper,
		AllowQuickChat: false,
		Description:    "Send a plain-text reply to the sender of an inbound email in this project's Live environment. The recipient is always the inbound message's verified sender and the sender is the project's default Live sender (requires developer+ role).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"inbound_id": map[string]any{"type": "string"},
				"text":       map[string]any{"type": "string"},
			},
			"required":             []string{"inbound_id", "text"},
			"additionalProperties": false,
		},
	},
	// contacts scope
	{
		Name:           "list_contacts",
		Scope:          "contacts",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List or search contacts and their subscription/suppression status in this project's Live environment. Optional query, status (active, unsubscribed, bounced, complained), and limit (1-20).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query":  map[string]any{"type": "string"},
				"status": map[string]any{"type": "string"},
				"limit":  map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_contact_lists",
		Scope:          "contacts",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List contact lists in this project's Live environment.",
		Parameters: map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		},
	},
	{
		Name:           "upsert_contact",
		Scope:          "contacts",
		Mutates:        true,
		MinRole:        MemberDeveloper,
		AllowQuickChat: false,
		Description:    "Create or update a contact by email address in this project's Live environment (name, attributes, optional list IDs). Never resubscribes an unsubscribed or suppressed contact (requires developer+ role).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"email":      map[string]any{"type": "string"},
				"name":       map[string]any{"type": "string"},
				"attributes": map[string]any{"type": "object"},
				"lists": map[string]any{
					"type":  "array",
					"items": map[string]any{"type": "string"},
				},
			},
			"required":             []string{"email"},
			"additionalProperties": false,
		},
	},
	// campaigns scope
	{
		Name:           "list_campaigns",
		Scope:          "campaigns",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List bulk campaigns in this project's Live environment. Optional limit (1-20).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "get_campaign",
		Scope:          "campaigns",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "Inspect a single bulk campaign by UUID, including state, delivery/bounce/complaint/unsubscribe counts, and skip reasons.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
			},
			"required":             []string{"id"},
			"additionalProperties": false,
		},
	},
	{
		Name:           "campaign_action",
		Scope:          "campaigns",
		Mutates:        true,
		MinRole:        MemberDeveloper,
		AllowQuickChat: false,
		Description:    "Pause, resume, or cancel a bulk campaign by UUID in this project's Live environment. Allowed actions: pause, resume, cancel (requires developer+ role).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id":     map[string]any{"type": "string"},
				"action": map[string]any{"type": "string", "enum": []string{"pause", "resume", "cancel"}},
			},
			"required":             []string{"id", "action"},
			"additionalProperties": false,
		},
	},
	// domains scope
	{
		Name:           "list_domains",
		Scope:          "domains",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List domains and their DNS verification status (SPF, DKIM, DMARC, MX, needs_attention) for this project.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string"},
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "get_domain_dns",
		Scope:          "domains",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "Inspect a domain's verification details and required SPF/DKIM/DMARC/MX DNS records by domain UUID.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
			},
			"required":             []string{"id"},
			"additionalProperties": false,
		},
	},
	// projects scope
	{
		Name:           "list_projects",
		Scope:          "projects",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List projects the signed-in user belongs to, along with their role and status.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	// operator scope
	{
		Name:           "operator_overview",
		Scope:          "operator",
		MinRole:        MemberViewer,
		OperatorOnly:   true,
		AllowQuickChat: true,
		Description:    "Read the installation-wide platform health snapshot, queue status, and open alerts (installation operators only).",
		Parameters: map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_operator_alerts",
		Scope:          "operator",
		MinRole:        MemberViewer,
		OperatorOnly:   true,
		AllowQuickChat: true,
		Description:    "List installation-wide operator alerts. Optional open_only (default true) and limit (1-20) (installation operators only).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"open_only": map[string]any{"type": "boolean"},
				"limit":     map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_templates",
		Scope:          "templates",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List email templates in this project. Optional limit (1-25).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_newsletters",
		Scope:          "templates",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List newsletter issues in this project. Optional limit (1-25).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "get_newsletter",
		Scope:          "templates",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "Inspect one newsletter issue by ID.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
			},
			"required":             []string{"id"},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_webhooks",
		Scope:          "webhooks",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List webhook endpoints configured in this Live environment. Optional limit (1-25).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_webhook_deliveries",
		Scope:          "webhooks",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List recent webhook delivery attempts. Optional endpoint_id, state (pending, delivered, failed), and limit (1-25).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"endpoint_id": map[string]any{"type": "string"},
				"state":       map[string]any{"type": "string"},
				"limit":       map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_suppressions",
		Scope:          "deliverability",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List suppressed recipient addresses in this Live environment. Optional source (hard_bounce, complaint, unsubscribe, manual) and limit (1-25).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"source": map[string]any{"type": "string"},
				"limit":  map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_bounces",
		Scope:          "deliverability",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List recorded bounce events. Optional type (hard, soft) and limit (1-25).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"type":  map[string]any{"type": "string"},
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_unsubscribes",
		Scope:          "deliverability",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List unsubscribed recipients in this Live environment. Optional limit (1-25).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "check_recipients",
		Scope:          "deliverability",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "Preflight-check up to 20 email addresses against suppressions and unsubscribes. Optional bulk (default false).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"emails": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"bulk":   map[string]any{"type": "boolean"},
			},
			"required":             []string{"emails"},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_mailboxes",
		Scope:          "mailboxes",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List inbound mailboxes in this Live environment. Optional limit (1-25).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_blocked_senders",
		Scope:          "mailboxes",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List blocked inbound sender addresses/domains in this Live environment.",
		Parameters: map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_drafts",
		Scope:          "mailboxes",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List saved email drafts in this Live environment. Optional limit (1-25).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_automation_rules",
		Scope:          "automations",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List email automation rules configured in this Live environment.",
		Parameters: map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_segments",
		Scope:          "automations",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List dynamic audience segments in this Live environment.",
		Parameters: map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_forms",
		Scope:          "channels",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List web forms configured in this project.",
		Parameters: map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_form_submissions",
		Scope:          "channels",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List recent web form submissions. Optional form_id, state, and limit (1-25).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"form_id": map[string]any{"type": "string"},
				"state":   map[string]any{"type": "string"},
				"limit":   map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_chat_conversations",
		Scope:          "channels",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List live chat conversations. Optional state (open, closed) and limit (1-25).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"state": map[string]any{"type": "string"},
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "get_chat_conversation",
		Scope:          "channels",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "Read one live chat conversation and its messages by ID.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
			},
			"required":             []string{"id"},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_members",
		Scope:          "team",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List project members and their workspace roles.",
		Parameters: map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_api_keys",
		Scope:          "team",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List API key prefixes and metadata (never raw secrets) for this Live environment. Optional limit (1-25).",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "list_senders",
		Scope:          "sending",
		MinRole:        MemberViewer,
		AllowQuickChat: true,
		Description:    "List approved sender addresses configured for this Live environment, including which one is default.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"limit": map[string]any{"type": "integer"},
			},
			"additionalProperties": false,
		},
	},
	{
		Name:           "send_email",
		Scope:          "sending",
		MinRole:        MemberDeveloper,
		Mutates:        true,
		AllowQuickChat: false,
		Description:    "Compose and send a new email in this project's Live environment through the standard Njiwa-Mail send pipeline (sender approval, suppressions, quotas, audited). Uses the project's default Live sender if from is omitted. Provide text and/or html, and subject (unless template is provided). Only call when the member explicitly asks you to send the email.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"to":       map[string]any{"type": "string", "description": "Recipient email address."},
				"from":     map[string]any{"type": "string", "description": "Optional approved sender address; defaults to the project's default Live sender."},
				"cc":       map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional CC email addresses."},
				"reply_to": map[string]any{"type": "string", "description": "Optional Reply-To email address."},
				"subject":  map[string]any{"type": "string", "description": "Email subject line."},
				"text":     map[string]any{"type": "string", "description": "Plain-text email body."},
				"html":     map[string]any{"type": "string", "description": "Optional HTML email body."},
				"send_at":  map[string]any{"type": "string", "description": "Optional RFC3339 timestamp to schedule sending."},
			},
			"required":             []string{"to", "subject"},
			"additionalProperties": false,
		},
	},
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

func agentEffectiveRole(sc *Scope, u *AdminUser) string {
	if u != nil && u.Operator {
		return MemberOwner
	}
	if sc != nil && validMemberRole(sc.Role) {
		return sc.Role
	}
	return MemberViewer
}

func agentDisabledScopes(scopes []string, operator bool) []string {
	out := make([]string, 0, len(AgentScopes))
	for _, k := range AgentScopes {
		if k == "operator" && !operator {
			continue
		}
		if !hasScope(scopes, k) {
			out = append(out, k)
		}
	}
	return out
}

func agentToolAllowed(spec agentToolSpec, scopes []string, role string, operator, quickChat bool) bool {
	if quickChat && !spec.AllowQuickChat {
		return false
	}
	if spec.OperatorOnly && !operator {
		return false
	}
	if spec.Scope != "core" && !hasScope(scopes, spec.Scope) {
		return false
	}
	if spec.Mutates && !RoleAtLeast(role, spec.MinRole) {
		return false
	}
	return true
}

func agentToolsForHarness(scopes []string, role string, operator, quickChat, hasOpenWork bool) []agentToolDef {
	tools := make([]agentToolDef, 0, len(agentScopedToolSpecs)+1)
	if !quickChat && hasOpenWork && RoleAtLeast(role, MemberDeveloper) {
		tools = append(tools, agentToolDef{
			Name:        agentToolName,
			Description: agentToolDesc,
			Parameters:  agentToolParameters(),
		})
	}
	for _, spec := range agentScopedToolSpecs {
		if !agentToolAllowed(spec, scopes, role, operator, quickChat) {
			continue
		}
		tools = append(tools, agentToolDef{
			Name:        spec.Name,
			Description: spec.Description,
			Parameters:  spec.Parameters,
		})
	}
	return tools
}

// agentToolsFor returns the workbench tool definitions for the given scopes and operator flag.
func agentToolsFor(scopes []string, operator bool) []agentToolDef {
	role := MemberDeveloper
	if operator {
		role = MemberOwner
	}
	return agentToolsForHarness(scopes, role, operator, false, true)
}

func agentFindToolSpec(name string) (agentToolSpec, bool) {
	for _, spec := range agentScopedToolSpecs {
		if spec.Name == name {
			return spec, true
		}
	}
	return agentToolSpec{}, false
}

func agentBuildSystemPrompt(sc *Scope, u *AdminUser, open []AgentWork, scopes []string, quickChat bool, tools []agentToolDef) string {
	operator := u != nil && u.Operator
	role := agentEffectiveRole(sc, u)
	surface := "workbench"
	if quickChat {
		surface = "quick_chat"
	}
	project := ""
	mode := "live"
	if sc != nil {
		project = sc.Project
		if sc.Mode != "" {
			mode = sc.Mode
		}
	}

	enabled := scopes
	if enabled == nil {
		enabled = []string{}
	}
	toolNames := make([]string, 0, len(tools))
	for _, t := range tools {
		toolNames = append(toolNames, t.Name)
	}
	disabled := agentDisabledScopes(enabled, operator)
	closed := agentClosedFor(enabled)

	var b strings.Builder
	if quickChat {
		b.WriteString("You are Njiwa, the quick-chat AI assistant for this Live Njiwa-Mail project. Keep answers concise, accurate, and grounded in tool output. Quick chat is strictly read-only and independent of the main Agent workbench thread.\n\n")
	} else {
		b.WriteString("You are Njiwa, the scoped AI agent for this Live Njiwa-Mail project. The signed-in member stays accountable for any action you take.\n\n")
	}

	// Structured runtime scope manifest so the model is 100% scope-aware on every turn.
	manifest := map[string]any{
		"project":         project,
		"environment":     mode,
		"surface":         surface,
		"caller_role":     role,
		"is_operator":     operator,
		"enabled_scopes":  enabled,
		"disabled_scopes": disabled,
		"active_tools":    toolNames,
	}
	manifestJSON, _ := json.Marshal(manifest)
	b.WriteString("Runtime scope manifest:\n")
	b.Write(manifestJSON)
	b.WriteString("\n\n")

	b.WriteString("Scope and safety rules:\n")
	b.WriteString("1. STRICT DOMAIN BOUNDARY: You ONLY help with Njiwa-Mail and this workspace (live/inbound mail, drafting/improving emails & templates, email deliverability, SPF/DKIM/DMARC/DNS, contacts, campaigns, newsletters, webhooks, suppressions, bounces, mailboxes, automations, segments, forms, live chat, team members, API keys, and platform/operator health). If the user asks for anything unrelated (such as cooking recipes, general trivia, entertainment, personal advice, or unrelated coding/homework), DO NOT answer it. Politely decline in 1-2 short sentences in the user's language (English or Kiswahili) and offer to help with their Njiwa-Mail workspace instead.\n")
	b.WriteString("2. Always answer questions about workspace data using your active tools. Never fabricate messages, inbound mail, contacts, campaigns, domains, DNS records, templates, webhooks, projects, or metrics.\n")
	b.WriteString("3. You are fully scope-aware: if the user asks to inspect or act on an area whose scope is listed in disabled_scopes, explain clearly which scope is currently disabled (by name) and tell them a project admin can enable it in Settings -> AI Agent -> Agent scopes (or from the scope picker in the composer). Never mention attaching work with '+'.\n")
	if len(scopes) == 0 && len(open) == 0 {
		b.WriteString("4. No workspace scopes are enabled yet. You can still answer Njiwa-Mail questions (such as email deliverability, SPF/DKIM/DMARC, or drafting email copy) or explain which Settings scopes to enable for live workspace access.\n")
	}
	if quickChat {
		b.WriteString("5. Quick chat is read-only. If the user asks to send an email, send a reply, cancel a message, update a contact, or pause/cancel a campaign, explain that write actions are available in the main Agent workbench.\n")
	} else {
		b.WriteString("5. Write tools require developer or higher role and are audited. When the sending scope is enabled and send_email is active, you can send new emails to any recipient address the member specifies (through the standard Njiwa-Mail send pipeline with sender checks, suppressions, and quotas). Only call mutating tools (including send_email) when the member clearly asks you to perform that action now; if recipient, subject, or body is missing, ask first.\n")
	}

	if len(open) > 0 && !quickChat {
		n := len(open)
		if n > agentPromptWorks {
			n = agentPromptWorks
		}
		slim := make([]agentContextWork, 0, n)
		for _, w := range open[:n] {
			slim = append(slim, agentContextWork{
				ID: w.ID, Kind: w.Kind, ObjectID: w.ObjectID, Title: w.Title, Actions: w.Actions,
				Counterparty: w.Counterparty, Detail: w.Detail, Missing: w.Missing,
			})
		}
		raw, _ := json.Marshal(slim)
		b.WriteString("\nTo send mail on an open work grant, call send_on_work with a work_id whose actions include send, and the text to send. You do not choose the recipient or the sender.\nOpen work:\n")
		b.Write(raw)
		b.WriteByte('\n')
		if len(open) > agentPromptWorks {
			fmt.Fprintf(&b, "%d further open items were not listed. Do not act on them.\n", len(open)-agentPromptWorks)
		}
	}

	if len(closed) > 0 {
		b.WriteString("\nNot enabled for this agent:\n")
		for _, c := range closed {
			b.WriteString("- ")
			b.WriteString(c)
			b.WriteByte('\n')
		}
	}
	return b.String()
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

func agentBoolArg(args map[string]any, key string, def bool) bool {
	v, ok := args[key]
	if !ok {
		return def
	}
	b, ok := v.(bool)
	if !ok {
		return def
	}
	return b
}

func agentStrArg(args map[string]any, key string) string {
	s, _ := args[key].(string)
	return strings.TrimSpace(s)
}

func agentStrSliceArg(args map[string]any, key string) []string {
	raw, ok := args[key].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok {
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, s)
			}
		}
	}
	return out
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

func agentActor(u *AdminUser) Actor {
	if u == nil {
		return Actor{Name: "agent"}
	}
	return u.Actor()
}

func agentCountLabel(n int, singular, plural string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", singular)
	}
	return fmt.Sprintf("%d %s", n, plural)
}

// agentHarness manages scope enforcement, RBAC, call budgets, auditing, and
// structured step tracing for a single agent turn.
type agentHarness struct {
	svc        *Service
	sc         *Scope
	u          *AdminUser
	scopes     []string
	open       []AgentWork
	quickChat  bool
	role       string
	operator   bool
	tools      []agentToolDef
	steps      []AgentStepTrace
	sent       []AgentSent
	toolCalls  int
	writeCalls int
	execErr    error
}

func newAgentHarness(svc *Service, sc *Scope, u *AdminUser, scopes []string, open []AgentWork, quickChat bool) *agentHarness {
	if scopes == nil {
		scopes = []string{}
	}
	operator := u != nil && u.Operator
	role := agentEffectiveRole(sc, u)
	tools := agentToolsForHarness(scopes, role, operator, quickChat, len(open) > 0)
	return &agentHarness{
		svc:       svc,
		sc:        sc,
		u:         u,
		scopes:    scopes,
		open:      open,
		quickChat: quickChat,
		role:      role,
		operator:  operator,
		tools:     tools,
	}
}

func (h *agentHarness) systemPrompt() string {
	return agentBuildSystemPrompt(h.sc, h.u, h.open, h.scopes, h.quickChat, h.tools)
}

func (h *agentHarness) recordStep(tool, scope, summary string, ok bool) {
	h.steps = append(h.steps, AgentStepTrace{
		Tool:    tool,
		Scope:   scope,
		Summary: summary,
		OK:      ok,
	})
}

func (h *agentHarness) auditTool(ctx context.Context, tool string, details map[string]any) {
	if details == nil {
		details = map[string]any{}
	}
	details["project"] = h.sc.Project
	details["mode"] = h.sc.Mode
	details["tool"] = tool
	_ = h.svc.Audit(ctx, agentActor(h.u), "agent.tool."+tool, "environment", h.sc.EnvID, details)
}

func (h *agentHarness) exec(ctx context.Context, name string, args map[string]any) string {
	if h.toolCalls >= agentMaxToolCallsPerTurn {
		h.recordStep(name, "core", "turn tool limit reached", false)
		return "Tool call limit reached for this turn. Summarize what you have gathered so far."
	}
	h.toolCalls++

	// Handle legacy open-work send_on_work grant tool.
	if name == agentToolName {
		return h.execSendOnWork(ctx, args)
	}

	spec, ok := agentFindToolSpec(name)
	if !ok {
		h.recordStep(name, "core", "unknown tool", false)
		return "Unknown tool. Nothing was done."
	}

	// Defense-in-depth scope, surface, role, and operator enforcement.
	if h.quickChat && !spec.AllowQuickChat {
		h.recordStep(name, spec.Scope, "blocked in read-only quick chat", false)
		return "This action is read-only in quick chat. Ask the user to run it in the main Agent workbench."
	}
	if spec.OperatorOnly && !h.operator {
		h.recordStep(name, spec.Scope, "operator role required", false)
		return "Scope operator requires an installation operator."
	}
	if spec.Scope != "core" && !hasScope(h.scopes, spec.Scope) {
		label := agentScopeDisplayName[spec.Scope]
		if label == "" {
			label = spec.Scope
		}
		h.recordStep(name, spec.Scope, "scope disabled", false)
		return fmt.Sprintf("Scope %q (%s) is not enabled. Tell the user a project admin can enable it in Settings -> AI Agent -> Agent scopes.", spec.Scope, label)
	}
	if spec.Mutates {
		if !RoleAtLeast(h.role, spec.MinRole) {
			h.recordStep(name, spec.Scope, "insufficient role", false)
			return fmt.Sprintf("Your role (%s) cannot run %s; %s or higher is required.", h.role, name, spec.MinRole)
		}
		if h.writeCalls >= agentMaxWriteCallsPerTurn {
			h.recordStep(name, spec.Scope, "write limit reached", false)
			return "Write action limit reached for this turn. Nothing else was changed."
		}
		if reason, err := h.svc.agentBlockReason(ctx, h.sc); err != nil {
			h.execErr = err
			h.recordStep(name, spec.Scope, "limit check failed", false)
			return "Could not verify agent limits. Nothing was changed."
		} else if reason == "stopped" {
			h.recordStep(name, spec.Scope, "agent stopped", false)
			return "The agent is stopped. Nothing was changed."
		} else if reason == "capped" {
			h.recordStep(name, spec.Scope, "spend cap reached", false)
			return "The spend cap is reached. Nothing was changed."
		}
	}

	res, summary, okExec := h.dispatch(ctx, spec, args)
	if spec.Mutates && okExec {
		h.writeCalls++
	}
	h.recordStep(spec.Name, spec.Scope, summary, okExec)
	return res
}

func (h *agentHarness) execSendOnWork(ctx context.Context, args map[string]any) string {
	if h.quickChat {
		h.recordStep(agentToolName, "work", "blocked in quick chat", false)
		return "Quick chat is read-only. Nothing was sent."
	}
	if !RoleAtLeast(h.role, MemberDeveloper) {
		h.recordStep(agentToolName, "work", "insufficient role", false)
		return "A developer or higher role is required to send mail."
	}
	if h.execErr != nil {
		h.recordStep(agentToolName, "work", "send aborted", false)
		return "The send could not be recorded."
	}
	if h.writeCalls >= agentMaxWriteCallsPerTurn {
		h.recordStep(agentToolName, "work", "write limit reached", false)
		return "No further sends this turn."
	}
	workID, body, ok := agentToolFields(args)
	if !ok || body == "" {
		h.recordStep(agentToolName, "work", "invalid arguments", false)
		return "The send was not understood. Nothing was sent."
	}
	if len(body) > 8000 {
		h.recordStep(agentToolName, "work", "text too long", false)
		return "The text is too long. Nothing was sent."
	}
	userID := ""
	if h.u != nil {
		userID = h.u.ID
	}
	id, msg, serr := h.svc.agentSend(ctx, h.sc, userID, workID, body, h.open)
	if serr != nil {
		h.execErr = serr
		h.recordStep(agentToolName, "work", "send error", false)
		return "The send could not be recorded."
	}
	if id == "" {
		h.recordStep(agentToolName, "work", "refused", false)
		return msg
	}
	h.writeCalls++
	h.sent = append(h.sent, AgentSent{WorkID: workID, MessageID: id})
	h.recordStep(agentToolName, "work", "sent "+id[:8], true)
	return "Sent. The message id is " + id + ". The recipient was the person on that work."
}

func (h *agentHarness) dispatch(ctx context.Context, spec agentToolSpec, args map[string]any) (result string, summary string, ok bool) {
	s, sc, u := h.svc, h.sc, h.u
	switch spec.Name {
	case "get_agent_capabilities":
		active := make([]map[string]any, 0, len(h.tools))
		for _, t := range h.tools {
			item := map[string]any{"name": t.Name}
			if sp, found := agentFindToolSpec(t.Name); found {
				item["scope"] = sp.Scope
				item["mutates"] = sp.Mutates
			}
			active = append(active, item)
		}
		disabled := agentDisabledScopes(h.scopes, h.operator)
		payload := map[string]any{
			"project":         sc.Project,
			"mode":            sc.Mode,
			"surface":         map[bool]string{true: "quick_chat", false: "workbench"}[h.quickChat],
			"caller_role":     h.role,
			"operator":        h.operator,
			"enabled_scopes":  h.scopes,
			"disabled_scopes": disabled,
			"active_tools":    active,
		}
		return agentJSONResult(payload), fmt.Sprintf("%d scopes active", len(h.scopes)), true

	case "list_messages":
		items, more, err := s.WSMessages(ctx, sc, WSMessageFilter{
			State:     agentStrArg(args, "state"),
			Sender:    agentStrArg(args, "sender"),
			Template:  agentStrArg(args, "template"),
			Recipient: agentStrArg(args, "recipient"),
		}, Page{Limit: agentIntArg(args, "limit", 10, 20)})
		if err != nil {
			if e, isE := IsError(err); isE && e.Status < 500 && e.Message != "" {
				return e.Message, "invalid filter", false
			}
			return "Could not list messages.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "message", "messages"), true

	case "get_message":
		id := strings.ToLower(agentStrArg(args, "id"))
		if !uuidRe.MatchString(id) {
			return "Invalid message id.", "invalid id", false
		}
		m, err := s.WSMessage(ctx, sc, id)
		if err != nil {
			return "Message not found in this live environment.", "not found", false
		}
		if _, detail, who, missing, ferr := s.agentFacts(ctx, sc, "message", id); ferr == nil && !missing {
			if who != "" {
				m["counterparty"] = who
			}
			if detail != "" {
				m["detail"] = detail
			}
		}
		return agentJSONResult(m), "loaded " + id[:8], true

	case "cancel_message":
		id := strings.ToLower(agentStrArg(args, "id"))
		if !uuidRe.MatchString(id) {
			return "Invalid message id.", "invalid id", false
		}
		if err := s.WSCancel(ctx, sc, id); err != nil {
			if e, isE := IsError(err); isE && e.Status < 500 {
				msg := e.Message
				if msg == "" {
					msg = "Could not cancel message (" + e.Code + ")."
				}
				return msg, e.Code, false
			}
			return "Could not cancel message.", "error", false
		}
		h.auditTool(ctx, spec.Name, map[string]any{"message_id": id})
		return agentJSONResult(map[string]any{"cancelled": true, "message_id": id}), "cancelled " + id[:8], true

	case "list_inbound":
		items, more, err := s.ListInbound(ctx, sc.EnvID, sc.Project, sc.Mode, agentStrArg(args, "query"), Page{Limit: agentIntArg(args, "limit", 10, 20)})
		if err != nil {
			return "Could not list inbound mail.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "inbound email", "inbound emails"), true

	case "get_inbound":
		id := strings.ToLower(agentStrArg(args, "id"))
		if !uuidRe.MatchString(id) {
			return "Invalid inbound id.", "invalid id", false
		}
		title, detail, who, missing, err := s.agentFacts(ctx, sc, "inbound", id)
		if err != nil || missing {
			return "Inbound message not found in this live environment.", "not found", false
		}
		return agentJSONResult(map[string]any{"id": id, "title": title, "counterparty": who, "detail": detail}), "loaded " + id[:8], true

	case "reply_inbound":
		id := strings.ToLower(agentStrArg(args, "inbound_id"))
		if !uuidRe.MatchString(id) {
			return "Invalid inbound_id.", "invalid id", false
		}
		body := strings.TrimSpace(agentStrArg(args, "text"))
		if body == "" {
			return "Reply text is required. Nothing was sent.", "empty text", false
		}
		if len(body) > 8000 {
			return "Reply text is too long. Nothing was sent.", "text too long", false
		}
		msgID, refuseMsg, err := s.agentReplyInbound(ctx, sc, u, id, body)
		if err != nil {
			h.execErr = err
			return "The reply could not be sent.", "send error", false
		}
		if msgID == "" {
			return refuseMsg, "refused", false
		}
		h.sent = append(h.sent, AgentSent{WorkID: id, MessageID: msgID})
		h.auditTool(ctx, spec.Name, map[string]any{"inbound_id": id, "message_id": msgID})
		return agentJSONResult(map[string]any{"sent": true, "message_id": msgID, "in_reply_to": id}), "replied " + msgID[:8], true

	case "list_contacts":
		items, more, err := s.ListContacts(ctx, sc, ContactFilter{
			Query:  agentStrArg(args, "query"),
			Status: agentStrArg(args, "status"),
		}, Page{Limit: agentIntArg(args, "limit", 10, 20)})
		if err != nil {
			return "Could not list contacts.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "contact", "contacts"), true

	case "list_contact_lists":
		items, err := s.ListLists(ctx, sc)
		if err != nil {
			return "Could not list contact lists.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items}), agentCountLabel(len(items), "list", "lists"), true

	case "upsert_contact":
		email := agentStrArg(args, "email")
		if email == "" {
			return "Contact email is required.", "missing email", false
		}
		attrs, _ := args["attributes"].(map[string]any)
		id, created, err := s.UpsertContact(ctx, sc, ContactInput{
			Email:      email,
			Name:       agentStrArg(args, "name"),
			Attributes: attrs,
			Lists:      agentStrSliceArg(args, "lists"),
		})
		if err != nil {
			if e, isE := IsError(err); isE && e.Status < 500 && e.Message != "" {
				return e.Message, e.Code, false
			}
			return "Could not save contact.", "error", false
		}
		action := "updated"
		if created {
			action = "created"
		}
		h.auditTool(ctx, spec.Name, map[string]any{"contact_id": id, "created": created})
		return agentJSONResult(map[string]any{"id": id, "created": created}), action + " contact", true

	case "list_campaigns":
		items, more, err := s.ListCampaigns(ctx, sc, Page{Limit: agentIntArg(args, "limit", 10, 20)})
		if err != nil {
			return "Could not list campaigns.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "campaign", "campaigns"), true

	case "get_campaign":
		id := strings.ToLower(agentStrArg(args, "id"))
		if !uuidRe.MatchString(id) {
			return "Invalid campaign id.", "invalid id", false
		}
		c, err := s.GetCampaign(ctx, sc, id)
		if err != nil {
			return "Campaign not found in this live environment.", "not found", false
		}
		return agentJSONResult(c), "loaded " + id[:8], true

	case "campaign_action":
		id := strings.ToLower(agentStrArg(args, "id"))
		action := strings.ToLower(agentStrArg(args, "action"))
		if !uuidRe.MatchString(id) {
			return "Invalid campaign id.", "invalid id", false
		}
		if action != "pause" && action != "resume" && action != "cancel" {
			return "Action must be pause, resume, or cancel.", "invalid action", false
		}
		if err := s.CampaignAction(ctx, sc, id, action); err != nil {
			if e, isE := IsError(err); isE && e.Status < 500 {
				msg := e.Message
				if msg == "" {
					msg = "Campaign action failed (" + e.Code + ")."
				}
				return msg, e.Code, false
			}
			return "Could not update campaign.", "error", false
		}
		h.auditTool(ctx, spec.Name, map[string]any{"campaign_id": id, "action": action})
		return agentJSONResult(map[string]any{"ok": true, "campaign_id": id, "action": action}), action + "d " + id[:8], true

	case "list_domains":
		items, more, err := s.WSDomains(ctx, sc, agentStrArg(args, "query"), false, Page{Limit: agentIntArg(args, "limit", 20, 20)})
		if err != nil {
			return "Could not list domains.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "domain", "domains"), true

	case "get_domain_dns":
		id := strings.ToLower(agentStrArg(args, "id"))
		if !uuidRe.MatchString(id) {
			return "Invalid domain id.", "invalid id", false
		}
		dom, err := s.WSDomain(ctx, sc, id)
		if err != nil {
			return "Domain not found in this project.", "not found", false
		}
		dns, derr := s.ManualDNSRecords(ctx, sc, id)
		if derr == nil && dns != nil {
			dom["required_dns"] = dns
		}
		name, _ := dom["name"].(string)
		if name == "" {
			name = id[:8]
		}
		return agentJSONResult(dom), "DNS for " + name, true

	case "list_projects":
		if u == nil {
			return "No signed-in user context.", "unauthorized", false
		}
		items, more, err := s.ProjectsOf(ctx, u, false, Page{Limit: agentIntArg(args, "limit", 20, 30)})
		if err != nil {
			return "Could not list projects.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "project", "projects"), true

	case "operator_overview":
		snap, err := s.PlatformSnapshot(ctx)
		if err != nil {
			return "Could not load operator overview.", "query failed", false
		}
		return agentJSONResult(snap), "platform snapshot", true

	case "list_operator_alerts":
		openOnly := agentBoolArg(args, "open_only", true)
		items, more, err := s.ListAlerts(ctx, openOnly, Page{Limit: agentIntArg(args, "limit", 10, 20)})
		if err != nil {
			return "Could not list operator alerts.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "alert", "alerts"), true

	case "list_templates":
		items, more, err := s.WSTemplates(ctx, sc, Page{Limit: agentIntArg(args, "limit", 15, 25)})
		if err != nil {
			return "Could not list templates.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "template", "templates"), true

	case "list_newsletters":
		items, more, err := s.ListNewsletters(ctx, sc, Page{Limit: agentIntArg(args, "limit", 15, 25)})
		if err != nil {
			return "Could not list newsletters.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "newsletter", "newsletters"), true

	case "get_newsletter":
		id := agentStrArg(args, "id")
		if !uuidRe.MatchString(id) {
			return "Invalid newsletter ID.", "invalid id", false
		}
		n, err := s.GetNewsletter(ctx, sc, id)
		if err != nil {
			return "Newsletter not found in this project.", "not found", false
		}
		return agentJSONResult(n), "newsletter " + id[:8], true

	case "list_webhooks":
		items, more, err := s.WSWebhooks(ctx, sc, Page{Limit: agentIntArg(args, "limit", 15, 25)})
		if err != nil {
			return "Could not list webhooks.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "webhook", "webhooks"), true

	case "list_webhook_deliveries":
		endpointID := agentStrArg(args, "endpoint_id")
		if endpointID != "" && !uuidRe.MatchString(endpointID) {
			return "Invalid webhook endpoint ID.", "invalid id", false
		}
		items, more, err := s.WSDeliveries(ctx, sc, endpointID, agentStrArg(args, "state"), Page{Limit: agentIntArg(args, "limit", 15, 25)})
		if err != nil {
			return "Could not list webhook deliveries.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "delivery", "deliveries"), true

	case "list_suppressions":
		items, more, err := s.WSSuppressions(ctx, sc, agentStrArg(args, "source"), Page{Limit: agentIntArg(args, "limit", 15, 25)})
		if err != nil {
			return "Could not list suppressions.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "suppression", "suppressions"), true

	case "list_bounces":
		items, more, err := s.WSBounces(ctx, sc, agentStrArg(args, "type"), Page{Limit: agentIntArg(args, "limit", 15, 25)})
		if err != nil {
			return "Could not list bounces.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "bounce", "bounces"), true

	case "list_unsubscribes":
		items, more, err := s.WSUnsubscribes(ctx, sc, Page{Limit: agentIntArg(args, "limit", 15, 25)})
		if err != nil {
			return "Could not list unsubscribes.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "unsubscribe", "unsubscribes"), true

	case "check_recipients":
		emails := agentStrSliceArg(args, "emails")
		if len(emails) == 0 {
			return "Provide at least one email address.", "invalid input", false
		}
		if len(emails) > 20 {
			emails = emails[:20]
		}
		res, err := s.CheckRecipients(ctx, sc, emails, agentBoolArg(args, "bulk", false))
		if err != nil {
			return "Could not check recipients.", "query failed", false
		}
		return agentJSONResult(map[string]any{"results": res}), agentCountLabel(len(res), "recipient checked", "recipients checked"), true

	case "list_mailboxes":
		items, more, err := s.ListMailboxes(ctx, sc, Page{Limit: agentIntArg(args, "limit", 15, 25)})
		if err != nil {
			return "Could not list mailboxes.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "mailbox", "mailboxes"), true

	case "list_blocked_senders":
		items, err := s.ListBlocked(ctx, sc)
		if err != nil {
			return "Could not list blocked senders.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items}), agentCountLabel(len(items), "blocked sender", "blocked senders"), true

	case "list_drafts":
		items, more, err := s.ListDraftsMail(ctx, sc, Page{Limit: agentIntArg(args, "limit", 15, 25)})
		if err != nil {
			return "Could not list drafts.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "draft", "drafts"), true

	case "list_automation_rules":
		items, err := s.ListRules(ctx, sc)
		if err != nil {
			return "Could not list automation rules.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items}), agentCountLabel(len(items), "rule", "rules"), true

	case "list_segments":
		items, err := s.ListSegments(ctx, sc)
		if err != nil {
			return "Could not list segments.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items}), agentCountLabel(len(items), "segment", "segments"), true

	case "list_forms":
		items, err := s.ListForms(ctx, sc)
		if err != nil {
			return "Could not list forms.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items}), agentCountLabel(len(items), "form", "forms"), true

	case "list_form_submissions":
		formID := agentStrArg(args, "form_id")
		if formID != "" && !uuidRe.MatchString(formID) {
			return "Invalid form ID.", "invalid id", false
		}
		items, more, err := s.ListFormSubmissions(ctx, sc, FormSubmissionFilter{
			FormID: formID,
			State:  agentStrArg(args, "state"),
		}, Page{Limit: agentIntArg(args, "limit", 15, 25)})
		if err != nil {
			return "Could not list form submissions.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "submission", "submissions"), true

	case "list_chat_conversations":
		items, more, err := s.ListChatConversations(ctx, sc, ChatConversationFilter{
			State: agentStrArg(args, "state"),
		}, Page{Limit: agentIntArg(args, "limit", 15, 25)})
		if err != nil {
			return "Could not list chat conversations.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "conversation", "conversations"), true

	case "get_chat_conversation":
		id := agentStrArg(args, "id")
		if !uuidRe.MatchString(id) {
			return "Invalid conversation ID.", "invalid id", false
		}
		conv, err := s.GetChatConversation(ctx, sc, id)
		if err != nil {
			return "Conversation not found in this project.", "not found", false
		}
		return agentJSONResult(conv), "conversation " + id[:8], true

	case "list_members":
		items, err := s.ListMembers(ctx, sc)
		if err != nil {
			return "Could not list project members.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items}), agentCountLabel(len(items), "member", "members"), true

	case "list_api_keys":
		items, more, err := s.WSKeys(ctx, sc, Page{Limit: agentIntArg(args, "limit", 15, 25)})
		if err != nil {
			return "Could not list API keys.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "API key", "API keys"), true

	case "list_senders":
		items, more, err := s.WSSenders(ctx, sc, Page{Limit: agentIntArg(args, "limit", 20, 30)})
		if err != nil {
			return "Could not list sender addresses.", "query failed", false
		}
		return agentJSONResult(map[string]any{"items": items, "has_more": more}), agentCountLabel(len(items), "sender", "senders"), true

	case "send_email":
		to := strings.TrimSpace(agentStrArg(args, "to"))
		subject := strings.TrimSpace(agentStrArg(args, "subject"))
		text := strings.TrimSpace(agentStrArg(args, "text"))
		html := strings.TrimSpace(agentStrArg(args, "html"))
		from := strings.TrimSpace(agentStrArg(args, "from"))
		if to == "" {
			return "A recipient email address (to) is required.", "missing recipient", false
		}
		if subject == "" {
			return "A subject line is required.", "missing subject", false
		}
		if text == "" && html == "" {
			return "Provide text or html body content.", "missing body", false
		}
		if len(text) > 16000 || len(html) > 64000 {
			return "Email body is too long. Nothing was sent.", "body too long", false
		}
		if from == "" {
			err := s.Pool.QueryRow(ctx, `SELECT si.email FROM sender_identities si WHERE si.environment_id=$1 AND si.is_default AND si.disabled_at IS NULL
ORDER BY (si.purpose='transactional') DESC, si.created_at LIMIT 1`, sc.EnvID).Scan(&from)
			if errors.Is(err, db.ErrNoRows) {
				return "No default sender is set for Live. Pass an approved from address or set a default sender in Sender addresses.", "no default sender", false
			}
			if err != nil {
				h.execErr = unavailable("agent_sender", err)
				return "Could not look up default sender. Nothing was sent.", "sender lookup failed", false
			}
		}
		userID := ""
		if u != nil {
			userID = u.ID
		}
		in := ComposeInput{
			From:    from,
			To:      to,
			CC:      agentStrSliceArg(args, "cc"),
			ReplyTo: strings.TrimSpace(agentStrArg(args, "reply_to")),
			Subject: subject,
			Text:    text,
			HTML:    html,
			SendAt:  strings.TrimSpace(agentStrArg(args, "send_at")),
		}
		idemKey := agentIdemKey("send:"+to+":"+subject+":"+from, text+"\n"+html)
		acc, err := s.Compose(ctx, sc, userID, idemKey, in)
		if err != nil {
			if e, ok := IsError(err); ok && e.Status < 500 {
				msg := e.Message
				if msg == "" {
					msg = "The send was refused (" + e.Code + ")."
				}
				return msg, "send refused", false
			}
			h.execErr = err
			return "Could not send email. Nothing was queued.", "send error", false
		}
		h.auditTool(ctx, "send_email", map[string]any{"message_id": acc.ID, "to": to, "from": from, "subject": subject})
		h.sent = append(h.sent, AgentSent{MessageID: acc.ID})
		return agentJSONResult(map[string]any{
			"status":     "queued",
			"message_id": acc.ID,
			"from":       from,
			"to":         to,
			"subject":    subject,
		}), "sent to " + to, true
	}

	return "Unknown tool. Nothing was done.", "unknown tool", false
}

// agentReplyInbound sends a plain-text reply strictly to the verified sender of
// an inbound message in this Live environment using the project's default Live sender.
func (s *Service) agentReplyInbound(ctx context.Context, sc *Scope, u *AdminUser, inboundID, text string) (string, string, error) {
	title, _, who, missing, err := s.agentFacts(ctx, sc, "inbound", inboundID)
	if err != nil {
		return "", "", err
	}
	if missing {
		return "", "That inbound message is not in this live environment. Nothing was sent.", nil
	}
	if who == "" {
		return "", "This inbound message has no reply address. Nothing was sent.", nil
	}
	var from string
	err = s.Pool.QueryRow(ctx, `SELECT si.email FROM sender_identities si WHERE si.environment_id=$1 AND si.is_default AND si.disabled_at IS NULL
ORDER BY (si.purpose='transactional') DESC, si.created_at LIMIT 1`, sc.EnvID).Scan(&from)
	if errors.Is(err, db.ErrNoRows) {
		return "", "No default sender is set for Live. Nothing was sent.", nil
	}
	if err != nil {
		return "", "", unavailable("agent_sender", err)
	}
	userID := ""
	if u != nil {
		userID = u.ID
	}
	in := ComposeInput{
		From:      from,
		To:        who,
		Subject:   agentSubject("inbound", title),
		Text:      text,
		InReplyTo: inboundID,
	}
	acc, err := s.Compose(ctx, sc, userID, agentIdemKey("inbound:"+inboundID, text), in)
	if err != nil {
		if e, ok := IsError(err); ok && e.Status < 500 {
			msg := e.Message
			if msg == "" {
				msg = "The send was refused (" + e.Code + "). Nothing else was changed."
			}
			return "", msg, nil
		}
		return "", "", err
	}
	return acc.ID, "", nil
}
