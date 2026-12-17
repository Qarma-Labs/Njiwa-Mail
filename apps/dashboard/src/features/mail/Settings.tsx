import { useEffect, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowUpRight, Bot, Server, ShieldCheck, Users } from "lucide-react";
import { Link } from "react-router-dom";
import { Button } from "@/components/ui/button";
import { admin } from "@/lib/admin-api";
import { useWorkspace, useWsKey } from "@/features/workspace/context";
import { usePhrase } from "@/features/i18n/i18n";
import { Field, inputClass, run, selectClass } from "@/features/workspace/ui";
import {
  AGENT_PROVIDER_DEFAULTS,
  AGENT_SCOPE_OPTIONS,
  money,
  type AgentDesk,
} from "@/features/workspace/agent-types";

const access = [
  {
    path: "users",
    title: "Users",
    detail: "People who can sign in, and who may manage the installation.",
    icon: Users,
  },
  {
    path: "mail-server",
    title: "Delivery infrastructure",
    detail: "How this installation hands mail to a server.",
    icon: Server,
  },
  {
    path: "privacy",
    title: "Recipient privacy",
    detail: "Export or delete the personal data held for a recipient.",
    icon: ShieldCheck,
  },
] as const;

const groups: { title: string; keys: { key: string; label: string; hint: string }[] }[] = [
  {
    title: "Sign-in",
    keys: [
      {
        key: "login_attempts_per_account",
        label: "Sign-in attempts per account",
        hint: "Sign-in attempts allowed for one account in 15 minutes.",
      },
      {
        key: "login_attempts_per_ip",
        label: "Sign-in attempts per address",
        hint: "Sign-in attempts allowed from one network address in 15 minutes.",
      },
    ],
  },
  {
    title: "Bounce alerts",
    keys: [
      {
        key: "bounce_alert_min_volume",
        label: "Minimum volume",
        hint: "Submissions in the last hour before a bounce rate raises an alert.",
      },
      {
        key: "bounce_alert_hard_percent",
        label: "Hard bounce percent",
        hint: "Hard bounces as a percent of submissions in the last hour.",
      },
      {
        key: "bounce_alert_policy_percent",
        label: "Policy bounce percent",
        hint: "Policy bounces as a percent of submissions in the last hour.",
      },
    ],
  },
  {
    title: "New projects",
    keys: [
      {
        key: "default_send_per_minute",
        label: "Sends per minute",
        hint: "Send rate applied when a project is created.",
      },
      {
        key: "default_send_per_day",
        label: "Sends per day",
        hint: "Daily send limit applied when a project is created.",
      },
    ],
  },
  {
    title: "Retention",
    keys: [
      {
        key: "inbound_retention_days",
        label: "Inbound mail (days)",
        hint: "How long received mail is kept.",
      },
      {
        key: "delivery_events_retention_days",
        label: "Delivery evidence (days)",
        hint: "How long delivery events are kept.",
      },
      {
        key: "installer_receipts_retention_days",
        label: "Installer receipts (days)",
        hint: "How long installer receipts are kept.",
      },
      {
        key: "audit_retention_days",
        label: "Audit log (days)",
        hint: "How long audit entries are kept, at least 90. Older entries are removed oldest first and the integrity chain stays verifiable.",
      },
    ],
  },
  {
    title: "Webhooks",
    keys: [
      {
        key: "webhook_auto_disable_after",
        label: "Failures before disable",
        hint: "Consecutive failed deliveries before a webhook is turned off.",
      },
    ],
  },
];

const known = new Set(groups.flatMap((g) => g.keys.map((k) => k.key)));

function AgentSettingsSection() {
  const phrase = usePhrase();
  const { api, info, project } = useWorkspace();
  const key = useWsKey();
  const client = useQueryClient();
  const canWrite = info?.role === "developer" || info?.role === "admin" || info?.role === "owner";
  const canManageScopes = info?.role === "admin" || info?.role === "owner";
  const q = useQuery({
    queryKey: key("agent"),
    queryFn: () => api.get<AgentDesk>("/agent"),
  });
  const desk = q.data;

  const [provider, setProvider] = useState("openai");
  const [model, setModel] = useState("");
  const [apiKey, setApiKey] = useState("");
  const [inputUsd, setInputUsd] = useState("");
  const [outputUsd, setOutputUsd] = useState("");
  const [cap, setCap] = useState("");
  const [scopes, setScopes] = useState<string[]>([]);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!desk) return;
    setProvider(desk.provider || "openai");
    setModel(desk.model || "");
    setInputUsd(
      desk.input_micros_per_million ? String(desk.input_micros_per_million / 1_000_000) : "",
    );
    setOutputUsd(
      desk.output_micros_per_million ? String(desk.output_micros_per_million / 1_000_000) : "",
    );
    setCap(desk.spend_cap_micros ? String(desk.spend_cap_micros / 1_000_000) : "");
    setScopes(desk.scopes ?? []);
  }, [desk]);

  const saveDesk = (next: AgentDesk) => client.setQueryData(key("agent"), next);
  const refresh = () => client.invalidateQueries({ queryKey: key("agent") });

  const toggleScope = (scopeKey: string) => {
    setScopes((cur) =>
      cur.includes(scopeKey) ? cur.filter((s) => s !== scopeKey) : [...cur, scopeKey],
    );
  };

  return (
    <section
      id="agent-settings"
      className="space-y-5 rounded-xl border bg-card p-5"
      aria-labelledby="agent-settings-heading"
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 id="agent-settings-heading" className="flex items-center gap-2 text-lg font-semibold">
            <Bot size={18} aria-hidden />
            {phrase("AI Agent")}
          </h2>
          <p className="mt-1 text-sm text-muted-foreground">
            {phrase(
              "Configure the AI provider, spend cap, stop switch, and workspace scopes for this project's agent.",
            )}
          </p>
        </div>
        {desk && (
          <span className="rounded-full border border-[var(--od-border)] px-2.5 py-0.5 text-xs text-muted-foreground">
            {project} · Live
          </span>
        )}
      </div>

      {q.isPending ? (
        <p role="status" className="text-sm text-muted-foreground">
          {phrase("Loading agent settings…")}
        </p>
      ) : q.error ? (
        <p role="alert" className="text-sm text-destructive">
          {q.error.message}
        </p>
      ) : desk ? (
        <div className="grid gap-5 lg:grid-cols-2">
          {/* Spend cap & stop/resume */}
          <div className="space-y-4 rounded-lg border bg-background p-4">
            <div>
              <h3 className="font-semibold">{phrase("Spend so far")}</h3>
              <p className="mt-1 text-2xl font-semibold tabular-nums">
                ${money(desk.usage_micros)}
              </p>
              <p className="mt-1 text-xs text-muted-foreground">
                {desk.spend_cap_micros > 0
                  ? `${phrase("Spend cap")} $${money(desk.spend_cap_micros)}`
                  : phrase("No cap")}
              </p>
            </div>
            {canWrite && (
              <form
                className="space-y-3"
                onSubmit={async (e) => {
                  e.preventDefault();
                  const usd = cap.trim() === "" ? 0 : Number(cap);
                  if (!Number.isFinite(usd) || busy) return;
                  setBusy(true);
                  const next = await run(
                    () => api.send<AgentDesk>("/agent/cap", "PUT", { usd }),
                    phrase("Cap saved."),
                  );
                  setBusy(false);
                  if (next) saveDesk(next);
                }}
              >
                <Field label={phrase("Dollars")} hint={phrase("Zero means no cap.")}>
                  <input
                    className={inputClass}
                    inputMode="decimal"
                    value={cap}
                    onChange={(e) => setCap(e.target.value)}
                  />
                </Field>
                <div className="flex flex-wrap gap-2">
                  <Button type="submit" variant="outline" disabled={busy}>
                    {phrase("Save cap")}
                  </Button>
                  {desk.stopped ? (
                    <Button
                      type="button"
                      disabled={busy}
                      onClick={async () => {
                        setBusy(true);
                        const next = await run(
                          () => api.send<AgentDesk>("/agent/resume", "POST"),
                          phrase("Agent resumed."),
                        );
                        setBusy(false);
                        if (next) saveDesk(next);
                      }}
                    >
                      {phrase("Resume the agent")}
                    </Button>
                  ) : (
                    <Button
                      type="button"
                      variant="outline"
                      disabled={busy}
                      onClick={async () => {
                        setBusy(true);
                        const next = await run(
                          () => api.send<AgentDesk>("/agent/stop", "POST"),
                          phrase("Agent stopped."),
                        );
                        setBusy(false);
                        if (next) saveDesk(next);
                      }}
                    >
                      {phrase("Stop the agent")}
                    </Button>
                  )}
                </div>
              </form>
            )}
          </div>

          {/* Agent Scopes */}
          <div className="space-y-4 rounded-lg border bg-background p-4">
            <div>
              <h3 className="font-semibold">{phrase("Agent scopes")}</h3>
              <p className="mt-1 text-xs text-muted-foreground">
                {phrase(
                  "Choose which areas of this workspace the agent can read and act on. Write actions honor member roles, spend caps, and audit logs.",
                )}
              </p>
            </div>
            <div className="space-y-2.5">
              {AGENT_SCOPE_OPTIONS.filter((opt) => !opt.operatorOnly || desk.operator).map(
                (opt) => (
                  <label key={opt.key} className="flex items-start gap-2.5 text-sm">
                    <input
                      type="checkbox"
                      className="mt-1"
                      disabled={!canManageScopes || busy}
                      checked={scopes.includes(opt.key)}
                      onChange={() => toggleScope(opt.key)}
                    />
                    <span>
                      <span className="block font-medium">{phrase(opt.label)}</span>
                      <span className="block text-xs text-muted-foreground">
                        {phrase(opt.description)}
                      </span>
                    </span>
                  </label>
                ),
              )}
            </div>
            {canManageScopes && (
              <Button
                type="button"
                variant="outline"
                disabled={busy}
                onClick={async () => {
                  setBusy(true);
                  const next = await run(
                    () => api.send<AgentDesk>("/agent/scopes", "PUT", { scopes }),
                    phrase("Agent scopes saved."),
                  );
                  setBusy(false);
                  if (next) saveDesk(next);
                }}
              >
                {phrase("Save scopes")}
              </Button>
            )}
          </div>

          {/* AI Provider (installation operator) */}
          {desk.operator && (
            <div
              id="agent-provider"
              className="space-y-4 rounded-lg border bg-background p-4 lg:col-span-2"
            >
              <div>
                <h3 className="font-semibold">{phrase("Provider")}</h3>
                <p className="mt-1 text-xs text-muted-foreground">
                  {phrase("The key is stored sealed. It is never shown again.")}
                </p>
                <p className="text-xs text-muted-foreground">
                  {phrase("Used to meter spend here. This is our price, not the provider invoice.")}
                </p>
                {desk.key_hint && (
                  <p className="mt-2 text-sm">
                    {phrase("Current key")}{" "}
                    <code className="rounded bg-muted px-1.5 py-0.5 text-xs">{desk.key_hint}</code>
                  </p>
                )}
              </div>
              <form
                className="grid gap-3 sm:grid-cols-2"
                onSubmit={async (e) => {
                  e.preventDefault();
                  const input = inputUsd.trim() === "" ? 0 : Number(inputUsd);
                  const output = outputUsd.trim() === "" ? 0 : Number(outputUsd);
                  if (!Number.isFinite(input) || !Number.isFinite(output) || busy) return;
                  setBusy(true);
                  const ok = await run(
                    () =>
                      admin.send("/agent/provider", "PUT", {
                        provider,
                        model: model.trim(),
                        key: apiKey,
                        input_usd: input,
                        output_usd: output,
                      }),
                    phrase("Provider key saved."),
                  );
                  setBusy(false);
                  if (ok) {
                    setApiKey("");
                    void refresh();
                  }
                }}
              >
                <Field label={phrase("Provider")}>
                  <select
                    className={selectClass}
                    value={provider}
                    onChange={(e) => setProvider(e.target.value)}
                  >
                    <option value="openai">{phrase("OpenAI")}</option>
                    <option value="anthropic">{phrase("Anthropic")}</option>
                    <option value="grok">{phrase("Grok (xAI)")}</option>
                    <option value="gemini">{phrase("Gemini (Google)")}</option>
                  </select>
                </Field>
                <Field label={phrase("Model")}>
                  <input
                    className={inputClass}
                    placeholder={AGENT_PROVIDER_DEFAULTS[provider] ?? "gpt-4o-mini"}
                    value={model}
                    onChange={(e) => setModel(e.target.value)}
                  />
                </Field>
                <div className="sm:col-span-2">
                  <Field label={phrase("API key")}>
                    <input
                      className={inputClass}
                      type="password"
                      autoComplete="new-password"
                      value={apiKey}
                      onChange={(e) => setApiKey(e.target.value)}
                    />
                  </Field>
                </div>
                <Field label={phrase("Input price per million tokens")}>
                  <input
                    className={inputClass}
                    inputMode="decimal"
                    value={inputUsd}
                    onChange={(e) => setInputUsd(e.target.value)}
                  />
                </Field>
                <Field label={phrase("Output price per million tokens")}>
                  <input
                    className={inputClass}
                    inputMode="decimal"
                    value={outputUsd}
                    onChange={(e) => setOutputUsd(e.target.value)}
                  />
                </Field>
                <div className="flex flex-wrap gap-2 sm:col-span-2">
                  <Button type="submit" disabled={busy}>
                    {phrase("Save provider key")}
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    disabled={busy}
                    onClick={async () => {
                      setBusy(true);
                      const ok = await run(
                        () => admin.send("/agent/provider/test", "POST"),
                        phrase("The provider answered."),
                      );
                      setBusy(false);
                      if (ok) void refresh();
                    }}
                  >
                    {phrase("Test the provider")}
                  </Button>
                </div>
              </form>
            </div>
          )}
        </div>
      ) : null}
    </section>
  );
}

export default function Settings() {
  const { to } = useWorkspace();
  const phrase = usePhrase();
  const client = useQueryClient();
  const q = useQuery({
    queryKey: ["settings"],
    queryFn: () => admin.get<Record<string, number>>("/settings"),
  });
  const [values, setValues] = useState<Record<string, number>>({});
  const [error, setError] = useState("");
  const [saved, setSaved] = useState(false);
  useEffect(() => {
    if (q.data) setValues(q.data);
  }, [q.data]);
  const save = async () => {
    setError("");
    setSaved(false);
    try {
      await admin.send("/settings", "PUT", values);
      setSaved(true);
      client.invalidateQueries({ queryKey: ["settings"] });
    } catch (e) {
      setError(e instanceof Error ? e.message : phrase("Request failed"));
    }
  };
  const extra = Object.keys(values)
    .filter((key) => key !== "require_mfa" && !known.has(key))
    .sort();
  const listing = extra.length
    ? [
        ...groups,
        {
          title: "Other",
          keys: extra.map((key) => ({ key, label: key.replaceAll("_", " "), hint: "" })),
        },
      ]
    : groups;

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-bold">{phrase("Settings")}</h1>
      <p className="text-muted-foreground">{phrase("Operator limits and retention settings.")}</p>
      <section className="space-y-4 rounded-xl border bg-card p-5">
        <div>
          <h2 className="text-lg font-semibold">{phrase("Shared access")}</h2>
          <p className="mt-1 text-sm text-muted-foreground">
            {phrase("Every enabled user is an admin and can access all pages and settings.")}
          </p>
        </div>
        <nav aria-label={phrase("Administration settings")} className="grid gap-3 md:grid-cols-3">
          {access.map((item) => (
            <Link
              key={item.path}
              to={to(item.path)}
              className="group flex h-full flex-col rounded-lg border bg-background p-4 transition hover:border-primary hover:bg-primary/5 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              <span className="flex items-start justify-between gap-3">
                <span className="flex size-9 items-center justify-center rounded-md bg-primary/10 text-primary">
                  <item.icon size={18} aria-hidden />
                </span>
                <ArrowUpRight
                  size={16}
                  aria-hidden
                  className="text-muted-foreground transition group-hover:text-primary"
                />
              </span>
              <span className="mt-3 font-medium">{phrase(item.title)}</span>
              <span className="mt-1 text-xs leading-5 text-muted-foreground">
                {phrase(item.detail)}
              </span>
            </Link>
          ))}
        </nav>
      </section>
      <AgentSettingsSection />
      {q.isPending ? (
        <p role="status">{phrase("Loading settings…")}</p>
      ) : q.error ? (
        <p role="alert">{q.error.message}</p>
      ) : (
        <form
          className="overflow-hidden rounded-xl border bg-card"
          onSubmit={(e) => {
            e.preventDefault();
            void save();
          }}
        >
          <div className="flex items-center justify-between gap-4 border-b px-5 py-4">
            <div>
              <h2 className="font-semibold">{phrase("Limits")}</h2>
              <p className="mt-1 text-sm text-muted-foreground">
                {phrase("Numbers apply to the whole installation.")}
              </p>
            </div>
          </div>
          <label className="flex items-start gap-3 border-b px-5 py-4">
            <input
              type="checkbox"
              className="mt-1"
              checked={values.require_mfa === 1}
              onChange={(e) => setValues({ ...values, require_mfa: e.target.checked ? 1 : 0 })}
            />
            <span>
              <span className="block text-sm font-medium">
                {phrase("Require two-step sign-in for every admin")}
              </span>
              <span className="mt-1 block text-xs text-muted-foreground">
                {phrase("An admin without a second factor is asked to enrol at the next sign-in.")}
              </span>
            </span>
          </label>
          {listing.map((group) => (
            <section key={group.title}>
              <h3 className="border-b bg-muted/40 px-5 py-2 text-xs font-semibold tracking-wide text-muted-foreground uppercase">
                {phrase(group.title)}
              </h3>
              <ul>
                {group.keys.map((field) => (
                  <li
                    key={field.key}
                    className="grid gap-3 border-b px-5 py-4 last:border-b-0 sm:grid-cols-[1fr_8rem] sm:items-center"
                  >
                    <label htmlFor={field.key}>
                      <span className="block text-sm font-medium">{phrase(field.label)}</span>
                      {field.hint && (
                        <span className="mt-1 block text-xs text-muted-foreground">
                          {phrase(field.hint)}
                        </span>
                      )}
                    </label>
                    <input
                      id={field.key}
                      type="number"
                      min="0"
                      value={values[field.key] ?? ""}
                      onChange={(e) =>
                        setValues({ ...values, [field.key]: Number(e.target.value) })
                      }
                      className={inputClass}
                    />
                  </li>
                ))}
              </ul>
            </section>
          ))}
          <div className="flex flex-wrap items-center gap-3 border-t bg-muted/20 px-5 py-4">
            <button type="submit" className="rounded bg-primary px-4 py-2 text-primary-foreground">
              {phrase("Save settings")}
            </button>
            {error && (
              <p role="alert" className="text-sm text-destructive">
                {error}
              </p>
            )}
            {saved && (
              <p role="status" className="text-sm">
                {phrase("Settings saved.")}
              </p>
            )}
          </div>
        </form>
      )}
    </div>
  );
}
