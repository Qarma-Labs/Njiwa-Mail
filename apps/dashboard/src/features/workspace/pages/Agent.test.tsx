import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, expect, it, vi } from "vitest";
import { admin } from "@/lib/admin-api";
import { WorkspaceProvider } from "@/features/workspace/context";
import Settings from "@/features/mail/Settings";
import { AgentWidget } from "../AgentWidget";
import { findNav } from "../nav";
import { Agent } from "./Agent";

afterEach(() => {
  vi.restoreAllMocks();
});

const desk = {
  open: [],
  done: [],
  messages: [
    {
      id: "m1",
      role: "member",
      body: "Summarize recent domain status",
      created_at: "2026-12-10T12:01:00Z",
    },
    {
      id: "m2",
      role: "agent",
      reply: {
        type: "reply",
        text: "All domains are verified.",
        steps: [{ tool: "list_domains", scope: "domains", summary: "2 domains", ok: true }],
      },
      created_at: "2026-12-10T12:01:01Z",
    },
  ],
  usage_micros: 0,
  spend_cap_micros: 0,
  stopped: false,
  provider_configured: true,
  scopes: ["messages", "domains"],
  operator: true,
  input_micros_per_million: 0,
  output_micros_per_million: 0,
};

function wrap(node: React.ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <MemoryRouter>
      <QueryClientProvider client={client}>
        <WorkspaceProvider project="demo">{node}</WorkspaceProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
}

it("renders the clean Linear-style agent chat without Work, Closed box, or settings forms", async () => {
  expect(findNav("agent")?.group.label).toBe("Agents");
  expect(findNav("agent")?.item.label).toBe("Agent");
  vi.spyOn(admin, "get").mockImplementation(async (path: string) => {
    if (path.endsWith("/context"))
      return { role: "developer", project: "demo", mode: "live" } as never;
    if (path.endsWith("/agent")) return desk as never;
    return { items: [] } as never;
  });
  wrap(<Agent />);
  expect(await screen.findByText("Summarize recent domain status")).toBeInTheDocument();
  expect(screen.getByText("All domains are verified.")).toBeInTheDocument();
  expect(screen.getByText("List domains")).toBeInTheDocument();
  expect(screen.queryByText("Work")).not.toBeInTheDocument();
  expect(screen.queryByText("Give work")).not.toBeInTheDocument();
  expect(screen.queryByText("Closed to this agent")).not.toBeInTheDocument();
  expect(screen.queryByText("Spend so far")).not.toBeInTheDocument();
  expect(screen.queryByText("Save provider key")).not.toBeInTheDocument();
});

it("renders the floating bottom-right Agent quick-chat widget independently of main chat", async () => {
  vi.spyOn(admin, "get").mockImplementation(async (path: string) => {
    if (path.endsWith("/context"))
      return { role: "developer", project: "demo", mode: "live" } as never;
    return { items: [] } as never;
  });
  const send = vi.spyOn(admin, "send").mockResolvedValue({
    reply: {
      type: "reply",
      text: "Quick reply!",
      steps: [{ tool: "list_contacts", scope: "contacts", summary: "1 contact", ok: true }],
    },
  } as never);
  wrap(<AgentWidget />);
  fireEvent.click(screen.getByRole("button", { name: "Agent" }));
  expect(await screen.findByText("New chat")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: /Open in workbench/i })).toBeInTheDocument();
  const input = await screen.findByPlaceholderText("Ask Njiwa");
  fireEvent.change(input, { target: { value: "Quick question" } });
  fireEvent.click(screen.getByRole("button", { name: "Send" }));
  expect(await screen.findByText("Quick reply!")).toBeInTheDocument();
  expect(screen.getByText("Search contacts")).toBeInTheDocument();
  expect(send).toHaveBeenCalledWith("/w/demo/live/agent/quick", "POST", {
    messages: [{ role: "user", text: "Quick question" }],
  });
});

it("hosts AI provider (including Grok), spend cap, stop switch, and agent scopes in Settings", async () => {
  vi.spyOn(admin, "get").mockImplementation(async (path: string) => {
    if (path.endsWith("/context")) return { role: "owner", project: "demo", mode: "live" } as never;
    if (path.endsWith("/agent")) return desk as never;
    if (path === "/settings") return { login_attempts_per_account: 10 } as never;
    return { items: [] } as never;
  });
  wrap(<Settings />);
  expect(await screen.findByText("Spend so far")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Save cap" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Stop the agent" })).toBeInTheDocument();
  expect(screen.getByRole("option", { name: "Grok (xAI)" })).toBeInTheDocument();
  expect(screen.getByText("Agent scopes")).toBeInTheDocument();
  expect(screen.getByText("Other messages")).toBeInTheDocument();
  expect(screen.getByText("Other inbound mail")).toBeInTheDocument();
  expect(screen.getByText("The operator API")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Save scopes" })).toBeInTheDocument();
});
