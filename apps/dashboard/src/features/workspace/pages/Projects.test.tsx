import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, expect, it, vi } from "vitest";
import { admin } from "@/lib/admin-api";
import { WorkspaceProvider } from "@/features/workspace/context";
import { Projects } from "./Admin";

afterEach(() => {
  vi.restoreAllMocks();
});

it("shows each project as a card with its counts and actions", async () => {
  vi.spyOn(admin, "get").mockImplementation(async (path: string) => {
    if (path.includes("archived")) return { items: [] } as never;
    return {
      items: [
        {
          id: "1",
          name: "dadi",
          enabled: true,
          role: "owner",
          send_per_minute: 1000,
          send_per_day: 100000,
          recipient_per_minute: 10,
          recipient_per_hour: 20,
          created_at: "2026-01-01T00:00:00Z",
          senders: 2,
          domains: 1,
          members: 0,
          messages_30d: 54,
          keys: { live_active: 3, live_revoked: 0, sandbox_active: 0, sandbox_revoked: 0 },
        },
      ],
      has_more: false,
      limit: 50,
    } as never;
  });
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <MemoryRouter>
      <QueryClientProvider client={client}>
        <WorkspaceProvider project="dadi">
          <Projects />
        </WorkspaceProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  expect(await screen.findByRole("link", { name: "dadi" })).toHaveAttribute(
    "href",
    "/p/dadi/dashboard",
  );
  expect(screen.getByText("54")).toBeInTheDocument();
  expect(screen.getByText(/1000\/min/)).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Open" })).toHaveAttribute("href", "/p/dadi/dashboard");
  expect(screen.getByRole("link", { name: "Environments" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Limits" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Disable" })).toBeInTheDocument();
});
