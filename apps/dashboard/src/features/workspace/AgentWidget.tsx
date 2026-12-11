import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import { AlertCircle, ArrowRight, ArrowUp, CheckCircle2, Sparkles, X } from "lucide-react";
import { Link } from "react-router-dom";
import { BrandIcon } from "@/components/shared/BrandIcon";
import { usePhrase } from "@/features/i18n/i18n";
import { cn } from "@/lib/utils";
import { useWorkspace } from "./context";
import { run } from "./ui";
import { replyLead, toolLabel, type AgentReply, type AgentStepTrace } from "./agent-types";

type QuickTurn = {
  id: string;
  role: "user" | "assistant";
  text: string;
  steps?: AgentStepTrace[];
};

/**
 * Floating bottom-right quick-chat widget (Ctrl/Cmd+J).
 * Its conversation is completely independent of the main Agent workbench thread
 * and runs read-only scoped tools only.
 */
export function AgentWidget() {
  const phrase = usePhrase();
  const { api, info, to } = useWorkspace();
  const [open, setOpen] = useState(false);
  const [turns, setTurns] = useState<QuickTurn[]>([]);
  const [text, setText] = useState("");
  const [busy, setBusy] = useState(false);
  const endRef = useRef<HTMLDivElement>(null);

  const canWrite = info?.role === "developer" || info?.role === "admin" || info?.role === "owner";

  useEffect(() => {
    const onKey = (e: globalThis.KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "j") {
        e.preventDefault();
        setOpen((v) => !v);
      }
      if (e.key === "Escape" && open) {
        setOpen(false);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open]);

  useEffect(() => {
    if (open) {
      endRef.current?.scrollIntoView?.({ behavior: "smooth" });
    }
  }, [open, turns.length]);

  const sendQuick = async () => {
    const body = text.trim();
    if (!body || busy || !canWrite) return;
    const userTurn: QuickTurn = { id: `u-${Date.now()}`, role: "user", text: body };
    const nextHistory = [...turns, userTurn];
    setTurns(nextHistory);
    setText("");
    setBusy(true);
    const res = await run(
      () =>
        api.send<{ reply: AgentReply }>("/agent/quick", "POST", {
          messages: nextHistory.map((t) => ({ role: t.role, text: t.text })),
        }),
      "",
    );
    setBusy(false);
    if (res?.reply) {
      const answer = replyLead(res.reply, phrase);
      setTurns((cur) => [
        ...cur,
        {
          id: `a-${Date.now()}`,
          role: "assistant",
          text: answer || phrase("The agent had nothing to add."),
          steps: res.reply.steps,
        },
      ]);
    }
  };

  const onInputKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      void sendQuick();
    }
  };

  return (
    <div className="fixed bottom-5 right-5 z-40 flex flex-col items-end">
      {open && (
        <section
          aria-label={phrase("Agent")}
          className="mb-3 flex h-[500px] max-h-[calc(100vh-6rem)] w-[390px] max-w-[calc(100vw-2rem)] flex-col overflow-hidden rounded-2xl border border-[var(--od-border)] bg-card shadow-2xl"
        >
          {/* Header: New chat + Open in workbench */}
          <div className="flex items-center justify-between border-b border-[var(--od-border)] px-4 py-3">
            <button
              type="button"
              onClick={() => setTurns([])}
              disabled={busy || turns.length === 0}
              className="flex items-center gap-2 text-sm font-medium text-foreground transition hover:text-foreground/80 disabled:cursor-default disabled:opacity-100"
              title={turns.length > 0 ? phrase("Start a new chat") : undefined}
            >
              <BrandIcon size={18} />
              <span>{phrase("New chat")}</span>
            </button>
            <div className="flex items-center gap-2">
              <Link
                to={to("agent")}
                onClick={() => setOpen(false)}
                className="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground transition hover:text-foreground"
              >
                <span>{phrase("Open in workbench")}</span>
                <ArrowRight size={13} aria-hidden />
              </Link>
              <button
                type="button"
                aria-label={phrase("Close")}
                onClick={() => setOpen(false)}
                className="flex size-6 items-center justify-center rounded-full text-muted-foreground transition hover:bg-muted hover:text-foreground"
              >
                <X size={14} />
              </button>
            </div>
          </div>

          {/* Independent quick-chat body */}
          <div className="flex-1 overflow-y-auto px-4 py-4">
            {turns.length === 0 ? (
              <div className="h-full" />
            ) : (
              <div className="space-y-3" aria-live="polite">
                {turns.map((turn) => (
                  <div
                    key={turn.id}
                    className={cn(
                      "flex flex-col",
                      turn.role === "user" ? "items-end" : "items-start",
                    )}
                  >
                    <div
                      className={cn(
                        "max-w-[88%] rounded-2xl px-3.5 py-2 text-sm leading-relaxed",
                        turn.role === "user"
                          ? "bg-secondary text-secondary-foreground"
                          : "border border-[var(--od-border)] bg-background/70 text-foreground",
                      )}
                    >
                      {turn.role === "assistant" && turn.steps && turn.steps.length > 0 && (
                        <div className="mb-1.5 flex flex-wrap gap-1">
                          {turn.steps.map((step, idx) => (
                            <span
                              key={`${step.tool}-${idx}`}
                              className={cn(
                                "inline-flex items-center gap-1 rounded-full border px-1.5 py-0.5 text-[10px]",
                                step.ok
                                  ? "border-[var(--od-border)] bg-muted/50 text-muted-foreground"
                                  : "border-destructive/30 bg-destructive/5 text-destructive",
                              )}
                            >
                              {step.ok ? (
                                <CheckCircle2
                                  size={10}
                                  className="shrink-0 text-primary"
                                  aria-hidden
                                />
                              ) : (
                                <AlertCircle size={10} className="shrink-0" aria-hidden />
                              )}
                              <span className="font-medium text-foreground">
                                {toolLabel(step.tool, phrase)}
                              </span>
                            </span>
                          ))}
                        </div>
                      )}
                      <p className="whitespace-pre-wrap">{turn.text}</p>
                    </div>
                  </div>
                ))}
                {busy && (
                  <div className="flex items-start">
                    <div className="rounded-2xl border border-[var(--od-border)] bg-background/70 px-3.5 py-2 text-xs text-muted-foreground">
                      {phrase("Loading…")}
                    </div>
                  </div>
                )}
                <div ref={endRef} />
              </div>
            )}
          </div>

          {/* Bottom pill composer */}
          <div className="p-3">
            <div className="flex items-center gap-1.5 rounded-full border border-[var(--od-border)] bg-background/90 py-1.5 pl-4 pr-1.5 focus-within:border-foreground/30">
              <input
                type="text"
                autoFocus
                className="min-w-0 flex-1 bg-transparent text-sm text-foreground outline-none placeholder:text-muted-foreground disabled:opacity-50"
                placeholder={
                  canWrite ? phrase("Ask Njiwa") : phrase("Read-only access to this agent")
                }
                aria-label={phrase("Ask Njiwa")}
                value={text}
                disabled={!canWrite || busy}
                onChange={(e) => setText(e.target.value)}
                onKeyDown={onInputKeyDown}
              />
              <button
                type="button"
                aria-label={phrase("Send")}
                disabled={!canWrite || busy || text.trim() === ""}
                onClick={() => void sendQuick()}
                className="flex size-8 shrink-0 items-center justify-center rounded-full bg-secondary text-secondary-foreground transition hover:bg-primary hover:text-primary-foreground disabled:opacity-40"
              >
                <ArrowUp size={15} />
              </button>
            </div>
          </div>
        </section>
      )}

      {/* Floating bottom-right launcher button */}
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        aria-label={phrase("Agent")}
        aria-expanded={open}
        className="inline-flex h-10 items-center gap-2 rounded-full border border-[var(--od-border)] bg-card px-4 text-sm font-medium text-foreground shadow-lg transition hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      >
        <Sparkles size={15} aria-hidden />
        <span>{phrase("Agent")}</span>
      </button>
    </div>
  );
}
