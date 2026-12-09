import assert from "node:assert/strict";
import test from "node:test";
import { ApiFailure, ControlClient, parseRuntimePage, parseWorkspacePage } from "./api";
import type { BrokerRequest, PraxisControlHost } from "./contracts";
import { runtimeWire, workspaceWire } from "./test/fixtures";

test("runtime parser accepts the low-sensitivity projection and rejects leaked authority fields", () => {
  assert.equal(parseRuntimePage({ items: [runtimeWire], page: 1, page_size: 25, total: 1 }).items[0]?.runtimeId, "runtime-a");
  for (const field of ["tenant_id", "owner_key", "endpoint", "runtime_token", "secret_value", "tool_output"]) {
    assert.throws(() => parseRuntimePage({ items: [{ ...runtimeWire, [field]: "sensitive" }], page: 1, page_size: 25, total: 1 }), ApiFailure);
  }
});

test("workspace parser binds the relative path to the workspace and rejects host paths", () => {
  assert.equal(parseWorkspacePage({ items: [workspaceWire], page: 1, page_size: 25, total: 1 }).items[0]?.workspaceId, "workspace-a");
  assert.throws(() => parseWorkspacePage({ items: [{ ...workspaceWire, relative_path: "/var/lib/workspace-a" }], page: 1, page_size: 25, total: 1 }), ApiFailure);
  assert.throws(() => parseWorkspacePage({ items: [{ ...workspaceWire, tenant_id: "tenant-a" }], page: 1, page_size: 25, total: 1 }), ApiFailure);
});

test("client uses the Console broker without self-reported identity or credentials", async () => {
  const requests: BrokerRequest[] = [];
  const host: PraxisControlHost = { locale: "en-US", hasCapability: () => true, async request(input) { requests.push(input); return jsonResponse({ items: [runtimeWire], page: 1, page_size: 25, total: 1 }); } };
  await new ControlClient(host).listRuntimes({ page: 1, pageSize: 25, sort: "updated_at", direction: "desc", state: "ready", userId: "user-a" });
  assert.equal(requests[0]?.audience, "praxis-control");
  assert.match(requests[0]?.path ?? "", /^\/api\/control-management\/v1\/runtimes\?/);
  assert.equal(requests[0]?.path.includes("tenant"), false);
  const headers = new Headers(requests[0]?.init?.headers);
  assert.equal(headers.has("Authorization"), false);
  assert.equal(headers.has("Cookie"), false);
  assert.equal(headers.has("X-Tenant-ID"), false);
  assert.equal(requests[0]?.init?.method, "GET");
  assert.equal(requests[0]?.init?.body, undefined);
});

test("workspace runtime filter is explicit and never creates a tenant selector", async () => {
  const requests: BrokerRequest[] = [];
  const host: PraxisControlHost = { locale: "en-US", hasCapability: () => true, async request(input) { requests.push(input); return jsonResponse({ items: [workspaceWire], page: 1, page_size: 100, total: 1 }); } };
  await new ControlClient(host).listWorkspaces({ page: 1, pageSize: 100, sort: "created_at", direction: "asc", runtimeId: "runtime-a" });
  assert.equal(requests[0]?.path.includes("runtime_id=runtime-a"), true);
  assert.equal(requests[0]?.path.includes("tenant"), false);
  await assert.rejects(() => new ControlClient(host).listRuntimes({ page: 1, pageSize: 25, sort: "updated_at", direction: "desc", runtimeId: "runtime-a" }), ApiFailure);
});

function jsonResponse(value: unknown): Response { return new Response(JSON.stringify(value), { status: 200, headers: { "Content-Type": "application/json" } }); }
