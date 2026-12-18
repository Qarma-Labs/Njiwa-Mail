export type AgentWork = {
  id: string;
  kind: string;
  object_id: string;
  title: string;
  actions: string;
  status: string;
  detail?: string;
  counterparty?: string;
  missing?: boolean;
  created_at: string;
};

export type AgentStepTrace = {
  tool: string;
  scope: string;
  summary?: string;
  ok: boolean;
};

export type AgentReply = {
  type: string;
  text?: string;
  closed?: string[];
  sent?: { work_id: string; message_id: string }[];
  steps?: AgentStepTrace[];
};

export type AgentTurn = {
  id: string;
  role: string;
  body?: string;
  reply?: AgentReply | null;
  created_at: string;
};

export type AgentDesk = {
  open: AgentWork[];
  done: AgentWork[];
  messages: AgentTurn[];
  usage_micros: number;
  spend_cap_micros: number;
  stopped: boolean;
  provider_configured: boolean;
  provider?: string;
  model?: string;
  key_hint?: string;
  input_micros_per_million: number;
  output_micros_per_million: number;
  scopes: string[];
  operator: boolean;
};

export type AgentScopeOption = {
  key: string;
  label: string;
  description: string;
  operatorOnly?: boolean;
};

export const AGENT_SCOPE_OPTIONS: AgentScopeOption[] = [
  {
    key: "sending",
    label: "Send email",
    description:
      "List approved sender addresses and compose/send new Live emails to any recipient (requires developer+ role).",
  },
  {
    key: "messages",
    label: "Other messages",
    description:
      "List, inspect, and cancel queued or scheduled sent messages in this project's Live environment.",
  },
  {
    key: "inbound",
    label: "Other inbound mail",
    description: "List, read, and reply to inbound emails in this project's Live environment.",
  },
  {
    key: "contacts",
    label: "Contacts",
    description: "Search contacts and lists, and create or update contacts in this project.",
  },
  {
    key: "campaigns",
    label: "Campaigns",
    description: "List, inspect, and pause, resume, or cancel bulk campaigns in this project.",
  },
  {
    key: "domains",
    label: "Domains",
    description:
      "Inspect project domains and their SPF, DKIM, DMARC, and MX verification status and required DNS records.",
  },
  {
    key: "templates",
    label: "Templates & newsletters",
    description: "List and inspect email templates and newsletter issues in this project.",
  },
  {
    key: "webhooks",
    label: "Webhooks & deliveries",
    description: "Inspect webhook endpoints and recent delivery attempts or failures.",
  },
  {
    key: "deliverability",
    label: "Deliverability & suppressions",
    description:
      "Inspect suppressions, bounces, unsubscribes, and preflight-check recipient addresses.",
  },
  {
    key: "mailboxes",
    label: "Mailboxes & drafts",
    description: "List inbound mailboxes, blocked senders, and saved email drafts.",
  },
  {
    key: "automations",
    label: "Automations & segments",
    description: "Inspect automation rules and dynamic audience segments.",
  },
  {
    key: "channels",
    label: "Forms & live chat",
    description: "Inspect web forms, form submissions, and live chat conversations.",
  },
  {
    key: "team",
    label: "Members & API keys",
    description: "List project members, roles, and API key metadata (never raw secrets).",
  },
  {
    key: "projects",
    label: "Other projects",
    description: "List other projects that the signed-in member has access to.",
  },
  {
    key: "operator",
    label: "The operator API",
    description:
      "Read installation-wide platform health, queues, and open alerts (operators only).",
    operatorOnly: true,
  },
];

export const AGENT_PROVIDER_DEFAULTS: Record<string, string> = {
  openai: "gpt-4o-mini",
  anthropic: "claude-sonnet-4-20250514",
  grok: "grok-3-mini",
  gemini: "gemini-4-hydrogen",
  subq: "subq-savant-latest",
};

export function money(micros: number) {
  return (micros / 1_000_000).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

export function kindLabel(kind: string, phrase: (text: string) => string) {
  return kind === "inbound" ? phrase("Inbound") : phrase("Sent message");
}

const TOOL_LABELS: Record<string, string> = {
  get_agent_capabilities: "Check agent scopes",
  list_messages: "List messages",
  get_message: "Inspect message",
  cancel_message: "Cancel message",
  list_inbound: "List inbound mail",
  get_inbound: "Read inbound mail",
  reply_inbound: "Reply to inbound",
  list_contacts: "Search contacts",
  list_contact_lists: "List contact lists",
  upsert_contact: "Save contact",
  list_campaigns: "List campaigns",
  get_campaign: "Inspect campaign",
  campaign_action: "Update campaign",
  list_domains: "List domains",
  get_domain_dns: "Inspect domain DNS",
  list_projects: "List projects",
  operator_overview: "Platform health",
  list_operator_alerts: "Operator alerts",
  list_templates: "List templates",
  list_newsletters: "List newsletters",
  get_newsletter: "Inspect newsletter",
  list_webhooks: "List webhooks",
  list_webhook_deliveries: "Webhook deliveries",
  list_suppressions: "List suppressions",
  list_bounces: "List bounces",
  list_unsubscribes: "List unsubscribes",
  check_recipients: "Check recipients",
  list_mailboxes: "List mailboxes",
  list_blocked_senders: "Blocked senders",
  list_drafts: "List drafts",
  list_automation_rules: "Automation rules",
  list_segments: "List segments",
  list_forms: "List forms",
  list_form_submissions: "Form submissions",
  list_chat_conversations: "Chat conversations",
  get_chat_conversation: "Read chat conversation",
  list_members: "List members",
  list_api_keys: "List API keys",
  list_senders: "List senders",
  send_email: "Send email",
  send_on_work: "Send reply",
};

export function toolLabel(tool: string, phrase: (text: string) => string) {
  const label = TOOL_LABELS[tool];
  return label ? phrase(label) : tool;
}

export function replyLead(reply: AgentReply, phrase: (text: string) => string) {
  switch (reply.type) {
    case "idle":
      return phrase("The agent is ready. Ask a question or enable scopes in Settings.");
    case "closed":
      return phrase("That item is outside the agent's current scope.");
    case "stopped":
      return phrase("The agent is stopped.");
    case "capped":
      return phrase("The spend cap is reached.");
    case "status":
      return phrase("Configure an AI provider in Settings so the agent can answer.");
    case "error":
      return phrase("The provider did not answer.");
    default:
      if (reply.text) return reply.text;
      if (reply.sent && reply.sent.length > 0) return "";
      return phrase("The agent had nothing to add.");
  }
}
