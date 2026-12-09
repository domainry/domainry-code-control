import { controlAudience, type PraxisControlHost } from "./contracts";

export type RuntimeState = "provisioning" | "ready" | "stopping" | "stopped" | "failed";
export type WorkspaceState = "active" | "deleting";
export type DriverKind = "local_docker" | "remote_docker" | "kubernetes";
export type SortDirection = "asc" | "desc";
export type SortField = "updated_at" | "created_at" | "state" | "user_id";

export interface PageQuery {
  page: number;
  pageSize: number;
  sort: SortField;
  direction: SortDirection;
  state?: RuntimeState | WorkspaceState;
  driver?: DriverKind;
  runtimeId?: string;
  userId?: string;
  executionProfile?: string;
}

export interface RuntimeItem {
  runtimeId: string;
  userId: string;
  executionProfile: string;
  driver: DriverKind;
  nodeId?: string;
  imageReference: string;
  imageDigest: string;
  cpuCount: number;
  memoryBytes: number;
  volumeBytes: number;
  pidLimit: number;
  idleTimeoutMilliseconds: number;
  readOnlyRootFS: boolean;
  securityProfileRevision: string;
  networkPolicyRevision: string;
  fencingRevision: number;
  state: RuntimeState;
  observedAtMilliseconds?: number;
  createdAtMilliseconds: number;
  updatedAtMilliseconds: number;
}

export interface WorkspaceItem {
  workspaceId: string;
  runtimeId: string;
  userId: string;
  executionProfile: string;
  relativePath: string;
  state: WorkspaceState;
  createdAtMilliseconds: number;
  updatedAtMilliseconds: number;
}

export interface Page<T> { items: T[]; page: number; pageSize: number; total: number }

export class ApiFailure extends Error {
  constructor(readonly status: number, readonly code: string, readonly retryAfterSeconds?: number) {
    super(code);
    this.name = "ApiFailure";
  }
}

const basePath = "/api/control-management/v1";
const identifier = /^[\p{L}\p{N}][\p{L}\p{N}_.:-]{0,190}$/u;
const runtimeStates = new Set<RuntimeState>(["provisioning", "ready", "stopping", "stopped", "failed"]);
const workspaceStates = new Set<WorkspaceState>(["active", "deleting"]);
const drivers = new Set<DriverKind>(["local_docker", "remote_docker", "kubernetes"]);

export class ControlClient {
  constructor(private readonly host: PraxisControlHost) {}

  async listRuntimes(query: PageQuery, signal?: AbortSignal): Promise<Page<RuntimeItem>> {
    const response = await this.request(`/runtimes?${queryString(query, "runtime")}`, signal);
    return parseRuntimePage(await responseJSON(response));
  }

  async listWorkspaces(query: PageQuery, signal?: AbortSignal): Promise<Page<WorkspaceItem>> {
    const response = await this.request(`/workspaces?${queryString(query, "workspace")}`, signal);
    return parseWorkspacePage(await responseJSON(response));
  }

  private request(path: string, signal?: AbortSignal): Promise<Response> {
    return this.host.request({
      audience: controlAudience,
      path: basePath + path,
      init: { method: "GET", headers: { Accept: "application/json" }, signal },
    });
  }
}

export function parseRuntimePage(value: unknown): Page<RuntimeItem> {
  const page = parsePage(value);
  return { ...page, items: page.items.map(parseRuntime) };
}

export function parseWorkspacePage(value: unknown): Page<WorkspaceItem> {
  const page = parsePage(value);
  return { ...page, items: page.items.map(parseWorkspace) };
}

function parsePage(value: unknown): Page<unknown> {
  if (!isRecord(value) || !exactKeys(value, ["items", "page", "page_size", "total"]) || !Array.isArray(value.items) || value.items.length > 100 ||
      !positiveInteger(value.page) || !positiveInteger(value.page_size) || value.page_size > 100 || !nonNegativeInteger(value.total) ||
      value.items.length > value.page_size || value.page > 100_000) invalidResponse();
  return { items: value.items, page: value.page, pageSize: value.page_size, total: value.total };
}

function parseRuntime(value: unknown): RuntimeItem {
  if (!isRecord(value)) invalidResponse();
  const required = ["runtime_id", "user_id", "execution_profile", "driver", "image_reference", "image_digest", "cpu_count", "memory_bytes", "volume_bytes", "pid_limit", "idle_timeout_ms", "read_only_root_fs", "security_profile_revision", "network_policy_revision", "fencing_revision", "state", "created_at_ms", "updated_at_ms"];
  const optional = ["node_id", "observed_at_ms"];
  if (!exactOptionalKeys(value, required, optional) || !validIdentifier(value.runtime_id) || !validIdentifier(value.user_id) || !validIdentifier(value.execution_profile) ||
      !drivers.has(value.driver as DriverKind) || !validText(value.image_reference, 512) || !validDigest(value.image_digest) ||
      !positiveInteger(value.cpu_count) || value.cpu_count > 64 || !positiveInteger(value.memory_bytes) || !positiveInteger(value.volume_bytes) ||
      !positiveInteger(value.pid_limit) || value.pid_limit > 32_768 || !positiveInteger(value.idle_timeout_ms) || typeof value.read_only_root_fs !== "boolean" ||
      !validIdentifier(value.security_profile_revision) || !validIdentifier(value.network_policy_revision) || !positiveInteger(value.fencing_revision) ||
      !runtimeStates.has(value.state as RuntimeState) || !validTimestamp(value.created_at_ms) || !validTimestamp(value.updated_at_ms) || value.updated_at_ms < value.created_at_ms ||
      ("observed_at_ms" in value && (!validTimestamp(value.observed_at_ms) || value.observed_at_ms < value.created_at_ms))) invalidResponse();
  const driver = value.driver as DriverKind;
  if (driver === "remote_docker" ? !validIdentifier(value.node_id) : "node_id" in value) invalidResponse();
  if (value.state === "ready" && !("observed_at_ms" in value)) invalidResponse();
  return {
    runtimeId: value.runtime_id as string, userId: value.user_id as string, executionProfile: value.execution_profile as string,
    driver, ...(typeof value.node_id === "string" ? { nodeId: value.node_id } : {}), imageReference: value.image_reference as string,
    imageDigest: value.image_digest as string, cpuCount: value.cpu_count as number, memoryBytes: value.memory_bytes as number,
    volumeBytes: value.volume_bytes as number, pidLimit: value.pid_limit as number, idleTimeoutMilliseconds: value.idle_timeout_ms as number,
    readOnlyRootFS: value.read_only_root_fs as boolean, securityProfileRevision: value.security_profile_revision as string,
    networkPolicyRevision: value.network_policy_revision as string, fencingRevision: value.fencing_revision as number,
    state: value.state as RuntimeState, ...(typeof value.observed_at_ms === "number" ? { observedAtMilliseconds: value.observed_at_ms } : {}),
    createdAtMilliseconds: value.created_at_ms as number, updatedAtMilliseconds: value.updated_at_ms as number,
  };
}

function parseWorkspace(value: unknown): WorkspaceItem {
  const keys = ["workspace_id", "runtime_id", "user_id", "execution_profile", "relative_path", "state", "created_at_ms", "updated_at_ms"];
  if (!isRecord(value) || !exactKeys(value, keys) || !validIdentifier(value.workspace_id) || !validIdentifier(value.runtime_id) ||
      !validIdentifier(value.user_id) || !validIdentifier(value.execution_profile) || value.relative_path !== `/workspaces/${value.workspace_id}` ||
      !workspaceStates.has(value.state as WorkspaceState) || !validTimestamp(value.created_at_ms) || !validTimestamp(value.updated_at_ms) || value.updated_at_ms < value.created_at_ms) invalidResponse();
  return {
    workspaceId: value.workspace_id, runtimeId: value.runtime_id, userId: value.user_id, executionProfile: value.execution_profile,
    relativePath: value.relative_path, state: value.state as WorkspaceState, createdAtMilliseconds: value.created_at_ms, updatedAtMilliseconds: value.updated_at_ms,
  } as WorkspaceItem;
}

function queryString(query: PageQuery, resource: "runtime" | "workspace"): string {
  if (!positiveInteger(query.page) || query.page > 100_000 || !positiveInteger(query.pageSize) || query.pageSize > 100 ||
      !["updated_at", "created_at", "state", "user_id"].includes(query.sort) || !["asc", "desc"].includes(query.direction)) throw new ApiFailure(400, "invalid_request");
  const values = new URLSearchParams({ page: String(query.page), page_size: String(query.pageSize), sort: query.sort, direction: query.direction });
  if (resource === "runtime" && query.runtimeId || resource === "workspace" && query.driver) throw new ApiFailure(400, "invalid_request");
  if (query.state) values.set("state", query.state);
  if (resource === "runtime" && query.driver) values.set("driver", query.driver);
  if (resource === "workspace" && query.runtimeId) { assertIdentifier(query.runtimeId); values.set("runtime_id", query.runtimeId); }
  if (query.userId) { assertIdentifier(query.userId); values.set("user_id", query.userId); }
  if (query.executionProfile) { assertIdentifier(query.executionProfile); values.set("execution_profile", query.executionProfile); }
  return values.toString();
}

async function responseJSON(response: Response): Promise<unknown> {
  if (!response.ok) throw await failureFrom(response);
  if (response.headers.get("Content-Type")?.split(";", 1)[0]?.trim().toLowerCase() !== "application/json") invalidResponse();
  const text = await readLimitedText(response, 256 * 1024);
  try { return JSON.parse(text) as unknown; } catch { invalidResponse(); }
}

async function failureFrom(response: Response): Promise<ApiFailure> {
  let code = "request_failed";
  try {
    const value = JSON.parse(await readLimitedText(response, 8 * 1024)) as unknown;
    if (isRecord(value) && exactKeys(value, ["error"]) && validErrorCode(value.error)) code = value.error;
  } catch { /* Dependency details intentionally collapse to a stable local failure. */ }
  const retryAfter = Number(response.headers.get("Retry-After"));
  return new ApiFailure(response.status, code, Number.isFinite(retryAfter) && retryAfter > 0 ? Math.min(retryAfter, 3600) : undefined);
}

async function readLimitedText(response: Response, limit: number): Promise<string> {
  const declared = Number(response.headers.get("Content-Length"));
  if (Number.isFinite(declared) && declared > limit) throw new ApiFailure(502, "response_too_large");
  if (!response.body) return "";
  const reader = response.body.getReader(); const decoder = new TextDecoder(); let size = 0; let result = "";
  for (;;) { const { done, value } = await reader.read(); if (done) break; size += value.byteLength; if (size > limit) { await reader.cancel(); throw new ApiFailure(502, "response_too_large"); } result += decoder.decode(value, { stream: true }); }
  return result + decoder.decode();
}

function assertIdentifier(value: string): void { if (!validIdentifier(value)) throw new ApiFailure(400, "invalid_request"); }
function validIdentifier(value: unknown): value is string { return typeof value === "string" && identifier.test(value); }
function validText(value: unknown, maximum: number): value is string { return typeof value === "string" && value.length > 0 && value.length <= maximum && !/[\u0000-\u001f\u007f]/.test(value); }
function validDigest(value: unknown): value is string { return typeof value === "string" && /^sha256:[0-9a-f]{64}$/.test(value); }
function validTimestamp(value: unknown): value is number { return nonNegativeInteger(value) && value >= 946684800000 && value <= 4102444800000; }
function positiveInteger(value: unknown): value is number { return typeof value === "number" && Number.isSafeInteger(value) && value > 0; }
function nonNegativeInteger(value: unknown): value is number { return typeof value === "number" && Number.isSafeInteger(value) && value >= 0; }
function validErrorCode(value: unknown): value is string { return typeof value === "string" && /^[a-z][a-z0-9_]{0,63}$/.test(value); }
function isRecord(value: unknown): value is Record<string, unknown> { return typeof value === "object" && value !== null && !Array.isArray(value); }
function exactKeys(value: Record<string, unknown>, expected: string[]): boolean { const actual = Object.keys(value).sort(); const sorted = [...expected].sort(); return actual.length === sorted.length && actual.every((key, index) => key === sorted[index]); }
function exactOptionalKeys(value: Record<string, unknown>, required: string[], optional: string[]): boolean { const keys = Object.keys(value); return required.every((key) => keys.includes(key)) && keys.every((key) => required.includes(key) || optional.includes(key)); }
function invalidResponse(): never { throw new ApiFailure(502, "invalid_response"); }
