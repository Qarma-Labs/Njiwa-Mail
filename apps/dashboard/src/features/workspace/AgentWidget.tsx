import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowRight, ArrowUp, Bot, Plus, Sparkles } from "lucide-react";
import { Link } from "react-router-dom";
import { BrandIcon } from "@/components/shared/BrandIcon";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { usePhrase } from "@/features/i18n/i18n";
import { cn } from "@/lib/utils";
import { useWorkspace, useWsKey } from "./context";
import { inputClass, run, selectClass, Time } from "./ui";
import { replyLead, type AgentDesk, type AgentTurn } from "./agent-types";

function CompactTurn({ turn }: { turn: AgentTurn }) {
  const phrase = usePhrase();
  const mine = turn.role === "member";
  const lead = turn.reply ? replyLead(turn.reply, phrase) : turn.body;
  return (
    <div className={cn("flex flex-col gap-1", mine ? "items-end" : "items-start")}>
      <div
        className={cn(
          "max-w-[88%] rounded-2xl px-3.5 py-2 text-sm leading-relaxed",
          mine
            ? "bg-secondary text-secondary-foreground"
            : "border border-[var(--od-border)] bg-background/70 text-foreground",
        )}
      >
        {lead && <p className="whitespace-pre-wrap">{lead}</p>}
        {turn.reply?.sent && turn.reply.sent.length > 0 && (
          <div className="mt-1.5 space-y-0.5 border-t border-border/60 pt-1.5 text-xs text-muted-foreground">
            {turn.reply.sent.map((sent) => (
              <p key={sent.message_id}>
                {phrase("Sent")} {sent.message_id}
              </p>
            ))}
          </div>
        )}
      </div>
      <span className="px-1 text-[11px] text-muted-foreground">
        <Time value={turn.created_at} />
      </span>
    </div>
  );
}

/** Floating header agent widget (⌘/Ctrl+J) inspired by Linear's quick agent popover. */
export function AgentWidget() {
  const phrase = usePhrase();
  const { api, info, to } = useWorkspace();
  const key = useWsKey();
  const client = useQueryClient();
  const [open, setOpen] = useState(false);
  const [attachOpen, setAttachOpen] = useState(false);
  const [text, setText] = useState("");
  const [busy, setBusy] = useState(false);
  const [kind, setKind] = useState("inbound");
  const [objectId, setObjectId] = useState("");
  const [title, setTitle] = useState("");
  const [allowSend, setAllowSend] = useState(false);
  const endRef = useRef<HTMLDivElement>(null);

  const canWrite = info?.role === "developer" || info?.role === "admin" || info?.role === "owner";

  useEffect(() => {
    const onKey = (e: globalThis.KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "j") {
        e.preventDefault();
        setOpen((v) => !v);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  const q = useQuery({
    queryKey: key("agent"),
    queryFn: () => api.get<AgentDesk>("/agent"),
    enabled: open,
  });
  const desk = q.data;
  const messages = desk?.messages ?? [];
  const capped = !!desk && desk.spend_cap_micros > 0 && desk.usage_micros >= desk.spend_cap_micros;
  const blocked = !!desk?.stopped || capped;

  useEffect(() => {
    if (open) {
      endRef.current?.scrollIntoView?.({ behavior: "smooth" });
    }
  }, [open, messages.length]);

  const save = (next: AgentDesk) => client.setQueryData(key("agent"), next);

  const sendText = async () => {
    const body = text.trim();
    if (!body || busy || blocked || !canWrite) return;
    setBusy(true);
    const next = await run(
      () => api.send<AgentDesk>("/agent/messages", "POST", { text: body }),
      "",
    );
    setBusy(false);
    if (next) {
      setText("");
      save(next);
    }
  };

  const clearChat = async () => {
    if (busy || !canWrite || messages.length === 0) return;
    setBusy(true);
    const next = await run(() => api.send<AgentDesk>("/agent/messages", "DELETE"), "");
    setBusy(false);
    if (next) save(next);
  };

  const attachWork = async (e: FormEvent) => {
    e.preventDefault();
    if (busy || !objectId.trim()) return;
    setBusy(true);
    const next = await run(
      () =>
        api.send<AgentDesk>("/agent/work", "POST", {
          kind,
          object_id: objectId.trim(),
          title: title.trim(),
          send: allowSend,
        }),
      phrase("Work attached."),
    );
    setBusy(false);
    if (next) {
      save(next);
      setObjectId("");
      setTitle("");
      setAllowSend(false);
      setAttachOpen(false);
    }
  };

  const onInputKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      void sendText();
    }
  };

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          variant="outline"
          size="sm"
          aria-label={phrase("Agent")}
          className="h-8 gap-1.5 rounded-full border-[var(--od-border)] bg-background/80 px-3 text-xs font-medium hover:bg-muted"
        >
          <Sparkles size={14} aria-hidden />
          <span className="hidden sm:inline">{phrase("Agent")}</span>
        </Button>
      </PopoverTrigger>
      <PopoverContent
        align="end"
        sideOffset={8}
        className="flex h-[520px] max-h-[calc(100vh-5rem)] w-[390px] max-w-[calc(100vw-1.5rem)] flex-col overflow-hidden rounded-2xl border border-[var(--od-border)] bg-card p-0 shadow-2xl"
      >
        {/* Top bar: New chat + Open in workbench */}
        <div className="flex items-center justify-between border-b border-[var(--od-border)] px-4 py-3">
          <button
            type="button"
            onClick={() => void clearChat()}
            disabled={busy || !canWrite || messages.length === 0}
            className="flex items-center gap-2 text-sm font-medium text-foreground transition hover:text-foreground/80 disabled:cursor-default disabled:opacity-100"
            title={messages.length > 0 ? phrase("Start a new chat") : undefined}
          >
            <BrandIcon size={18} />
            <span>{phrase("New chat")}</span>
          </button>
          <Link
            to={to("agent")}
            onClick={() => setOpen(false)}
            className="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground transition hover:text-foreground"
          >
            <span>{phrase("Open in workbench")}</span>
            <ArrowRight size={13} aria-hidden />
          </Link>
        </div>

        {/* Thread body */}
        <div className="flex-1 overflow-y-auto px-4 py-4">
          {q.isPending ? (
            <div className="flex h-full items-center justify-center text-xs text-muted-foreground">
              {phrase("Loading…")}
            </div>
          ) : messages.length === 0 ? (
            <div className="flex h-full flex-col items-center justify-center text-center">
              {desk && !desk.provider_configured && (
                <Link
                  to={to("settings#agent-provider")}
                  onClick={() => setOpen(false)}
                  className="inline-flex items-center gap-1.5 rounded-full border border-[var(--od-border)] bg-muted/40 px-3 py-1.5 text-xs text-muted-foreground transition hover:bg-muted hover:text-foreground"
                >
                  <Bot size={13} aria-hidden />
                  {phrase("Configure AI provider in Settings")}
                </Link>
              )}
              {desk && desk.open.length > 0 && (
                <p className="mt-2 text-xs text-muted-foreground">
                  {desk.open.length} {phrase("open work attached")}
                </p>
              )}
            </div>
          ) : (
            <div className="space-y-3" aria-live="polite">
              {messages.map((turn) => (
                <CompactTurn key={turn.id} turn={turn} />
              ))}
              <div ref={endRef} />
            </div>
          )}
        </div>

        {/* Status notice if stopped/capped */}
        {desk && (desk.stopped || capped) && (
          <div className="border-t border-[var(--od-border)] bg-muted/30 px-4 py-1.5 text-xs text-muted-foreground">
            {desk.stopped ? phrase("The agent is stopped.") : phrase("The spend cap is reached.")}{" "}
            <Link
              to={to("settings#agent-settings")}
              onClick={() => setOpen(false)}
              className="underline hover:text-foreground"
            >
              {phrase("Settings")}
            </Link>
          </div>
        )}

        {/* Bottom pill composer */}
        <div className="p-3">
          <div className="flex items-center gap-1.5 rounded-full border border-[var(--od-border)] bg-background/90 py-1.5 pl-4 pr-1.5 focus-within:border-foreground/30">
            <input
              type="text"
              className="min-w-0 flex-1 bg-transparent text-sm text-foreground outline-none placeholder:text-muted-foreground disabled:opacity-50"
              placeholder={
                canWrite ? phrase("Ask Njiwa") : phrase("Read-only access to this agent")
              }
              aria-label={phrase("Ask Njiwa")}
              value={text}
              disabled={!canWrite || blocked || busy}
              onChange={(e) => setText(e.target.value)}
              onKeyDown={onInputKeyDown}
            />
            {canWrite && (
              <Popover open={attachOpen} onOpenChange={setAttachOpen}>
                <PopoverTrigger asChild>
                  <button
                    type="button"
                    aria-label={phrase("Attach message work")}
                    className="flex size-7 items-center justify-center rounded-full text-muted-foreground transition hover:bg-muted hover:text-foreground"
                  >
                    <Plus size={16} />
                  </button>
                </PopoverTrigger>
                <PopoverContent align="end" side="top" className="w-72 space-y-3 p-3">
                  <p className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                    {phrase("Attach live message")}
                  </p>
                  <form className="space-y-2.5" onSubmit={attachWork}>
                    <select
                      className={selectClass}
                      value={kind}
                      onChange={(e) => setKind(e.target.value)}
                    >
                      <option value="inbound">{phrase("Inbound")}</option>
                      <option value="message">{phrase("Sent message")}</option>
                    </select>
                    <input
                      className={inputClass}
                      placeholder={phrase("Message UUID")}
                      value={objectId}
                      onChange={(e) => setObjectId(e.target.value)}
                    />
                    <input
                      className={inputClass}
                      placeholder={phrase("Short title (optional)")}
                      value={title}
                      onChange={(e) => setTitle(e.target.value)}
                    />
                    <label className="flex items-start gap-2 text-xs text-muted-foreground">
                      <input
                        type="checkbox"
                        className="mt-0.5"
                        checked={allowSend}
                        onChange={(e) => setAllowSend(e.target.checked)}
                      />
                      <span>{phrase("Allow sending a reply to the person on this message")}</span>
                    </label>
                    <Button
                      type="submit"
                      size="sm"
                      className="w-full"
                      disabled={busy || objectId.trim() === ""}
                    >
                      {phrase("Attach work")}
                    </Button>
                  </form>
                </PopoverContent>
              </Popover>
            )}
            <button
              type="button"
              aria-label={phrase("Send")}
              disabled={!canWrite || blocked || busy || text.trim() === ""}
              onClick={() => void sendText()}
              className="flex size-8 shrink-0 items-center justify-center rounded-full bg-secondary text-secondary-foreground transition hover:bg-primary hover:text-primary-foreground disabled:opacity-40"
            >
              <ArrowUp size={15} />
            </button>
          </div>
        </div>
      </PopoverContent>
    </Popover>
  );
}
