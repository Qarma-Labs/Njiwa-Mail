import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, expect, it, vi } from "vitest";
import { admin } from "@/lib/admin-api";
import { WorkspaceProvider } from "@/features/workspace/context";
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
  operator: false,
  input_micros_per_million: 0,
  output_micros_per_million: 0,
};

it("shows one agent, the work it was given, and what stays closed", async () => {
  expect(findNav("agent")?.group.label).toBe("Agents");
  expect(findNav("agent")?.item.label).toBe("Agent");
  vi.spyOn(admin, "get").mockImplementation(async (path: string) => {
    if (path.endsWith("/context"))
      return { role: "developer", project: "demo", mode: "live" } as never;
    if (path.endsWith("/agent")) return desk as never;
    return { items: [] } as never;
  });
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <MemoryRouter>
      <QueryClientProvider client={client}>
        <WorkspaceProvider project="demo">
          <Agent />
        </WorkspaceProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  expect(screen.getByRole("heading", { name: "Agent" })).toBeInTheDocument();
  expect(screen.getByText("other messages")).toBeInTheDocument();
  expect(screen.queryByText("Choose an agent")).not.toBeInTheDocument();
  expect(await screen.findByText("Invoice 18")).toBeInTheDocument();
  expect(screen.getByText("Please reply to the invoice")).toBeInTheDocument();
  expect(screen.getByText("I can see the invoice.")).toBeInTheDocument();
  expect(screen.getByText("Read and send", { exact: false })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Give this work" })).toBeInTheDocument();
});
