import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { expect, it } from "vitest";
import { WorkspaceProvider } from "@/features/workspace/context";
import { findNav } from "../nav";
import { AgentSetup } from "./AgentSetup";

it("is in the Developers nav and walks through a sandbox config", () => {
  expect(findNav("agent-setup")?.item.label).toBe("Agent setup");
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <MemoryRouter initialEntries={["/p/demo/agent-setup"]}>
      <QueryClientProvider client={client}>
        <WorkspaceProvider project="demo">
          <Routes>
            <Route path="/p/:project/agent-setup" element={<AgentSetup />} />
          </Routes>
        </WorkspaceProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  expect(screen.getByRole("heading", { name: "Agent setup" })).toBeTruthy();
  expect(screen.getByText("1. Create a key")).toBeTruthy();
  expect(screen.getByText("Rules")).toBeTruthy();
  expect(screen.getByText("send_email")).toBeTruthy();
  expect(document.body.textContent).toContain("dmk_sbx_…");
  expect(screen.getByRole("link", { name: "Open API keys" }).getAttribute("href")).toContain(
    "mode=sandbox",
  );
  fireEvent.change(screen.getByRole("combobox"), { target: { value: "live" } });
  expect(document.body.textContent).toContain("dmk_liv_…");
  expect(screen.getByRole("link", { name: "Open API keys" }).getAttribute("href")).not.toContain(
    "mode=sandbox",
  );
});
