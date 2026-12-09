import assert from "node:assert/strict";
import test from "node:test";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import React from "react";
import { ControlResourcesPage } from "./ControlResourcesPage";
import type { BrokerRequest, PraxisControlHost } from "./contracts";
import { runtimeWire, workspaceWire } from "./test/fixtures";

test("resource page loads tenant-derived runtime data and opens a read-only sheet", async () => {
  const requests: BrokerRequest[] = [];
  render(<ControlResourcesPage host={hostWith(requests)} />);
  assert.ok((await screen.findAllByText("runtime-a")).length >= 1);
  assert.equal(screen.queryByText("tenant-a"), null);
  const trigger = screen.getByRole("button", { name: "Open details for runtime-a" });
  fireEvent.click(trigger);
  const dialog = await screen.findByRole("dialog");
  assert.equal(dialog.textContent?.includes("Internal endpoints and credentials are never exposed"), true);
  assert.equal(dialog.textContent?.includes("registry.example.com/coding"), true);
  assert.equal(screen.queryByRole("button", { name: /stop|delete|rebuild/i }), null);
  assert.ok(await screen.findByText("Related workspaces"));
  await waitFor(() => assert.equal(requests.some((request) => request.path.includes("/workspaces?") && request.path.includes("runtime_id=runtime-a")), true));
  fireEvent.keyDown(dialog, { key: "Escape" });
  await waitFor(() => assert.equal(screen.queryByRole("dialog"), null));
  assert.equal(requests.some((request) => request.path.includes("tenant_id")), false);
});

test("invalid exact filters are rejected before any backend request", async () => {
  const requests: BrokerRequest[] = [];
  render(<ControlResourcesPage host={hostWith(requests)} />);
  await screen.findAllByText("runtime-a");
  const before = requests.length;
  fireEvent.change(screen.getByPlaceholderText("Exact user ID"), { target: { value: "../../tenant-b" } });
  fireEvent.click(screen.getByRole("button", { name: "Apply filters" }));
  assert.ok(await screen.findByRole("alert"));
  assert.equal(requests.length, before);
});

test("workspace tab requests only the workspace endpoint and opens its sheet", async () => {
  const requests: BrokerRequest[] = [];
  render(<ControlResourcesPage host={hostWith(requests)} />);
  await screen.findAllByText("runtime-a");
  fireEvent.click(screen.getByRole("tab", { name: "Workspaces" }));
  assert.ok((await screen.findAllByText("workspace-a")).length >= 1);
  fireEvent.click(screen.getByRole("button", { name: "Open details for workspace-a" }));
  const dialog = await screen.findByRole("dialog");
  assert.equal(dialog.textContent?.includes("/workspaces/workspace-a"), true);
  assert.equal(requests.some((request) => request.path.startsWith("/api/control-management/v1/workspaces?")), true);
});

function hostWith(requests: BrokerRequest[]): PraxisControlHost {
  return {
    locale: "en-US", hasCapability: () => true,
    async request(input) { requests.push(input); return input.path.includes("/workspaces?") ? jsonResponse({ items: [workspaceWire], page: 1, page_size: 25, total: 1 }) : jsonResponse({ items: [runtimeWire], page: 1, page_size: 25, total: 1 }); },
  };
}
function jsonResponse(value: unknown): Response { return new Response(JSON.stringify(value), { status: 200, headers: { "Content-Type": "application/json" } }); }
