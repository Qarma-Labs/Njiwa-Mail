import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, expect, it, vi } from "vitest";
import { AuthProvider } from "@/features/auth/auth";
import { admin } from "@/lib/admin-api";
import { Users } from "./Admin";

afterEach(() => {
  vi.restoreAllMocks();
});

it("shows each person as a card and keeps actions off your own account", async () => {
  vi.spyOn(admin, "me").mockResolvedValue({
    id: "me",
    email: "test@qarmalab.dev",
    role: "admin",
    installation_operator: true,
    mfa_enabled: true,
    mfa_enrollment_required: false,
    csrf_token: "t",
    expires_at: "2026-12-31T00:00:00Z",
  });
  vi.spyOn(admin, "get").mockResolvedValue({
    items: [
      {
        id: "me",
        email: "test@qarmalab.dev",
        installation_operator: true,
        mfa_enabled: true,
        disabled: false,
        last_login_at: "2026-12-08T00:00:00Z",
      },
      {
        id: "2",
        email: "other@example.org",
        installation_operator: false,
        mfa_enabled: false,
        disabled: false,
        last_login_at: null,
      },
    ],
    has_more: false,
    limit: 100,
  } as never);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <MemoryRouter>
      <QueryClientProvider client={client}>
        <AuthProvider>
          <Users />
        </AuthProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  expect(await screen.findByRole("heading", { name: "test@qarmalab.dev" })).toBeInTheDocument();
  expect(screen.getByRole("heading", { name: "other@example.org" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Add user" })).toBeInTheDocument();
  expect(screen.getAllByRole("button", { name: "Disable" })).toHaveLength(1);
  expect(screen.getByRole("button", { name: "Make operator" })).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Reset two-step" })).not.toBeInTheDocument();
});
