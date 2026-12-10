import { useState, type FormEvent } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { usePhrase } from "@/features/i18n/i18n";
import { admin } from "@/lib/admin-api";
import { useWorkspace, useWsKey } from "../context";
import {
  DataState,
  Field,
  inputClass,
  PageHeader,
  run,
  Section,
  selectClass,
  textareaClass,
  Time,
} from "../ui";

type Work = {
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

type Reply = {
  type: string;
  text?: string;
  closed?: string[];
  sent?: { work_id: string; message_id: string }[];
};

type Turn = {
  id: string;
  role: string;
  body?: string;
  reply?: Reply | null;
  created_at: string;
};

type Desk = {
  open: Work[];
  done: Work[];
  messages: Turn[];
  usage_micros: number;
  spend_cap_micros: number;
  stopped: boolean;
  provider_configured: boolean;
  provider?: string;
  model?: string;
  key_hint?: string;
  input_micros_per_million: number;
  output_micros_per_million: number;
  operator: boolean;
};

function money(micros: number) {
  return (micros / 1_000_000).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

function kindLabel(kind: string, phrase: (text: string) => string) {
  return kind === "inbound" ? phrase("Inbound") : phrase("Sent message");
}

function replyLead(reply: Reply, phrase: (text: string) => string) {
  switch (reply.type) {
    case "idle":
      return phrase(
        "Nothing is open. Give the agent one live message, and it will stay inside that.",
      );
    case "closed":
      return phrase("That was not opened.");
    case "stopped":
      return phrase("The agent is stopped.");
    case "capped":
      return phrase("The spend cap is reached.");
    case "status":
      return phrase("Here is the live work this agent can see.");
    case "error":
      return phrase("The provider did not answer.");
    default:
      if (reply.text) return reply.text;
      if (reply.sent && reply.sent.length > 0) return "";
      return phrase("The agent had nothing to add.");
  }
}

function ClosedList() {
  const phrase = usePhrase();
  return (
    <Section title={phrase("Closed to this agent")}>
      <p className="text-sm text-muted-foreground">
        {phrase("The agent cannot open these, even if a message names them.")}
      </p>
      <ul className="mt-3 list-disc space-y-1 pl-5 text-sm">
        <li>{phrase("other messages")}</li>
        <li>{phrase("other inbound mail")}</li>
        <li>{phrase("contacts")}</li>
        <li>{phrase("campaigns")}</li>
        <li>{phrase("domains")}</li>
        <li>{phrase("settings")}</li>
        <li>{phrase("other projects")}</li>
        <li>{phrase("the operator API")}</li>
      </ul>
    </Section>
  );
}

function WorkCard({
  work,
  canWrite,
  onDone,
}: {
  work: Work;
  canWrite: boolean;
  onDone?: (id: string) => void;
}) {
  const phrase = usePhrase();
  return (
    <article className="rounded-md border border-border p-3 text-sm">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div>
          <p className="font-medium">{work.title || phrase("Sent message")}</p>
          <p className="text-muted-foreground">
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
          <p className="mt-2">
            <span className="text-muted-foreground">{phrase("Person on this message")}</span>{" "}
            {work.counterparty}
          </p>
        )
      )}
      <p className="mt-1 break-all text-xs text-muted-foreground">
        {phrase("Work id")} {work.id}
      </p>
      {work.detail && (
        <pre className="mt-2 max-h-40 overflow-auto whitespace-pre-wrap text-xs text-muted-foreground">
          {work.detail}
        </pre>
      )}
    </article>
  );
}

function TurnView({ turn }: { turn: Turn }) {
  const phrase = usePhrase();
  const mine = turn.role === "member";
  return (
    <div className={mine ? "ml-8" : "mr-8"}>
      <div
        className={
          mine
            ? "rounded-md bg-secondary px-3 py-2 text-sm"
            : "rounded-md border border-border px-3 py-2 text-sm"
        }
      >
        {mine ? (
          <p className="whitespace-pre-wrap">{turn.body}</p>
        ) : turn.reply ? (
          <div className="space-y-2">
            {replyLead(turn.reply, phrase) && (
              <p className="whitespace-pre-wrap">{replyLead(turn.reply, phrase)}</p>
            )}
            {turn.reply.closed && turn.reply.closed.length > 0 && (
              <ul className="break-all text-xs text-muted-foreground">
                {turn.reply.closed.map((id) => (
                  <li key={id}>{id}</li>
                ))}
              </ul>
            )}
            {turn.reply.sent?.map((sent) => (
              <p key={sent.message_id} className="text-xs text-muted-foreground">
                {phrase("Sent")} {sent.message_id}
              </p>
            ))}
          </div>
        ) : (
          <p className="whitespace-pre-wrap">{turn.body}</p>
        )}
      </div>
      <p className="mt-1 text-xs text-muted-foreground">
        <Time value={turn.created_at} />
      </p>
    </div>
  );
}

function ProviderForm({ desk, onSaved }: { desk: Desk; onSaved: () => void }) {
  const phrase = usePhrase();
  const [provider, setProvider] = useState(desk.provider || "openai");
  const [model, setModel] = useState(desk.model || "");
  const [key, setKey] = useState("");
  const [inputUsd, setInputUsd] = useState(
    desk.input_micros_per_million ? String(desk.input_micros_per_million / 1_000_000) : "",
  );
  const [outputUsd, setOutputUsd] = useState(
    desk.output_micros_per_million ? String(desk.output_micros_per_million / 1_000_000) : "",
  );
  return (
    <Section title={phrase("Provider")}>
      <p className="text-sm text-muted-foreground">
        {phrase("The key is stored sealed. It is never shown again.")}
      </p>
      <p className="text-sm text-muted-foreground">
        {phrase("Used to meter spend here. This is our price, not the provider invoice.")}
      </p>
      {desk.key_hint && (
        <p className="text-sm">
          {phrase("Current key")} {desk.key_hint}
        </p>
      )}
      <form
        className="mt-3 space-y-3"
        onSubmit={async (e) => {
          e.preventDefault();
          const input = Number(inputUsd);
          const output = Number(outputUsd);
          if (!Number.isFinite(input) || !Number.isFinite(output)) return;
          const saved = await run(
            () =>
              admin.send("/agent/provider", "PUT", {
                provider,
                model: model.trim(),
                key,
                input_usd: input,
                output_usd: output,
              }),
            phrase("Provider key saved."),
          );
          if (saved) {
            setKey("");
            onSaved();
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
          </select>
        </Field>
        <Field label={phrase("Model")}>
          <input className={inputClass} value={model} onChange={(e) => setModel(e.target.value)} />
        </Field>
        <Field label={phrase("API key")}>
          <input
            className={inputClass}
            type="password"
            autoComplete="new-password"
            value={key}
            onChange={(e) => setKey(e.target.value)}
          />
        </Field>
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
        <div className="flex flex-wrap gap-2">
          <Button type="submit">{phrase("Save provider key")}</Button>
          <Button
            type="button"
            variant="outline"
            onClick={async () => {
              const ok = await run(
                () => admin.send("/agent/provider/test", "POST"),
                phrase("The provider answered."),
              );
              if (ok) onSaved();
            }}
          >
            {phrase("Test the provider")}
          </Button>
        </div>
      </form>
    </Section>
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
    queryFn: () => api.get<Desk>("/agent"),
  });
  const save = (desk: Desk) => client.setQueryData(key("agent"), desk);
  return (
    <>
      <PageHeader
        title={phrase("Agent")}
        description={phrase(
          "One agent for this project. You talk to it here and read its replies in this thread. It only sees the live work you give it.",
        )}
      />
      <div className="mb-6">
        <ClosedList />
      </div>
      <DataState q={q}>
        {(desk) => (
          <AgentDeskView
            desk={desk}
            canWrite={canWrite}
            onDesk={save}
            onRefresh={() => client.invalidateQueries({ queryKey: key("agent") })}
          />
        )}
      </DataState>
    </>
  );
}

function AgentDeskView({
  desk,
  canWrite,
  onDesk,
  onRefresh,
}: {
  desk: Desk;
  canWrite: boolean;
  onDesk: (desk: Desk) => void;
  onRefresh: () => void;
}) {
  const phrase = usePhrase();
  const { api } = useWorkspace();
  const [text, setText] = useState("");
  const [busy, setBusy] = useState(false);
  const [kind, setKind] = useState("inbound");
  const [objectId, setObjectId] = useState("");
  const [title, setTitle] = useState("");
  const [send, setSend] = useState(false);
  const [cap, setCap] = useState(
    desk.spend_cap_micros ? String(desk.spend_cap_micros / 1_000_000) : "",
  );
  const capped = desk.spend_cap_micros > 0 && desk.usage_micros >= desk.spend_cap_micros;
  const blocked = desk.stopped || capped;
  const act = async (fn: () => Promise<Desk | undefined>) => {
    if (busy) return;
    setBusy(true);
    const next = await fn();
    setBusy(false);
    if (next) onDesk(next);
  };
  return (
    <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
      <Section title={phrase("Thread")}>
        {desk.messages.length === 0 ? (
          <p className="text-sm text-muted-foreground">{phrase("The thread is empty.")}</p>
        ) : (
          <div className="space-y-3" aria-live="polite">
            {desk.messages.map((turn) => (
              <TurnView key={turn.id} turn={turn} />
            ))}
          </div>
        )}
        {desk.stopped && <p className="mt-3 text-sm">{phrase("The agent is stopped.")}</p>}
        {capped && <p className="mt-3 text-sm">{phrase("The spend cap is reached.")}</p>}
        {!desk.provider_configured && (
          <p className="mt-3 text-sm text-muted-foreground">
            {phrase("No provider key yet. The agent can only report the work it was given.")}
          </p>
        )}
        {canWrite ? (
          <form
            className="mt-4 space-y-2"
            onSubmit={(e: FormEvent) => {
              e.preventDefault();
              const body = text.trim();
              if (!body || blocked) return;
              void act(async () => {
                const next = await run(
                  () => api.send<Desk>("/agent/messages", "POST", { text: body }),
                  "",
                );
                if (next) setText("");
                return next;
              });
            }}
          >
            <Field label={phrase("Write to the agent")}>
              <textarea
                className={textareaClass}
                rows={3}
                value={text}
                disabled={blocked || busy}
                onChange={(e) => setText(e.target.value)}
              />
            </Field>
            <Button type="submit" disabled={blocked || busy || text.trim() === ""}>
              {phrase("Send")}
            </Button>
          </form>
        ) : (
          <p className="mt-4 text-sm text-muted-foreground">
            {phrase("You can read this thread. A developer can give work and talk to the agent.")}
          </p>
        )}
      </Section>
      <div className="space-y-4">
        <Section title={phrase("Work it has been given")}>
          {desk.open.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              {phrase("No work is open. The agent will not look at other mail.")}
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
                        () => api.send<Desk>(`/agent/work/${id}/done`, "POST"),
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
              className="mt-4 space-y-3"
              onSubmit={(e) => {
                e.preventDefault();
                void act(async () => {
                  const next = await run(
                    () =>
                      api.send<Desk>("/agent/work", "POST", {
                        kind,
                        object_id: objectId.trim(),
                        title: title.trim(),
                        send,
                      }),
                    phrase("Work given."),
                  );
                  if (next) {
                    setObjectId("");
                    setTitle("");
                    setSend(false);
                  }
                  return next;
                });
              }}
            >
              <p className="text-sm font-medium">{phrase("Give work")}</p>
              <p className="text-sm text-muted-foreground">
                {phrase(
                  "A reply goes only to the person on that one message. The agent does not choose the address.",
                )}
              </p>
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
              <Field label={phrase("Message id")} hint={phrase("Paste the id from Inbox or Sent.")}>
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
              <label className="flex items-start gap-2 text-sm">
                <input
                  type="checkbox"
                  className="mt-1"
                  checked={send}
                  onChange={(e) => setSend(e.target.checked)}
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
        <Section title={phrase("Spend so far")}>
          <p className="text-sm">${money(desk.usage_micros)}</p>
          <p className="text-sm text-muted-foreground">
            {desk.spend_cap_micros > 0
              ? `${phrase("Spend cap")} $${money(desk.spend_cap_micros)}`
              : phrase("No cap")}
          </p>
          {canWrite && (
            <form
              className="mt-3 space-y-2"
              onSubmit={(e) => {
                e.preventDefault();
                const usd = cap.trim() === "" ? 0 : Number(cap);
                if (!Number.isFinite(usd)) return;
                void act(() =>
                  run(() => api.send<Desk>("/agent/cap", "PUT", { usd }), phrase("Cap saved.")),
                );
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
              <Button type="submit" variant="outline" disabled={busy}>
                {phrase("Save cap")}
              </Button>
            </form>
          )}
          {canWrite && (
            <div className="mt-3">
              {desk.stopped ? (
                <Button
                  type="button"
                  onClick={() =>
                    void act(() =>
                      run(() => api.send<Desk>("/agent/resume", "POST"), phrase("Agent resumed.")),
                    )
                  }
                >
                  {phrase("Resume the agent")}
                </Button>
              ) : (
                <Button
                  type="button"
                  variant="outline"
                  onClick={() =>
                    void act(() =>
                      run(() => api.send<Desk>("/agent/stop", "POST"), phrase("Agent stopped.")),
                    )
                  }
                >
                  {phrase("Stop the agent")}
                </Button>
              )}
            </div>
          )}
        </Section>
        {desk.operator && <ProviderForm desk={desk} onSaved={onRefresh} />}
      </div>
    </div>
  );
}
