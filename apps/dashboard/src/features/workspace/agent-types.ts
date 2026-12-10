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

export type AgentReply = {
  type: string;
  text?: string;
  closed?: string[];
  sent?: { work_id: string; message_id: string }[];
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
    key: "messages",
    label: "Other messages",
    description: "List and inspect sent messages in this project's Live environment.",
  },
  {
    key: "inbound",
    label: "Other inbound mail",
    description: "List and read inbound messages in this project's Live environment.",
  },
  {
    key: "contacts",
    label: "Contacts",
    description: "Search and list contacts and subscription status in this project.",
  },
  {
    key: "campaigns",
    label: "Campaigns",
    description: "List and inspect bulk campaigns in this project.",
  },
  {
    key: "domains",
    label: "Domains",
    description: "Inspect project domains and their SPF, DKIM, DMARC, and MX verification status.",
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

export function replyLead(reply: AgentReply, phrase: (text: string) => string) {
  switch (reply.type) {
    case "idle":
      return phrase(
        "Nothing is open yet. Enable scopes in Settings or attach a live message with +.",
      );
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
