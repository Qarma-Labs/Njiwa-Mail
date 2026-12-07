import { useState } from "react";
import { Link } from "react-router-dom";
import { Button } from "@/components/ui/button";
import { usePhrase } from "@/features/i18n/i18n";
import { docsHome, welcomeLinks } from "@/features/welcome/config";
import { useSendingEnvironment, useWorkspace, type Env } from "../context";
import { SendingMode, withSendingMode } from "../SendingMode";
import { CopyButton, PageHeader, Section } from "../ui";

const tools: [string, string, string][] = [
  ["send_email", "POST /v1/emails", "emails:send"],
  ["send_batch", "POST /v1/emails/batch", "emails:send"],
  ["get_email", "GET /v1/emails/{id}", "emails:read"],
  ["cancel_email", "POST /v1/emails/{id}/cancel", "emails:send"],
  ["verify_addresses", "POST /v1/addresses/verify", "addresses:verify"],
  ["upsert_contact", "POST /v1/contacts", "contacts:manage"],
  ["delete_contact", "DELETE /v1/contacts/{ref}", "contacts:manage"],
  ["list_lists", "GET /v1/lists", "contacts:manage"],
  ["list_suppressions", "GET /v1/suppressions", "suppressions:manage"],
  ["add_suppression", "POST /v1/suppressions", "suppressions:manage"],
  ["remove_suppression", "DELETE /v1/suppressions/{id}", "suppressions:manage"],
  ["list_inbound", "GET /v1/inbound", "inbound:read"],
  ["get_inbound", "GET /v1/inbound/{id}", "inbound:read"],
];

export function AgentSetup() {
  const phrase = usePhrase();
  const { to } = useWorkspace();
  const [env, setEnv] = useState<Env>("sandbox");
  const { info } = useSendingEnvironment(env);
  const host = (info?.api_host || window.location.origin).replace(/\/+$/, "");
  const key = env === "live" ? "dmk_liv_…" : "dmk_sbx_…";
  const config = JSON.stringify(
    {
      mcpServers: {
        "njiwa-mail": {
          command: "njiwa-mail",
          args: ["mcp"],
          env: { NJIWA_MAIL_URL: host, NJIWA_MAIL_API_KEY: key },
        },
      },
    },
    null,
    2,
  );
  const guide = docsHome(welcomeLinks.docs);
  return (
    <>
      <PageHeader
        title={phrase("Agent setup")}
        description={phrase(
          "Connect a coding agent to this project so it can send and read mail through the public API.",
        )}
        action={
          guide ? (
            <Button asChild variant="outline">
              <a href={guide + "/guides/mcp"} target="_blank" rel="noopener noreferrer">
                {phrase("Written guide")}
              </a>
            </Button>
          ) : undefined
        }
      />
      <div className="mb-4">
        <SendingMode value={env} onChange={setEnv} />
      </div>
      <div className="space-y-4">
        <Section title={phrase("1. Create a key")}>
          <p className="mb-3 text-sm leading-relaxed">
            {phrase(
              "Create a key for the environment selected above. Start with Sandbox: that key never sends real mail. Copy the secret when it is shown. It is not shown again.",
            )}
          </p>
          <Button asChild size="sm">
            <Link to={withSendingMode(to("keys"), env)}>{phrase("Open API keys")}</Link>
          </Button>
          <p className="mb-2 mt-4 text-sm leading-relaxed">
            {phrase("Tick only the scopes the agent needs.")}
          </p>
          <ul className="space-y-1 text-sm">
            <li>
              <code>emails:send</code> —{" "}
              {phrase("Send with a template, schedule a send, or cancel one.")}
            </li>
            <li>
              <code>emails:send_raw</code> —{" "}
              {phrase("Also required when the agent writes the subject, HTML, or text itself.")}
            </li>
            <li>
              <code>emails:read</code> — {phrase("Read the status of a message.")}
            </li>
            <li>
              <code>addresses:verify</code> — {phrase("Check whether addresses look sendable.")}
            </li>
            <li>
              <code>contacts:manage</code> — {phrase("Add, update, and remove contacts and lists.")}
            </li>
            <li>
              <code>suppressions:manage</code> —{" "}
              {phrase("Add and remove addresses that must not be mailed.")}
            </li>
            <li>
              <code>inbound:read</code> — {phrase("Read mail that arrived for this project.")}
            </li>
          </ul>
        </Section>
        <Section title={phrase("2. Put the command on the agent's computer")}>
          <p className="text-sm leading-relaxed">
            {phrase(
              "The agent starts njiwa-mail mcp on the same computer. Build it from a checkout of this repository with go build -o njiwa-mail . and put that binary on PATH, or set command to its full path.",
            )}
          </p>
          <p className="mt-2 text-sm leading-relaxed">
            {phrase(
              "NJIWA_MAIL_URL must be reachable from that computer. Use this instance's origin, with no path.",
            )}
          </p>
        </Section>
        <Section title={phrase("3. Paste the configuration")}>
          <p className="mb-3 text-sm leading-relaxed">
            {phrase(
              "Paste this into the agent's MCP settings and replace the key with the secret you copied. If either value is missing, the process exits before it connects.",
            )}
          </p>
          <div className="relative">
            <pre className="overflow-x-auto rounded-lg bg-muted/50 p-3 text-xs">{config}</pre>
            <div className="absolute right-2 top-2">
              <CopyButton text={config} label="MCP configuration" />
            </div>
          </div>
          <p className="mt-2 flex flex-wrap items-center gap-2 text-xs">
            {phrase("API host")}: <code>{host}</code> <CopyButton text={host} label="API host" />
          </p>
        </Section>
        <Section title={phrase("Rules")}>
          <ul className="list-disc space-y-2 pl-5 text-sm leading-relaxed">
            <li>
              {phrase(
                "One idempotency key per send. Reuse that key when you retry the same send. A new message needs a new key.",
              )}
            </li>
            <li>
              {phrase(
                "submitted means the mail server accepted the message. It does not mean the recipient received it.",
              )}
            </li>
            <li>
              {phrase(
                "A Sandbox key stays on this server and never sends mail. Switch to Live only when you intend real delivery.",
              )}
            </li>
            <li>
              {phrase(
                "Keep the key in the agent config on that computer. Do not put it in a browser, a frontend, or a git repository.",
              )}
            </li>
            <li>
              {phrase(
                "A missing scope comes back as 403. The agent still lists every tool, and 409 is also a tool error.",
              )}
            </li>
            <li>
              {phrase(
                "get_email returns status metadata only. It does not include the recipient or the body.",
              )}
            </li>
            <li>
              {phrase(
                "Inbound tools return the same JSON as the API. They do not return attachment bytes.",
              )}
            </li>
            <li>{phrase("cancel_email works only while the message is queued or scheduled.")}</li>
            <li>
              {phrase(
                "These tools call the public /v1 API. They do not call the operator admin API, and they are not a search tool for the documentation.",
              )}
            </li>
          </ul>
        </Section>
        <Section title={phrase("Tools")}>
          <p className="mb-3 text-sm leading-relaxed">
            {phrase(
              "Each tool forwards to the public API. The key must include the scope in this table. A written subject, HTML, or text on send_email also needs emails:send_raw.",
            )}
          </p>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b text-xs text-muted-foreground">
                  <th className="py-2 pr-4 font-medium">{phrase("Tool")}</th>
                  <th className="py-2 pr-4 font-medium">{phrase("API")}</th>
                  <th className="py-2 font-medium">{phrase("Scope")}</th>
                </tr>
              </thead>
              <tbody>
                {tools.map(([name, api, scope]) => (
                  <tr key={name} className="border-b border-border/60">
                    <td className="py-2 pr-4">
                      <code>{name}</code>
                    </td>
                    <td className="py-2 pr-4">
                      <code>{api}</code>
                    </td>
                    <td className="py-2">
                      <code>{scope}</code>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </Section>
      </div>
    </>
  );
}
