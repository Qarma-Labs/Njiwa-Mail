import { useEffect, useMemo, useRef, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  AlertTriangle,
  CheckCircle2,
  Circle,
  Cpu,
  Flame,
  Globe,
  HardDrive,
  KeyRound,
  Loader2,
  Lock,
  Mail,
  Package,
  Play,
  RefreshCw,
  Server,
  ShieldCheck,
  Terminal,
  XCircle,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { usePhrase } from "@/features/i18n/i18n";
import { admin } from "@/lib/admin-api";
import { CopyButton, errorMessage, Field, inputClass, Section } from "@/features/workspace/ui";
import {
  hostAgentConnectCommand,
  installationKey,
  useInstallation,
  type PreflightCheck,
} from "./Installation";
import { useDiscovery } from "./Setup";

type Plan = {
  digest: string;
  summary: string;
  packages: string[] | null;
  blockers: string[] | null;
  warnings: string[] | null;
  conflict: string;
};

type Job = {
  state: "idle" | "running" | "done" | "failed";
  kind?: string;
  lines?: string[] | null;
  error?: string;
  result?: string;
  selector?: string;
  receipt_id?: string;
  recorded?: boolean;
  dkim_records?: Record<string, string> | null;
};

type FlowRef = {
  profile_id?: string;
  steps?: { id: string; state: string }[];
};

type InstallPhase = {
  id: string;
  label: string;
  state: "done" | "active" | "pending" | "failed";
};

function deriveInstallPhases(job: Job): InstallPhase[] {
  const lines = (job.lines ?? []).join("\n").toLowerCase();
  const isRollback = job.kind === "rollback";
  const defs = isRollback
    ? [
        { id: "stop", label: "Stop managed services", match: /systemctl|stop|disable/ },
        { id: "restore", label: "Restore backups & firewall", match: /restore|backup|nft/ },
        { id: "verify", label: "Verify host state", match: /ok |rollback|verified/ },
      ]
    : [
        {
          id: "repo",
          label: "Refresh package index & dry-run",
          match: /apt-get update|apt-get -s|dnf|makecache|assumeno/,
        },
        {
          id: "pkgs",
          label: "Install Postfix & OpenDKIM",
          match: /apt-get install|dnf install|debconf-set-selections/,
        },
        {
          id: "maps",
          label: "Build lookup maps, DKIM & mTLS certs",
          match: /postmap|opendkim-genkey|relay_clientcerts/,
        },
        {
          id: "validate",
          label: "Validate config & nftables firewall",
          match: /postfix check|opendkim -n|nft -c|nft -f/,
        },
        {
          id: "services",
          label: "Start & verify mail services",
          match: /systemctl enable|systemctl restart|reload-or-restart/,
        },
      ];

  let highest = -1;
  defs.forEach((d, idx) => {
    if (d.match.test(lines)) highest = idx;
  });

  return defs.map((d, idx) => {
    if (job.state === "done") return { id: d.id, label: d.label, state: "done" };
    if (job.state === "failed") {
      if (idx < highest) return { id: d.id, label: d.label, state: "done" };
      if (idx === Math.max(0, highest)) return { id: d.id, label: d.label, state: "failed" };
      return { id: d.id, label: d.label, state: "pending" };
    }
    if (idx < highest) return { id: d.id, label: d.label, state: "done" };
    if (idx === Math.max(0, highest)) return { id: d.id, label: d.label, state: "active" };
    return { id: d.id, label: d.label, state: "pending" };
  });
}

function suggestBounceDomain(hostname: string): string {
  const clean = hostname.trim().toLowerCase().replace(/\.$/, "");
  const parts = clean.split(".").filter(Boolean);
  if (parts.length < 2) return "";
  const root =
    parts.length >= 3 && /^(mail|smtp|mx|mta|relay)\d*$/.test(parts[0])
      ? parts.slice(1).join(".")
      : clean;
  return `bounce.${root}`;
}

function formatElapsed(sec: number): string {
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

/**
 * Interactive multi-stage Mail Host Setup Wizard powered by the host agent:
 * 1. Server telemetry & live preflight check
 * 2. Smart hostname & bounce-domain configuration + stack preview
 * 3. Structured plan review & digest approval + real-time 5-stage install console
 * 4. Copy-ready DNS records + 1-click connection test & live activation
 */
export function HostInstall() {
  const phrase = usePhrase();
  const client = useQueryClient();
  const [hostname, setHostname] = useState("");
  const [bounce, setBounce] = useState("");
  const [plan, setPlan] = useState<Plan | null>(null);
  const [approved, setApproved] = useState(false);
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  // Interactive preflight & post-install activation state
  const [preflightBusy, setPreflightBusy] = useState(false);
  const [preflightErr, setPreflightErr] = useState("");
  const [preflightChecks, setPreflightChecks] = useState<PreflightCheck[] | null>(null);
  const [actionBusy, setActionBusy] = useState<"test" | "activate" | null>(null);
  const [actionNote, setActionNote] = useState<{ ok: boolean; text: string } | null>(null);
  const [elapsed, setElapsed] = useState(0);

  const termRef = useRef<HTMLDivElement>(null);
  const prevJobState = useRef<string | undefined>(undefined);

  const inst = useInstallation();
  const disc = useDiscovery();
  const flow = useQuery({
    queryKey: ["host-flow"],
    queryFn: () => admin.get<FlowRef>("/installation/host/flow"),
    retry: false,
  });

  const hostAgent = inst.data?.host_agent;
  const agentMissing = hostAgent !== undefined && !hostAgent.connected;
  const installDisabled = hostAgent?.connected && !hostAgent.install_enabled;
  const discReport = disc.data?.report;
  const publicIP = discReport?.host?.public_ips?.[0] ?? "";

  const job = useQuery({
    queryKey: ["host-job"],
    queryFn: () => admin.get<Job>("/installation/host/job"),
    retry: false,
    refetchInterval: (q) => (q.state.data?.state === "running" ? 1500 : false),
  });

  const running = job.data?.state === "running";
  const finishedApply = job.data?.state === "done" && job.data?.kind === "apply";

  // Live elapsed counter while installation runs
  useEffect(() => {
    if (!running) return;
    setElapsed(0);
    const id = window.setInterval(() => setElapsed((n) => n + 1), 1000);
    return () => window.clearInterval(id);
  }, [running, job.data?.kind]);

  // Auto-scroll terminal console to latest line while running
  useEffect(() => {
    if (running && termRef.current) {
      termRef.current.scrollTop = termRef.current.scrollHeight;
    }
  }, [running, job.data?.lines?.length]);

  // Refresh dependent queries automatically when a job transitions to done
  useEffect(() => {
    const cur = job.data?.state;
    if (prevJobState.current === "running" && cur && cur !== "running") {
      void client.invalidateQueries({ queryKey: ["host-flow"] });
      void client.invalidateQueries({ queryKey: ["mail-host"] });
      void client.invalidateQueries({ queryKey: installationKey });
      void client.invalidateQueries({ queryKey: ["installation", "setup"] });
    }
    prevJobState.current = cur;
  }, [job.data?.state, client]);

  const body = () => ({ hostname: hostname.trim(), bounce_domain: bounce.trim() });

  const act = async (fn: () => Promise<void>) => {
    setBusy(true);
    setError("");
    try {
      await fn();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  const runPreflight = async () => {
    setPreflightBusy(true);
    setPreflightErr("");
    try {
      const res = await admin.send<{
        ok: boolean;
        checks: PreflightCheck[];
      }>("/installation/preflight", "POST", {
        hostname: hostname.trim(),
        ip: publicIP,
      });
      setPreflightChecks(res.checks ?? []);
      await client.invalidateQueries({ queryKey: installationKey });
      await client.invalidateQueries({ queryKey: ["host-flow"] });
    } catch (e) {
      setPreflightErr(errorMessage(e));
    } finally {
      setPreflightBusy(false);
    }
  };

  const runProfileAction = async (kind: "test" | "activate") => {
    const pid = flow.data?.profile_id;
    if (!pid) return;
    setActionBusy(kind);
    setActionNote(null);
    try {
      if (kind === "test") {
        await admin.send(`/installation/transport-profiles/${pid}/test`, "POST");
        setActionNote({
          ok: true,
          text: phrase("Connection test passed. You can now activate live delivery."),
        });
      } else {
        await admin.send(`/installation/transport-profiles/${pid}/activate`, "POST", {});
        setActionNote({
          ok: true,
          text: phrase("Managed mail server is now active for live delivery."),
        });
      }
      await Promise.all([
        client.invalidateQueries({ queryKey: ["host-flow"] }),
        client.invalidateQueries({ queryKey: installationKey }),
        client.invalidateQueries({ queryKey: ["mail-host"] }),
      ]);
    } catch (e) {
      setActionNote({ ok: false, text: errorMessage(e) });
    } finally {
      setActionBusy(null);
    }
  };

  const blocked = (plan?.blockers?.length ?? 0) > 0 || !!plan?.conflict;
  const suggestedBounce = useMemo(() => suggestBounceDomain(hostname), [hostname]);

  const phases = useMemo(() => (job.data ? deriveInstallPhases(job.data) : []), [job.data]);
  const completedPhases = phases.filter((p) => p.state === "done").length;
  const progressPct =
    job.data?.state === "done"
      ? 100
      : phases.length > 0
        ? Math.max(10, Math.round(((completedPhases + 0.5) / phases.length) * 100))
        : 0;

  // Determine current top wizard stage (1-4)
  const wizardStage = finishedApply
    ? 4
    : running || plan || job.data?.state === "failed"
      ? 3
      : hostname.trim() || preflightChecks
        ? 2
        : 1;

  const wizardSteps = [
    { n: 1, title: "Server & preflight" },
    { n: 2, title: "Configure host" },
    { n: 3, title: "Plan & install" },
    { n: 4, title: "DNS & activate" },
  ];

  const jobLogText = (job.data?.lines ?? []).join("\n");

  return (
    <Section title={phrase("Set up this mail host")}>
      <p className="mb-4 text-sm text-muted-foreground">
        {phrase(
          "Interactive mail server provisioning for this VPS: preflight checks, reviewable plan, live Postfix + OpenDKIM installation, DNS setup, and one-click activation.",
        )}
      </p>

      {/* Top interactive 4-stage progress stepper */}
      <ol
        aria-label={phrase("Installer stages")}
        className="mb-5 grid grid-cols-2 gap-2 sm:grid-cols-4"
      >
        {wizardSteps.map((s) => {
          const done = wizardStage > s.n || (s.n === 4 && finishedApply);
          const current = wizardStage === s.n && !done;
          return (
            <li
              key={s.n}
              className={
                "flex items-center gap-2 rounded-xl border px-3 py-2 text-xs font-medium " +
                (done
                  ? "border-success/40 bg-success/10 text-foreground"
                  : current
                    ? "border-primary bg-primary/10 text-foreground"
                    : "border-border/70 bg-muted/30 text-muted-foreground")
              }
            >
              <span
                className={
                  "grid size-5 shrink-0 place-items-center rounded-full text-[11px] font-semibold " +
                  (done
                    ? "bg-success text-white"
                    : current
                      ? "bg-primary text-primary-foreground"
                      : "bg-muted text-muted-foreground")
                }
              >
                {done ? "✓" : s.n}
              </span>
              <span className="truncate">{phrase(s.title)}</span>
            </li>
          );
        })}
      </ol>

      {/* Live server telemetry bar */}
      {(discReport || hostAgent !== undefined) && (
        <div className="mb-4 flex flex-wrap items-center gap-2 rounded-xl border bg-muted/30 px-3.5 py-2.5 text-xs">
          {hostAgent !== undefined && (
            <span
              className={
                "inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 font-medium " +
                (hostAgent.connected && hostAgent.install_enabled
                  ? "bg-success/15 text-success"
                  : "bg-warning/15 text-warning")
              }
            >
              {hostAgent.connected && hostAgent.install_enabled ? (
                <CheckCircle2 size={13} aria-hidden />
              ) : (
                <AlertTriangle size={13} aria-hidden />
              )}
              {phrase(
                hostAgent.connected && hostAgent.install_enabled
                  ? "Host agent ready"
                  : hostAgent.connected
                    ? "Host agent (install disabled)"
                    : "Host agent offline",
              )}
            </span>
          )}
          {discReport?.host?.os && (
            <span className="inline-flex items-center gap-1 text-muted-foreground">
              <Server size={13} aria-hidden /> {discReport.host.os}
            </span>
          )}
          {discReport?.host?.cpus ? (
            <span className="inline-flex items-center gap-1 text-muted-foreground">
              <Cpu size={13} aria-hidden /> {discReport.host.cpus} CPU ·{" "}
              {Math.round((discReport.host.mem_total_mb ?? 0) / 1024)} GiB RAM
            </span>
          ) : null}
          {publicIP && (
            <span className="inline-flex items-center gap-1 font-mono text-muted-foreground">
              <Globe size={13} aria-hidden /> {publicIP}
            </span>
          )}
          {hostAgent?.connected && (
            <Button
              type="button"
              size="sm"
              variant="outline"
              className="ml-auto h-7 text-xs"
              disabled={preflightBusy || running}
              onClick={() => void runPreflight()}
            >
              {preflightBusy ? (
                <>
                  <Loader2 size={13} className="animate-spin" aria-hidden />
                  {phrase("Checking server…")}
                </>
              ) : (
                <>
                  <RefreshCw size={13} aria-hidden />
                  {phrase("Run server check")}
                </>
              )}
            </Button>
          )}
        </div>
      )}

      {/* Host agent missing / disabled callout */}
      {(agentMissing || installDisabled) && (
        <div
          role="status"
          className="mb-4 space-y-2 rounded-xl border border-warning/40 bg-warning/10 p-3.5 text-sm"
        >
          <p className="font-medium">
            {phrase(
              agentMissing
                ? "Connect the host agent on your VPS first"
                : "Enable dashboard installation on your host agent",
            )}
          </p>
          <p className="text-xs text-muted-foreground">
            {phrase(
              "Run this single command as root inside your Njiwa-Mail folder on the VPS, then click Re-check:",
            )}
          </p>
          <div className="flex items-center gap-2">
            <pre className="min-w-0 flex-1 overflow-x-auto rounded bg-background/80 p-2 text-xs">
              <code>{hostAgentConnectCommand}</code>
            </pre>
            <CopyButton text={hostAgentConnectCommand} label="command" />
          </div>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => void client.invalidateQueries({ queryKey: installationKey })}
          >
            {phrase("Re-check connection")}
          </Button>
        </div>
      )}

      {/* Live preflight results grid */}
      {preflightErr && (
        <p role="alert" className="mb-3 text-xs text-destructive">
          {preflightErr}
        </p>
      )}
      {preflightChecks && preflightChecks.length > 0 && (
        <div className="mb-5 space-y-2 rounded-xl border p-3.5">
          <div className="flex items-center justify-between">
            <p className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {phrase("Live server preflight checks")}
            </p>
            <span className="text-xs text-muted-foreground">
              {preflightChecks.filter((c) => c.status === "ready").length}/
              {preflightChecks.length} {phrase("passed")}
            </span>
          </div>
          <div className="grid gap-2 sm:grid-cols-2">
            {preflightChecks.map((c) => (
              <div
                key={c.key}
                className={
                  "flex items-start gap-2 rounded-lg border p-2.5 text-xs " +
                  (c.status === "ready"
                    ? "border-success/30 bg-success/5"
                    : c.status === "blocked_external_action"
                      ? "border-destructive/30 bg-destructive/5"
                      : "border-warning/30 bg-warning/5")
                }
              >
                {c.status === "ready" ? (
                  <CheckCircle2 size={15} className="mt-0.5 shrink-0 text-success" aria-hidden />
                ) : c.status === "blocked_external_action" ? (
                  <XCircle size={15} className="mt-0.5 shrink-0 text-destructive" aria-hidden />
                ) : (
                  <AlertTriangle size={15} className="mt-0.5 shrink-0 text-warning" aria-hidden />
                )}
                <div className="min-w-0 flex-1">
                  <p className="font-medium text-foreground">{phrase(c.title)}</p>
                  {c.detail && <p className="text-muted-foreground">{c.detail}</p>}
                  {c.status !== "ready" && c.fix && (
                    <p className="mt-1 font-medium text-foreground/90">{phrase(c.fix)}</p>
                  )}
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Stage 2: Configuration form + stack architecture preview */}
      <div className="rounded-xl border bg-card/50 p-4">
        <div className="mb-3 grid gap-2 sm:grid-cols-4">
          {[
            { icon: Mail, title: "Postfix MTA", desc: "Outbound SMTP & mTLS submission" },
            { icon: KeyRound, title: "OpenDKIM", desc: "2048-bit RSA signing per domain" },
            { icon: Lock, title: "Mutual TLS", desc: "Dedicated CA & client cert" },
            {
              icon: ShieldCheck,
              title: "Firewall & backup",
              desc: "nftables lock + 1-click rollback",
            },
          ].map(({ icon: Icon, title, desc }) => (
            <div key={title} className="rounded-lg border bg-background p-2.5">
              <div className="flex items-center gap-1.5 text-xs font-semibold">
                <Icon size={14} className="text-primary" aria-hidden />
                <span>{phrase(title)}</span>
              </div>
              <p className="mt-1 text-[11px] text-muted-foreground">{phrase(desc)}</p>
            </div>
          ))}
        </div>

        <form
          className="grid gap-3 sm:grid-cols-2"
          onSubmit={(e) => {
            e.preventDefault();
            void act(async () => {
              setApproved(false);
              setPlan(await admin.send<Plan>("/installation/host/plan", "POST", body()));
            });
          }}
        >
          <Field
            label={phrase("Public mail hostname")}
            hint={phrase(
              "FQDN with an A record and PTR pointing to this VPS (or leave empty for MAIL_HOSTNAME).",
            )}
          >
            <input
              className={inputClass}
              placeholder="mail.example.com"
              value={hostname}
              onChange={(e) => {
                setHostname(e.target.value);
                setPlan(null);
              }}
            />
          </Field>
          <Field
            label={phrase("Bounce domain")}
            hint={phrase("Return-Path domain for bounce processing (optional).")}
          >
            <input
              className={inputClass}
              placeholder={suggestedBounce || "bounce.example.com"}
              value={bounce}
              onChange={(e) => {
                setBounce(e.target.value);
                setPlan(null);
              }}
            />
            {suggestedBounce && bounce.trim() !== suggestedBounce && (
              <button
                type="button"
                className="mt-1 text-left text-xs font-medium text-primary hover:underline"
                onClick={() => {
                  setBounce(suggestedBounce);
                  setPlan(null);
                }}
              >
                {phrase("Use suggested:")} <code>{suggestedBounce}</code>
              </button>
            )}
          </Field>
          <div className="flex flex-wrap items-center gap-2 sm:col-span-2">
            <Button type="submit" disabled={busy || running}>
              {busy ? (
                <>
                  <Loader2 size={15} className="animate-spin" aria-hidden />
                  {phrase("Planning…")}
                </>
              ) : (
                phrase("Plan")
              )}
            </Button>
            {plan && !running && (
              <span className="text-xs text-muted-foreground">
                {phrase("Plan ready — review and approve below.")}
              </span>
            )}
          </div>
        </form>
      </div>

      {error && (
        <p
          role="alert"
          className="mt-3 rounded-lg border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive"
        >
          {error}
        </p>
      )}

      {/* Stage 3A: Structured Interactive Plan Review */}
      {plan && (
        <div className="mt-4 space-y-3 rounded-xl border bg-background p-4" data-testid="host-plan">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <HardDrive size={16} className="text-primary" aria-hidden />
              <h3 className="text-sm font-semibold">{phrase("Installation plan ready")}</h3>
            </div>
            <div className="flex items-center gap-1.5 text-xs">
              <span className="text-muted-foreground">{phrase("Digest")}:</span>
              <code className="rounded bg-muted px-2 py-0.5 font-mono">{plan.digest}</code>
              <CopyButton text={plan.digest} label="digest" />
            </div>
          </div>

          {(plan.packages?.length ?? 0) > 0 && (
            <div className="flex flex-wrap items-center gap-1.5 text-xs">
              <span className="inline-flex items-center gap-1 text-muted-foreground">
                <Package size={13} aria-hidden /> {phrase("Packages")}:
              </span>
              {plan.packages!.map((pkg) => (
                <span
                  key={pkg}
                  className="rounded-md border bg-muted/60 px-2 py-0.5 font-mono text-[11px]"
                >
                  {pkg}
                </span>
              ))}
            </div>
          )}

          {(plan.warnings ?? []).length > 0 && (
            <div className="space-y-1 rounded-lg border border-warning/40 bg-warning/10 p-3 text-xs">
              {(plan.warnings ?? []).map((w) => (
                <p key={w} className="flex items-start gap-2">
                  <AlertTriangle size={14} className="mt-0.5 shrink-0 text-warning" aria-hidden />
                  <span>{w}</span>
                </p>
              ))}
            </div>
          )}

          <pre className="max-h-72 overflow-auto whitespace-pre-wrap rounded-lg border bg-zinc-950 p-3 font-mono text-xs text-zinc-100">
            {plan.summary}
          </pre>

          {blocked ? (
            <div
              role="alert"
              className="rounded-lg border border-warning/40 bg-warning/10 p-3 text-sm"
            >
              {(plan.blockers ?? []).concat(plan.conflict ? [plan.conflict] : []).map((b) => (
                <p key={b}>{b}</p>
              ))}
              <p className="mt-2 font-medium">
                {phrase(
                  "Connect the mail server that is already here as an existing mail server. Njiwa-Mail never replaces it.",
                )}
              </p>
            </div>
          ) : (
            <div className="flex flex-col gap-3 rounded-xl border border-primary/30 bg-primary/5 p-3.5 sm:flex-row sm:items-center sm:justify-between">
              <label className="flex cursor-pointer items-start gap-2.5 text-sm">
                <input
                  type="checkbox"
                  className="mt-1 size-4"
                  checked={approved}
                  onChange={(e) => setApproved(e.target.checked)}
                />
                <span>
                  {phrase("I reviewed the plan with digest")} <code>{plan.digest}</code>
                </span>
              </label>
              <Button
                disabled={!approved || busy || running}
                onClick={() =>
                  act(async () => {
                    await admin.send("/installation/host/apply", "POST", {
                      ...body(),
                      digest: plan.digest,
                    });
                    setPlan(null);
                    await client.invalidateQueries({ queryKey: ["host-job"] });
                  })
                }
              >
                <Play size={14} aria-hidden />
                {phrase("Approve and install")}
              </Button>
            </div>
          )}
        </div>
      )}

      {/* Stage 3B & 4: Real-time Installation Console + Post-Install DNS & Activation */}
      {job.data?.state && job.data.state !== "idle" && (
        <div
          className="mt-4 space-y-4 rounded-xl border bg-background p-4"
          role="status"
          data-testid="host-job"
        >
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2 text-sm font-semibold">
              {running ? (
                <Loader2 size={16} className="animate-spin text-primary" aria-hidden />
              ) : job.data.state === "done" ? (
                <CheckCircle2 size={16} className="text-success" aria-hidden />
              ) : (
                <XCircle size={16} className="text-destructive" aria-hidden />
              )}
              <span>
                {phrase(job.data.kind === "rollback" ? "Roll back" : "Installation")}:{" "}
                {phrase(
                  { running: "Running", done: "Finished", failed: "Failed", idle: "" }[
                    job.data.state
                  ],
                )}
              </span>
            </div>
            <div className="flex items-center gap-2 text-xs text-muted-foreground">
              {running && <span className="font-mono">{formatElapsed(elapsed)}</span>}
              <span className="font-mono">{progressPct}%</span>
            </div>
          </div>

          {/* Progress bar */}
          <div className="h-2 overflow-hidden rounded-full bg-muted">
            <div
              className={
                "h-full transition-all duration-300 " +
                (job.data.state === "failed"
                  ? "bg-destructive"
                  : job.data.state === "done"
                    ? "bg-success"
                    : "bg-primary")
              }
              style={{ width: `${progressPct}%` }}
            />
          </div>

          {/* Live 5-phase checklist */}
          {phases.length > 0 && (
            <ol className="grid gap-1.5 sm:grid-cols-5">
              {phases.map((p) => (
                <li
                  key={p.id}
                  className={
                    "flex items-center gap-1.5 rounded-lg border px-2.5 py-2 text-xs " +
                    (p.state === "done"
                      ? "border-success/30 bg-success/5 text-foreground"
                      : p.state === "active"
                        ? "border-primary/50 bg-primary/10 font-medium text-foreground"
                        : p.state === "failed"
                          ? "border-destructive/40 bg-destructive/10 text-destructive"
                          : "border-border/60 text-muted-foreground")
                  }
                >
                  {p.state === "done" ? (
                    <CheckCircle2 size={14} className="shrink-0 text-success" aria-hidden />
                  ) : p.state === "active" ? (
                    <Loader2 size={14} className="shrink-0 animate-spin text-primary" aria-hidden />
                  ) : p.state === "failed" ? (
                    <XCircle size={14} className="shrink-0 text-destructive" aria-hidden />
                  ) : (
                    <Circle size={14} className="shrink-0 text-muted-foreground/60" aria-hidden />
                  )}
                  <span className="leading-tight">{phrase(p.label)}</span>
                </li>
              ))}
            </ol>
          )}

          {job.data.error && (
            <p className="rounded-lg border border-destructive/40 bg-destructive/10 p-2.5 text-sm text-destructive">
              {job.data.error}
            </p>
          )}

          {/* Dark live terminal console */}
          <div className="overflow-hidden rounded-xl border border-zinc-800 bg-zinc-950 text-zinc-100">
            <div className="flex items-center justify-between border-b border-zinc-800 px-3 py-1.5 text-[11px] text-zinc-400">
              <span className="inline-flex items-center gap-1.5 font-mono">
                <Terminal size={12} aria-hidden />
                {phrase("Live host output")}
              </span>
              {jobLogText && <CopyButton text={jobLogText} label="log" />}
            </div>
            <div
              ref={termRef}
              className="max-h-72 overflow-auto p-3 font-mono text-xs leading-relaxed"
            >
              {(job.data.lines ?? []).length === 0 ? (
                <p className="text-zinc-500">{phrase("Waiting for host output…")}</p>
              ) : (
                (job.data.lines ?? []).map((line, i) => (
                  <div
                    key={i}
                    className={
                      "whitespace-pre-wrap break-words " +
                      (line.startsWith("$ ")
                        ? "font-semibold text-sky-400"
                        : line.startsWith("ok ")
                          ? "text-emerald-400"
                          : line.startsWith("fail ") || line.startsWith("error")
                            ? "text-rose-400"
                            : "text-zinc-300")
                    }
                  >
                    {line}
                  </div>
                ))
              )}
            </div>
          </div>

          {/* Stage 4: Copy-ready DNS + 1-click Test & Activate */}
          {finishedApply && (
            <div className="space-y-3 rounded-xl border border-success/40 bg-success/5 p-4 text-sm">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="flex items-center gap-2 font-semibold text-foreground">
                  <Flame size={16} className="text-success" aria-hidden />
                  {phrase("Postfix & OpenDKIM installed on your VPS")}
                </p>
                {flow.data?.profile_id && (
                  <div className="flex flex-wrap gap-2">
                    <Button
                      size="sm"
                      variant="outline"
                      disabled={actionBusy !== null}
                      onClick={() => void runProfileAction("test")}
                    >
                      {actionBusy === "test" ? phrase("Testing…") : phrase("Run connection test")}
                    </Button>
                    <Button
                      size="sm"
                      disabled={actionBusy !== null}
                      onClick={() => void runProfileAction("activate")}
                    >
                      {actionBusy === "activate"
                        ? phrase("Activating…")
                        : phrase("Activate live delivery")}
                    </Button>
                  </div>
                )}
              </div>

              {actionNote && (
                <p
                  className={
                    "rounded-md border px-3 py-2 text-xs " +
                    (actionNote.ok
                      ? "border-success/40 bg-success/10 text-foreground"
                      : "border-destructive/40 bg-destructive/10 text-destructive")
                  }
                >
                  {actionNote.text}
                </p>
              )}

              {job.data.dkim_records && Object.keys(job.data.dkim_records).length > 0 && (
                <div className="space-y-2">
                  <p className="text-xs font-medium text-foreground">
                    {phrase("Publish these DKIM records, then check each domain on its page.")}
                  </p>
                  <ul className="space-y-2">
                    {Object.entries(job.data.dkim_records).map(([domain, txt]) => {
                      const host = `${job.data!.selector}._domainkey.${domain}`;
                      return (
                        <li
                          key={domain}
                          className="rounded-lg border bg-background p-2.5 text-xs"
                        >
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <code className="break-all font-semibold">
                              {host} TXT &quot;{txt}&quot;
                            </code>
                            <div className="flex gap-1">
                              <CopyButton text={host} label="host" />
                              <CopyButton text={txt} label="DKIM value" />
                            </div>
                          </div>
                        </li>
                      );
                    })}
                  </ul>
                  <p className="text-xs text-muted-foreground">
                    {phrase("Then run the connection test and activate.")}
                  </p>
                </div>
              )}

              {hostname.trim() && publicIP && (
                <div className="rounded-lg border bg-background p-2.5 text-xs">
                  <p className="mb-1.5 font-medium">
                    {phrase("Verify these DNS records for your mail host:")}
                  </p>
                  <div className="space-y-1 font-mono">
                    <div className="flex items-center justify-between gap-2">
                      <span>
                        A · {hostname.trim()} → {publicIP}
                      </span>
                      <CopyButton text={publicIP} label="IP" />
                    </div>
                    <div className="flex items-center justify-between gap-2">
                      <span>
                        PTR · {publicIP} → {hostname.trim()}
                      </span>
                      <CopyButton text={hostname.trim()} label="hostname" />
                    </div>
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      )}

      {/* Clean Rollback Accordion */}
      <details className="mt-4 rounded-xl border p-3 text-sm">
        <summary className="cursor-pointer font-medium">
          {phrase("Roll back the last installation")}
        </summary>
        <div className="mt-3 flex flex-wrap items-end gap-2">
          <Field label={phrase("Type ROLL BACK to confirm")}>
            <input
              className={inputClass}
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
            />
          </Field>
          <Button
            variant="destructive"
            disabled={confirm !== "ROLL BACK" || busy || running}
            onClick={() =>
              act(async () => {
                await admin.send("/installation/host/rollback", "POST", {
                  hostname: hostname.trim(),
                  confirm,
                });
                setConfirm("");
                await client.invalidateQueries({ queryKey: ["host-job"] });
              })
            }
          >
            {phrase("Roll back")}
          </Button>
        </div>
      </details>
    </Section>
  );
}
