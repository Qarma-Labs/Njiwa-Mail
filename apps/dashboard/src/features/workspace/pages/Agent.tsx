import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowUp,
  Briefcase,
  Check,
  MessageSquare,
  MoreHorizontal,
  Plus,
  RotateCcw,
  Settings,
  SlidersHorizontal,
  X,
} from "lucide-react";
import { Link } from "react-router-dom";
import { BrandIcon } from "@/components/shared/BrandIcon";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { usePhrase } from "@/features/i18n/i18n";
import { cn } from "@/lib/utils";
import { useWorkspace, useWsKey } from "../context";
import { DataState, Field, inputClass, run, Section, selectClass, Time } from "../ui";
import {
  AGENT_SCOPE_OPTIONS,
  kindLabel,
  replyLead,
  type AgentDesk,
  type AgentTurn,
  type AgentWork,
} from "../agent-types";

function WorkCard({
  work,
  canWrite,
  onDone,
}: {
  work: AgentWork;
  canWrite: boolean;
  onDone?: (id: string) => void;
}) {
  const phrase = usePhrase();
  return (
    <article className="rounded-xl border border-[var(--od-border)] bg-card p-4 text-sm">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div>
          <p className="font-medium">{work.title || phrase("Sent message")}</p>
          <p className="text-xs text-muted-foreground">
            {kindLabel(work.kind, phrase)} ·{" "}
            {work.actions === "read,send" ? phrase("Read and send") : phrase("Read only")}
          </p>
        </div>
        {onDone && canWrite && (
          <Button type="button" variant="outline" size="sm" onClick={() => onDone(work.id)}>
            {phrase("Mark done")}
          </Button>
        )}
      </div>
      {work.missing ? (
        <p className="mt-2 text-muted-foreground">
          {phrase("This message is no longer available.")}
        </p>
      ) : (
        work.counterparty && (
          <p className="mt-2 text-xs">
            <span className="text-muted-foreground">{phrase("Person on this message")}</span>{" "}
            {work.counterparty}
          </p>
        )
      )}
      <p className="mt-1 break-all text-xs text-muted-foreground">
        {phrase("Work id")} {work.id}
      </p>
      {work.detail && (
        <pre className="mt-2 max-h-40 overflow-auto whitespace-pre-wrap rounded-lg bg-muted/40 p-2.5 text-xs text-muted-foreground">
          {work.detail}
        </pre>
      )}
    </article>
  );
}

function TurnRow({ turn }: { turn: AgentTurn }) {
  const phrase = usePhrase();
  const mine = turn.role === "member";
  const lead = turn.reply ? replyLead(turn.reply, phrase) : turn.body;
  return (
    <div className={cn("flex flex-col gap-1", mine ? "items-end" : "items-start")}>
      <div
        className={cn(
          "max-w-[85%] rounded-2xl px-4 py-2.5 text-sm leading-relaxed",
          mine
            ? "bg-secondary text-secondary-foreground"
            : "border border-[var(--od-border)] bg-card text-foreground",
        )}
      >
        {lead && <p className="whitespace-pre-wrap">{lead}</p>}
        {turn.reply?.closed && turn.reply.closed.length > 0 && (
          <ul className="mt-2 break-all text-xs text-muted-foreground">
            {turn.reply.closed.map((id) => (
              <li key={id}>{id}</li>
            ))}
          </ul>
        )}
        {turn.reply?.sent && turn.reply.sent.length > 0 && (
          <div className="mt-2 space-y-1 border-t border-border/60 pt-2 text-xs text-muted-foreground">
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

export function Agent() {
  const phrase = usePhrase();
  const { api, info } = useWorkspace();
  const key = useWsKey();
  const client = useQueryClient();
  const canWrite = info?.role === "developer" || info?.role === "admin" || info?.role === "owner";
  const q = useQuery({
    queryKey: key("agent"),
    queryFn: () => api.get<AgentDesk>("/agent"),
  });
  const save = (desk: AgentDesk) => client.setQueryData(key("agent"), desk);
  return (
    <DataState q={q}>
      {(desk) => <AgentCanvas desk={desk} canWrite={canWrite} onDesk={save} />}
    </DataState>
  );
}

function AgentCanvas({
  desk,
  canWrite,
  onDesk,
}: {
  desk: AgentDesk;
  canWrite: boolean;
  onDesk: (desk: AgentDesk) => void;
}) {
  const phrase = usePhrase();
  const { api, project, to } = useWorkspace();
  const [tab, setTab] = useState<"chat" | "work">("chat");
  const [text, setText] = useState("");
  const [busy, setBusy] = useState(false);
  const [attachOpen, setAttachOpen] = useState(false);
  const [scopeOpen, setScopeOpen] = useState(false);
  const [kind, setKind] = useState("inbound");
  const [objectId, setObjectId] = useState("");
  const [title, setTitle] = useState("");
  const [allowSend, setAllowSend] = useState(false);
  const endRef = useRef<HTMLDivElement>(null);

  const scopes = desk.scopes ?? [];
  const capped = desk.spend_cap_micros > 0 && desk.usage_micros >= desk.spend_cap_micros;
  const blocked = desk.stopped || capped;
  const empty = desk.messages.length === 0;

  useEffect(() => {
    if (tab === "chat" && desk.messages.length > 0) {
      endRef.current?.scrollIntoView?.({ behavior: "smooth" });
    }
  }, [tab, desk.messages.length]);

  const act = async (fn: () => Promise<AgentDesk | undefined>) => {
    if (busy) return;
    setBusy(true);
    const next = await fn();
    setBusy(false);
    if (next) onDesk(next);
  };

  const sendMessage = () => {
    const body = text.trim();
    if (!body || blocked || !canWrite) return;
    void act(async () => {
      const next = await run(
        () => api.send<AgentDesk>("/agent/messages", "POST", { text: body }),
        "",
      );
      if (next) setText("");
      return next;
    });
  };

  const onComposerKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      sendMessage();
    }
  };

  const submitWork = (e: FormEvent) => {
    e.preventDefault();
    if (!objectId.trim()) return;
    void act(async () => {
      const next = await run(
        () =>
          api.send<AgentDesk>("/agent/work", "POST", {
            kind,
            object_id: objectId.trim(),
            title: title.trim(),
            send: allowSend,
          }),
        phrase("Work given."),
      );
      if (next) {
        setObjectId("");
        setTitle("");
        setAllowSend(false);
        setAttachOpen(false);
      }
      return next;
    });
  };

  const modePills = (
    <div className="flex items-center gap-1.5">
      <button
        type="button"
        onClick={() => setTab("chat")}
        className={cn(
          "inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-medium transition",
          tab === "chat"
            ? "bg-secondary text-secondary-foreground"
            : "text-muted-foreground hover:bg-muted hover:text-foreground",
        )}
      >
        <MessageSquare size={13} aria-hidden />
        <span>{phrase("Chat")}</span>
      </button>
      <button
        type="button"
        onClick={() => setTab("work")}
        className={cn(
          "inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-medium transition",
          tab === "work"
            ? "bg-secondary text-secondary-foreground"
            : "text-muted-foreground hover:bg-muted hover:text-foreground",
        )}
      >
        <Briefcase size={13} aria-hidden />
        <span>{phrase("Work")}</span>
        {desk.open.length > 0 && (
          <span className="rounded-full bg-primary/15 px-1.5 text-[10px] font-semibold text-primary">
            {desk.open.length}
          </span>
        )}
      </button>
      <Link
        to={to("settings#agent-settings")}
        title={phrase("Agent settings")}
        aria-label={phrase("Agent settings")}
        className="inline-flex size-7 items-center justify-center rounded-full text-muted-foreground transition hover:bg-muted hover:text-foreground"
      >
        <MoreHorizontal size={15} aria-hidden />
      </Link>
    </div>
  );

  const composer = (
    <div className="w-full max-w-2xl rounded-2xl border border-[var(--od-border)] bg-card/90 shadow-sm transition focus-within:border-foreground/25">
      <textarea
        rows={empty ? 2 : 2}
        className="w-full resize-none bg-transparent px-4 pt-3.5 text-sm text-foreground outline-none placeholder:text-muted-foreground disabled:opacity-50"
        placeholder={
          canWrite
            ? phrase("Ask Njiwa…")
            : phrase("You can read this thread. A developer can talk to the agent.")
        }
        aria-label={phrase("Ask Njiwa")}
        value={text}
        disabled={!canWrite || blocked || busy}
        onChange={(e) => setText(e.target.value)}
        onKeyDown={onComposerKeyDown}
      />
      <div className="flex items-center justify-between gap-2 px-3 pb-2.5 pt-1">
        <div className="flex flex-wrap items-center gap-1.5">
          <Popover open={scopeOpen} onOpenChange={setScopeOpen}>
            <PopoverTrigger asChild>
              <button
                type="button"
                className="inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-xs text-muted-foreground transition hover:bg-muted hover:text-foreground"
              >
                <SlidersHorizontal size={13} aria-hidden />
                <span>{project}</span>
                {scopes.length > 0 && (
                  <span className="rounded bg-muted px-1.5 py-0.5 text-[10px] text-foreground">
                    {scopes.length} {scopes.length === 1 ? phrase("scope") : phrase("scopes")}
                  </span>
                )}
              </button>
            </PopoverTrigger>
            <PopoverContent align="start" className="w-72 space-y-3 p-3 text-xs">
              <div className="flex items-center justify-between">
                <p className="font-semibold text-foreground">{phrase("Active agent scopes")}</p>
                <Link
                  to={to("settings#agent-settings")}
                  onClick={() => setScopeOpen(false)}
                  className="text-primary hover:underline"
                >
                  {phrase("Edit in Settings")}
                </Link>
              </div>
              {scopes.length === 0 ? (
                <p className="text-muted-foreground">
                  {phrase(
                    "Only explicitly attached work items are visible. Enable broader scopes in Settings.",
                  )}
                </p>
              ) : (
                <ul className="space-y-1.5">
                  {AGENT_SCOPE_OPTIONS.filter((o) => scopes.includes(o.key)).map((o) => (
                    <li key={o.key} className="flex items-center gap-2 text-foreground">
                      <Check size={13} className="text-primary" aria-hidden />
                      <span>{phrase(o.label)}</span>
                    </li>
                  ))}
                </ul>
              )}
            </PopoverContent>
          </Popover>
          {desk.open.map((w) => (
            <span
              key={w.id}
              className="inline-flex items-center gap-1 rounded-full border border-[var(--od-border)] bg-muted/50 px-2.5 py-0.5 text-xs text-foreground"
            >
              <span className="max-w-36 truncate">{w.title || phrase("Sent message")}</span>
              {canWrite && (
                <button
                  type="button"
                  aria-label={phrase("Mark done")}
                  onClick={() =>
                    void act(() =>
                      run(
                        () => api.send<AgentDesk>(`/agent/work/${w.id}/done`, "POST"),
                        phrase("Work finished."),
                      ),
                    )
                  }
                  className="text-muted-foreground hover:text-foreground"
                >
                  <X size={12} />
                </button>
              )}
            </span>
          ))}
        </div>

        <div className="flex items-center gap-1.5">
          {canWrite && (
            <Popover open={attachOpen} onOpenChange={setAttachOpen}>
              <PopoverTrigger asChild>
                <button
                  type="button"
                  aria-label={phrase("Give work")}
                  title={phrase("Attach a live message")}
                  className="flex size-8 items-center justify-center rounded-full text-muted-foreground transition hover:bg-muted hover:text-foreground"
                >
                  <Plus size={16} />
                </button>
              </PopoverTrigger>
              <PopoverContent align="end" className="w-80 space-y-3 p-4">
                <div>
                  <p className="text-sm font-semibold">{phrase("Give work")}</p>
                  <p className="mt-0.5 text-xs text-muted-foreground">
                    {phrase(
                      "Attach a live message from Inbox or Sent. Replies go only to the person on that message.",
                    )}
                  </p>
                </div>
                <form className="space-y-3" onSubmit={submitWork}>
                  <Field label={phrase("Kind")}>
                    <select
                      className={selectClass}
                      value={kind}
                      onChange={(e) => setKind(e.target.value)}
                    >
                      <option value="inbound">{phrase("Inbound")}</option>
                      <option value="message">{phrase("Sent message")}</option>
                    </select>
                  </Field>
                  <Field
                    label={phrase("Message id")}
                    hint={phrase("Paste the id from Inbox or Sent.")}
                  >
                    <input
                      className={inputClass}
                      value={objectId}
                      onChange={(e) => setObjectId(e.target.value)}
                    />
                  </Field>
                  <Field label={phrase("Title")}>
                    <input
                      className={inputClass}
                      value={title}
                      onChange={(e) => setTitle(e.target.value)}
                    />
                  </Field>
                  <label className="flex items-start gap-2 text-xs text-muted-foreground">
                    <input
                      type="checkbox"
                      className="mt-0.5"
                      checked={allowSend}
                      onChange={(e) => setAllowSend(e.target.checked)}
                    />
                    <span>
                      {phrase("This work may send a reply to the person on that message.")}
                    </span>
                  </label>
                  <Button
                    type="submit"
                    size="sm"
                    className="w-full"
                    disabled={busy || objectId.trim() === ""}
                  >
                    {phrase("Give this work")}
                  </Button>
                </form>
              </PopoverContent>
            </Popover>
          )}
          <button
            type="button"
            aria-label={phrase("Send")}
            disabled={!canWrite || blocked || busy || text.trim() === ""}
            onClick={sendMessage}
            className="flex size-8 items-center justify-center rounded-full bg-secondary text-secondary-foreground transition hover:bg-primary hover:text-primary-foreground disabled:opacity-40"
          >
            <ArrowUp size={15} />
          </button>
        </div>
      </div>
    </div>
  );

  if (tab === "work") {
    return (
      <div className="mx-auto max-w-3xl space-y-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h1 className="sr-only">{phrase("Agent")}</h1>
            {modePills}
          </div>
          <Link
            to={to("settings#agent-settings")}
            className="inline-flex items-center gap-1.5 rounded-full border border-[var(--od-border)] px-3 py-1 text-xs font-medium text-muted-foreground transition hover:bg-muted hover:text-foreground"
          >
            <Settings size={13} aria-hidden />
            {phrase("Agent settings")}
          </Link>
        </div>
        <Section title={phrase("Work it has been given")}>
          {desk.open.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              {phrase(
                "No work is attached yet. Use + in Chat or the form below to grant a message.",
              )}
            </p>
          ) : (
            <div className="space-y-3">
              {desk.open.map((work) => (
                <WorkCard
                  key={work.id}
                  work={work}
                  canWrite={canWrite}
                  onDone={(id) =>
                    void act(() =>
                      run(
                        () => api.send<AgentDesk>(`/agent/work/${id}/done`, "POST"),
                        phrase("Work finished."),
                      ),
                    )
                  }
                />
              ))}
            </div>
          )}
          {canWrite && (
            <form
              className="mt-5 space-y-3 border-t border-[var(--od-border)] pt-4"
              onSubmit={submitWork}
            >
              <p className="text-sm font-medium">{phrase("Give work")}</p>
              <div className="grid gap-3 sm:grid-cols-2">
                <Field label={phrase("Kind")}>
                  <select
                    className={selectClass}
                    value={kind}
                    onChange={(e) => setKind(e.target.value)}
                  >
                    <option value="inbound">{phrase("Inbound")}</option>
                    <option value="message">{phrase("Sent message")}</option>
                  </select>
                </Field>
                <Field label={phrase("Title")}>
                  <input
                    className={inputClass}
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                  />
                </Field>
              </div>
              <Field label={phrase("Message id")} hint={phrase("Paste the id from Inbox or Sent.")}>
                <input
                  className={inputClass}
                  value={objectId}
                  onChange={(e) => setObjectId(e.target.value)}
                />
              </Field>
              <label className="flex items-start gap-2 text-sm">
                <input
                  type="checkbox"
                  className="mt-1"
                  checked={allowSend}
                  onChange={(e) => setAllowSend(e.target.checked)}
                />
                <span>{phrase("This work may send a reply to the person on that message.")}</span>
              </label>
              <Button type="submit" disabled={busy || objectId.trim() === ""}>
                {phrase("Give this work")}
              </Button>
            </form>
          )}
        </Section>
        <Section title={phrase("Finished work")}>
          {desk.done.length === 0 ? (
            <p className="text-sm text-muted-foreground">{phrase("Nothing is finished yet.")}</p>
          ) : (
            <div className="space-y-3">
              {desk.done.map((work) => (
                <WorkCard key={work.id} work={work} canWrite={false} />
              ))}
            </div>
          )}
        </Section>
      </div>
    );
  }

  // Empty state: Linear-style centered hero composer with subtle brand watermark
  if (empty) {
    return (
      <div className="relative flex min-h-[calc(100vh-11rem)] flex-col items-center justify-center px-2">
        <h1 className="sr-only">{phrase("Agent")}</h1>
        <div
          aria-hidden
          className="pointer-events-none select-none opacity-[0.045] dark:opacity-[0.06]"
          style={{ position: "absolute", top: "14%" }}
        >
          <BrandIcon size={220} />
        </div>
        <div className="relative z-10 flex w-full max-w-2xl flex-col items-start gap-3">
          {modePills}
          {composer}
          <div className="mt-2 flex w-full flex-wrap items-center justify-center gap-2">
            {!desk.provider_configured && (
              <Link
                to={to("settings#agent-provider")}
                className="inline-flex items-center gap-2 rounded-full border border-[var(--od-border)] bg-card/80 px-4 py-1.5 text-xs font-medium text-foreground transition hover:bg-muted"
              >
                <Settings size={13} aria-hidden />
                {phrase("Set up AI provider in Settings")}
              </Link>
            )}
            {(desk.stopped || capped) && (
              <Link
                to={to("settings#agent-settings")}
                className="inline-flex items-center gap-2 rounded-full border border-[var(--od-border)] bg-card/80 px-4 py-1.5 text-xs font-medium text-muted-foreground transition hover:bg-muted hover:text-foreground"
              >
                {desk.stopped
                  ? phrase("The agent is stopped.")
                  : phrase("The spend cap is reached.")}{" "}
                · {phrase("Manage in Settings")}
              </Link>
            )}
          </div>
        </div>
      </div>
    );
  }

  // Active thread view: clean centered messages + sticky bottom composer
  return (
    <div className="mx-auto flex min-h-[calc(100vh-10rem)] max-w-2xl flex-col">
      <h1 className="sr-only">{phrase("Agent")}</h1>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
        {modePills}
        <div className="flex items-center gap-2">
          {canWrite && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              disabled={busy}
              onClick={() =>
                void act(() =>
                  run(
                    () => api.send<AgentDesk>("/agent/messages", "DELETE"),
                    phrase("New chat started."),
                  ),
                )
              }
              className="h-7 gap-1.5 text-xs text-muted-foreground hover:text-foreground"
            >
              <RotateCcw size={13} aria-hidden />
              {phrase("New chat")}
            </Button>
          )}
          <Link
            to={to("settings#agent-settings")}
            className="inline-flex h-7 items-center gap-1.5 rounded-full border border-[var(--od-border)] px-2.5 text-xs text-muted-foreground transition hover:bg-muted hover:text-foreground"
          >
            <Settings size={13} aria-hidden />
            {phrase("Settings")}
          </Link>
        </div>
      </div>

      <div className="flex-1 space-y-4 pb-6" aria-live="polite">
        {desk.messages.map((turn) => (
          <TurnRow key={turn.id} turn={turn} />
        ))}
        <div ref={endRef} />
      </div>

      {(desk.stopped || capped || !desk.provider_configured) && (
        <div className="mb-3 flex items-center justify-between rounded-xl border border-[var(--od-border)] bg-muted/40 px-3.5 py-2 text-xs text-muted-foreground">
          <span>
            {desk.stopped
              ? phrase("The agent is stopped.")
              : capped
                ? phrase("The spend cap is reached.")
                : phrase("No AI provider configured yet.")}
          </span>
          <Link
            to={to("settings#agent-settings")}
            className="font-medium text-primary hover:underline"
          >
            {phrase("Open Settings")}
          </Link>
        </div>
      )}

      <div className="sticky bottom-4 pt-2">{composer}</div>
    </div>
  );
}
