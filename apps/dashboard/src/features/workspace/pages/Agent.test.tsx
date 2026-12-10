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
  open: [
    {
      id: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
      kind: "inbound",
      object_id: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
      title: "Invoice 18",
      actions: "read,send",
      status: "open",
      counterparty: "ada@example.org",
      created_at: "2026-12-10T12:00:00Z",
    },
  ],
  done: [],
  messages: [
    {
      id: "m1",
      role: "member",
      body: "Please reply to the invoice",
      created_at: "2026-12-10T12:01:00Z",
    },
    {
      id: "m2",
      role: "agent",
      reply: { type: "reply", text: "I can see the invoice." },
      created_at: "2026-12-10T12:01:01Z",
    },
  ],
  usage_micros: 0,
  spend_cap_micros: 0,
  stopped: false,
  provider_configured: false,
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

it("renders the Linear-style agent canvas without the Closed box or settings forms", async () => {
  expect(findNav("agent")?.group.label).toBe("Agents");
  expect(findNav("agent")?.item.label).toBe("Agent");
  vi.spyOn(admin, "get").mockImplementation(async (path: string) => {
    if (path.endsWith("/context"))
      return { role: "developer", project: "demo", mode: "live" } as never;
    if (path.endsWith("/agent")) return desk as never;
    return { items: [] } as never;
  });
  wrap(<Agent />);
  expect(await screen.findByText("Please reply to the invoice")).toBeInTheDocument();
  expect(screen.getByText("I can see the invoice.")).toBeInTheDocument();
  expect(screen.getByText("Invoice 18")).toBeInTheDocument();
  expect(screen.queryByText("Closed to this agent")).not.toBeInTheDocument();
  expect(screen.queryByText("Spend so far")).not.toBeInTheDocument();
  expect(screen.queryByText("Save provider key")).not.toBeInTheDocument();
});

it("renders the floating Agent widget popover with New chat and Open in workbench", async () => {
  vi.spyOn(admin, "get").mockImplementation(async (path: string) => {
    if (path.endsWith("/context"))
      return { role: "developer", project: "demo", mode: "live" } as never;
    if (path.endsWith("/agent")) return { ...desk, messages: [] } as never;
    return { items: [] } as never;
  });
  wrap(<AgentWidget />);
  fireEvent.click(screen.getByRole("button", { name: "Agent" }));
  expect(await screen.findByText("New chat")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: /Open in workbench/i })).toBeInTheDocument();
  expect(screen.getByLabelText("Ask Njiwa")).toBeInTheDocument();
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
