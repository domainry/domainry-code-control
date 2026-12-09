import { flexRender, getCoreRowModel, useReactTable, type ColumnDef } from "@tanstack/react-table";
import { ChevronRight, RefreshCw, ShieldCheck } from "lucide-react";
import React, { useEffect, useMemo, useState } from "react";
import { ApiFailure, ControlClient, type DriverKind, type Page, type PageQuery, type RuntimeItem, type RuntimeState, type SortField, type WorkspaceItem, type WorkspaceState } from "./api";
import { Badge, Button, Dialog, Input, Select, SheetContent } from "./components/ui";
import type { PraxisControlHost } from "./contracts";
import { translator, type Translator } from "./i18n";

type ResourceTab = "runtimes" | "workspaces";
type LoadState<T> = { loading: boolean; value?: Page<T>; error?: ApiFailure; refreshedAt?: number };

const initialQuery: PageQuery = { page: 1, pageSize: 25, sort: "updated_at", direction: "desc" };

export function ControlResourcesPage({ host }: { host: PraxisControlHost }) {
  const t = useMemo(() => translator(host.locale), [host.locale]);
  const client = useMemo(() => new ControlClient(host), [host]);
  const [tab, setTab] = useState<ResourceTab>("runtimes");
  const [query, setQuery] = useState<PageQuery>(initialQuery);
  const [draft, setDraft] = useState({ state: "", driver: "", userId: "", executionProfile: "" });
  const [filterError, setFilterError] = useState(false);
  const [runtimeState, setRuntimeState] = useState<LoadState<RuntimeItem>>({ loading: true });
  const [workspaceState, setWorkspaceState] = useState<LoadState<WorkspaceItem>>({ loading: false });
  const [selectedRuntime, setSelectedRuntime] = useState<RuntimeItem>();
  const [selectedWorkspace, setSelectedWorkspace] = useState<WorkspaceItem>();
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    if (tab === "runtimes") {
      setRuntimeState((current) => ({ ...current, loading: true, error: undefined }));
      client.listRuntimes(query, controller.signal).then(
        (value) => setRuntimeState({ loading: false, value, refreshedAt: Date.now() }),
        (error: unknown) => { if (!controller.signal.aborted) setRuntimeState((current) => failureState(current, error)); },
      );
    } else {
      setWorkspaceState((current) => ({ ...current, loading: true, error: undefined }));
      client.listWorkspaces(query, controller.signal).then(
        (value) => setWorkspaceState({ loading: false, value, refreshedAt: Date.now() }),
        (error: unknown) => { if (!controller.signal.aborted) setWorkspaceState((current) => failureState(current, error)); },
      );
    }
    return () => controller.abort();
  }, [client, tab, query, attempt]);

  const activeState = tab === "runtimes" ? runtimeState : workspaceState;
  function switchTab(next: ResourceTab) {
    setTab(next); setQuery(initialQuery); setDraft({ state: "", driver: "", userId: "", executionProfile: "" }); setFilterError(false);
    setSelectedRuntime(undefined); setSelectedWorkspace(undefined);
  }
  function applyFilters(event: React.FormEvent) {
    event.preventDefault();
    const userId = draft.userId.trim(); const executionProfile = draft.executionProfile.trim();
    if (![userId, executionProfile].every((value) => value === "" || validFilterIdentifier(value))) { setFilterError(true); return; }
    setFilterError(false);
    setQuery((current) => ({
      ...current, page: 1,
      ...(draft.state ? { state: draft.state as RuntimeState | WorkspaceState } : { state: undefined }),
      ...(tab === "runtimes" && draft.driver ? { driver: draft.driver as DriverKind } : { driver: undefined }),
      ...(userId ? { userId } : { userId: undefined }),
      ...(executionProfile ? { executionProfile } : { executionProfile: undefined }),
    }));
  }
  function clearFilters() {
    setDraft({ state: "", driver: "", userId: "", executionProfile: "" });
    setFilterError(false);
    setQuery((current) => ({ ...current, page: 1, state: undefined, driver: undefined, userId: undefined, executionProfile: undefined }));
  }

  return <main className="pc-page">
    <header className="pc-page__header">
      <div><p className="pc-eyebrow">{t.text("eyebrow")}</p><h1>{t.text("title")}</h1><p>{t.text("description")}</p></div>
      <Button onClick={() => setAttempt((value) => value + 1)} disabled={activeState.loading}><RefreshCw aria-hidden="true" size={15} />{t.text("refresh")}</Button>
    </header>
    <section className="pc-boundary"><ShieldCheck aria-hidden="true" size={19} /><div><strong>{t.text("tenantBoundary")}</strong><span>{t.text("tenantBoundaryDescription")}</span></div></section>
    <div className="pc-tabs" role="tablist" aria-label={t.text("title")}> 
      <button role="tab" aria-selected={tab === "runtimes"} onClick={() => switchTab("runtimes")}>{t.text("runtimes")}</button>
      <button role="tab" aria-selected={tab === "workspaces"} onClick={() => switchTab("workspaces")}>{t.text("workspaces")}</button>
    </div>
    <section className="pc-workspace" role="tabpanel">
      <FilterToolbar tab={tab} query={query} draft={draft} setDraft={(value) => { setDraft(value); setFilterError(false); }} filterError={filterError} setQuery={setQuery} apply={applyFilters} clear={clearFilters} t={t} />
      {tab === "runtimes" ? <RuntimeTable state={runtimeState} query={query} t={t} retry={() => setAttempt((value) => value + 1)} select={setSelectedRuntime} /> :
        <WorkspaceTable state={workspaceState} query={query} t={t} retry={() => setAttempt((value) => value + 1)} select={setSelectedWorkspace} />}
      {tab === "runtimes" ? <Pagination state={runtimeState} query={query} setQuery={setQuery} t={t} /> : <Pagination state={workspaceState} query={query} setQuery={setQuery} t={t} />}
    </section>
    <RuntimeSheet value={selectedRuntime} client={client} t={t} close={() => setSelectedRuntime(undefined)} />
    <WorkspaceSheet value={selectedWorkspace} t={t} close={() => setSelectedWorkspace(undefined)} />
  </main>;
}

function FilterToolbar({ tab, query, draft, setDraft, filterError, setQuery, apply, clear, t }: {
  tab: ResourceTab; query: PageQuery; draft: { state: string; driver: string; userId: string; executionProfile: string };
  setDraft(value: { state: string; driver: string; userId: string; executionProfile: string }): void; filterError: boolean;
  setQuery(value: React.SetStateAction<PageQuery>): void; apply(event: React.FormEvent): void; clear(): void; t: Translator;
}) {
  const runtimeStates: RuntimeState[] = ["provisioning", "ready", "stopping", "stopped", "failed"];
  const workspaceStates: WorkspaceState[] = ["active", "deleting"];
  const update = (key: keyof typeof draft, value: string) => setDraft({ ...draft, [key]: value });
  return <form className="pc-toolbar" onSubmit={apply} aria-label={t.text(tab === "runtimes" ? "runtimeFilters" : "workspaceFilters")}>
    <div className="pc-filter-grid">
      <label><span>{t.text("state")}</span><Select value={draft.state} onChange={(event) => update("state", event.target.value)}><option value="">{t.text("allStates")}</option>{(tab === "runtimes" ? runtimeStates : workspaceStates).map((value) => <option key={value} value={value}>{t.text(value)}</option>)}</Select></label>
      {tab === "runtimes" ? <label><span>{t.text("driver")}</span><Select value={draft.driver} onChange={(event) => update("driver", event.target.value)}><option value="">{t.text("allDrivers")}</option>{(["local_docker", "remote_docker", "kubernetes"] as DriverKind[]).map((value) => <option key={value} value={value}>{t.text(value)}</option>)}</Select></label> : null}
      <label><span>{t.text("userId")}</span><Input value={draft.userId} aria-invalid={filterError || undefined} maxLength={191} onChange={(event) => update("userId", event.target.value)} placeholder={t.text("filterUserPlaceholder")} /></label>
      <label><span>{t.text("executionProfile")}</span><Input value={draft.executionProfile} aria-invalid={filterError || undefined} maxLength={191} onChange={(event) => update("executionProfile", event.target.value)} placeholder={t.text("filterProfilePlaceholder")} /></label>
    </div>
    <div className="pc-toolbar__controls">
      <label><span>{t.text("sortBy")}</span><Select value={query.sort} onChange={(event) => setQuery((current) => ({ ...current, page: 1, sort: event.target.value as SortField }))}><option value="updated_at">{t.text("updated")}</option><option value="created_at">{t.text("created")}</option><option value="state">{t.text("state")}</option><option value="user_id">{t.text("userId")}</option></Select></label>
      <label><span>{t.text("direction")}</span><Select value={query.direction} onChange={(event) => setQuery((current) => ({ ...current, page: 1, direction: event.target.value as "asc" | "desc" }))}><option value="desc">{t.text("descending")}</option><option value="asc">{t.text("ascending")}</option></Select></label>
      <div className="pc-toolbar__actions"><Button type="button" variant="ghost" onClick={clear}>{t.text("clearFilters")}</Button><Button type="submit" variant="primary">{t.text("applyFilters")}</Button></div>
    </div>
    {filterError ? <p className="pc-filter-error" role="alert">{t.text("invalidFilter")}</p> : null}
  </form>;
}

function RuntimeTable({ state, query, t, retry, select }: { state: LoadState<RuntimeItem>; query: PageQuery; t: Translator; retry(): void; select(value: RuntimeItem): void }) {
  const columns = useMemo<Array<ColumnDef<RuntimeItem>>>(() => [
    { id: "runtime", header: t.text("runtimeId"), cell: ({ row }) => <PrimaryCell primary={row.original.runtimeId} secondary={row.original.executionProfile} /> },
    { id: "user", header: t.text("userId"), cell: ({ row }) => <code>{row.original.userId}</code> },
    { id: "status", header: t.text("status"), cell: ({ row }) => <StateBadge value={row.original.state} t={t} /> },
    { id: "driver", header: t.text("driver"), cell: ({ row }) => t.text(row.original.driver) },
    { id: "resources", header: t.text("resources"), cell: ({ row }) => `${t.number(row.original.cpuCount)} ${t.text("cpu")} · ${t.bytes(row.original.memoryBytes)}` },
    { id: "updated", header: t.text("updated"), cell: ({ row }) => <time dateTime={new Date(row.original.updatedAtMilliseconds).toISOString()}>{t.dateTime(row.original.updatedAtMilliseconds)}</time> },
    { id: "open", header: t.text("details"), cell: ({ row }) => <Button variant="ghost" aria-label={t.text("openDetails", { id: row.original.runtimeId })} onClick={(event) => { event.stopPropagation(); select(row.original); }}><ChevronRight aria-hidden="true" size={17} /></Button> },
  ], [select, t]);
  return <ResourceTable data={state.value?.items ?? []} columns={columns} state={state} query={query} empty={t.text("emptyRuntimes")} loading={t.text("loadingRuntimes")} t={t} retry={retry} rowId={(value) => value.runtimeId} select={select} mobile={(value) => <><div><StateBadge value={value.state} t={t} /><strong>{value.runtimeId}</strong><ChevronRight aria-hidden="true" size={17} /></div><span>{value.userId} · {t.text(value.driver)}</span><small>{t.number(value.cpuCount)} {t.text("cpu")} · {t.bytes(value.memoryBytes)} · {t.dateTime(value.updatedAtMilliseconds)}</small></>} />;
}

function WorkspaceTable({ state, query, t, retry, select }: { state: LoadState<WorkspaceItem>; query: PageQuery; t: Translator; retry(): void; select(value: WorkspaceItem): void }) {
  const columns = useMemo<Array<ColumnDef<WorkspaceItem>>>(() => [
    { id: "workspace", header: t.text("workspaceId"), cell: ({ row }) => <PrimaryCell primary={row.original.workspaceId} secondary={row.original.executionProfile} /> },
    { id: "user", header: t.text("userId"), cell: ({ row }) => <code>{row.original.userId}</code> },
    { id: "runtime", header: t.text("runtime"), cell: ({ row }) => <code>{row.original.runtimeId}</code> },
    { id: "status", header: t.text("status"), cell: ({ row }) => <StateBadge value={row.original.state} t={t} /> },
    { id: "updated", header: t.text("updated"), cell: ({ row }) => <time dateTime={new Date(row.original.updatedAtMilliseconds).toISOString()}>{t.dateTime(row.original.updatedAtMilliseconds)}</time> },
    { id: "open", header: t.text("details"), cell: ({ row }) => <Button variant="ghost" aria-label={t.text("openDetails", { id: row.original.workspaceId })} onClick={(event) => { event.stopPropagation(); select(row.original); }}><ChevronRight aria-hidden="true" size={17} /></Button> },
  ], [select, t]);
  return <ResourceTable data={state.value?.items ?? []} columns={columns} state={state} query={query} empty={t.text("emptyWorkspaces")} loading={t.text("loadingWorkspaces")} t={t} retry={retry} rowId={(value) => value.workspaceId} select={select} mobile={(value) => <><div><StateBadge value={value.state} t={t} /><strong>{value.workspaceId}</strong><ChevronRight aria-hidden="true" size={17} /></div><span>{value.userId} · {value.runtimeId}</span><small>{value.executionProfile} · {t.dateTime(value.updatedAtMilliseconds)}</small></>} />;
}

function ResourceTable<T>({ data, columns, state, empty, loading, t, retry, rowId, select, mobile }: {
  data: T[]; columns: Array<ColumnDef<T>>; state: LoadState<T>; query: PageQuery; empty: string; loading: string; t: Translator; retry(): void;
  rowId(value: T): string; select(value: T): void; mobile(value: T): React.ReactNode;
}) {
  const table = useReactTable({ data, columns, getCoreRowModel: getCoreRowModel() });
  const blockingError = state.error && !state.value;
  return <div className="pc-table-region" aria-busy={state.loading}>
    {state.error && state.value ? <div className="pc-stale" role="status">{t.text("stale")} <button onClick={retry}>{t.text("retry")}</button></div> : null}
    <div className="pc-table-boundary"><table className="pc-table"><thead>{table.getHeaderGroups().map((group) => <tr key={group.id}>{group.headers.map((header) => <th key={header.id}>{flexRender(header.column.columnDef.header, header.getContext())}</th>)}</tr>)}</thead><tbody>
      {state.loading && !state.value ? <StateRow columns={columns.length} text={loading} /> : null}
      {blockingError ? <StateRow columns={columns.length} text={failureText(state.error, t)} action={state.error?.status === 403 ? undefined : t.text("retry")} onAction={retry} /> : null}
      {!state.loading && !state.error && data.length === 0 ? <StateRow columns={columns.length} text={empty} /> : null}
      {table.getRowModel().rows.map((row) => <tr key={rowId(row.original)} tabIndex={0} onClick={() => select(row.original)} onKeyDown={(event) => { if (event.key === "Enter" || event.key === " ") { event.preventDefault(); select(row.original); } }}>{row.getVisibleCells().map((cell) => <td key={cell.id}>{flexRender(cell.column.columnDef.cell, cell.getContext())}</td>)}</tr>)}
    </tbody></table></div>
    <div className="pc-mobile-list">{!state.loading && !blockingError && data.length === 0 ? <p className="pc-state">{empty}</p> : data.map((value) => <button key={rowId(value)} onClick={() => select(value)}>{mobile(value)}</button>)}</div>
  </div>;
}

function Pagination<T>({ state, query, setQuery, t }: { state: LoadState<T>; query: PageQuery; setQuery(value: React.SetStateAction<PageQuery>): void; t: Translator }) {
  const total = state.value?.total ?? 0; const pages = Math.max(1, Math.ceil(total / query.pageSize));
  const start = total === 0 ? 0 : (query.page - 1) * query.pageSize + 1; const end = Math.min(total, query.page * query.pageSize);
  return <footer className="pc-pagination"><span>{t.text("pageSummary", { start: t.number(start), end: t.number(end), total: t.number(total) })}</span><div className="pc-pagination__controls"><label><span>{t.text("rowsPerPage")}</span><Select value={query.pageSize} onChange={(event) => setQuery((current) => ({ ...current, page: 1, pageSize: Number(event.target.value) }))}><option value="25">25</option><option value="50">50</option><option value="100">100</option></Select></label><Button disabled={query.page <= 1 || state.loading} onClick={() => setQuery((current) => ({ ...current, page: current.page - 1 }))}>{t.text("previous")}</Button><span>{t.text("pageNumber", { page: query.page, pages })}</span><Button disabled={query.page >= pages || state.loading} onClick={() => setQuery((current) => ({ ...current, page: current.page + 1 }))}>{t.text("next")}</Button></div></footer>;
}

function RuntimeSheet({ value, client, t, close }: { value?: RuntimeItem; client: ControlClient; t: Translator; close(): void }) {
  return <Dialog open={Boolean(value)} onOpenChange={(open) => { if (!open) close(); }}>{value ? <SheetContent title={t.text("runtimeDetails")} description={t.text("runtimeDetailsDescription")} closeLabel={t.text("close")}>
    <DetailSection title={t.text("identity")} values={[[t.text("runtimeId"), value.runtimeId], [t.text("userId"), value.userId], [t.text("executionProfile"), value.executionProfile], [t.text("driver"), t.text(value.driver)], [t.text("nodeId"), value.nodeId ?? t.text("notApplicable")]]} />
    <DetailSection title={t.text("health")} values={[[t.text("status"), t.text(value.state)], [t.text("observed"), value.observedAtMilliseconds ? t.dateTime(value.observedAtMilliseconds) : t.text("notReported")], [t.text("created"), t.dateTime(value.createdAtMilliseconds)], [t.text("updated"), t.dateTime(value.updatedAtMilliseconds)]]} />
    <DetailSection title={t.text("launchFacts")} values={[[t.text("imageReference"), value.imageReference], [t.text("imageDigest"), value.imageDigest], [t.text("securityProfile"), value.securityProfileRevision], [t.text("networkPolicy"), value.networkPolicyRevision], [t.text("fencingRevision"), t.number(value.fencingRevision)], [t.text("readOnlyRoot"), t.text(value.readOnlyRootFS ? "yes" : "no")]]} />
    <DetailSection title={t.text("capacity")} values={[[t.text("cpu"), t.number(value.cpuCount)], [t.text("memory"), t.bytes(value.memoryBytes)], [t.text("volume"), t.bytes(value.volumeBytes)], [t.text("pidLimit"), t.number(value.pidLimit)], [t.text("idleTimeout"), t.duration(value.idleTimeoutMilliseconds)]]} />
    <RelatedWorkspaces runtime={value} client={client} t={t} />
  </SheetContent> : null}</Dialog>;
}

function RelatedWorkspaces({ runtime, client, t }: { runtime: RuntimeItem; client: ControlClient; t: Translator }) {
  const [state, setState] = useState<LoadState<WorkspaceItem>>({ loading: true });
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    setState((current) => ({ ...current, loading: true, error: undefined }));
    client.listWorkspaces({ page: 1, pageSize: 100, sort: "created_at", direction: "asc", runtimeId: runtime.runtimeId }, controller.signal).then(
      (value) => setState({ loading: false, value, refreshedAt: Date.now() }),
      (error: unknown) => { if (!controller.signal.aborted) setState((current) => failureState(current, error)); },
    );
    return () => controller.abort();
  }, [client, runtime.runtimeId, attempt]);
  return <section className="pc-detail-section pc-related">
    <div className="pc-related__heading"><h2>{t.text("relatedWorkspaces")}</h2>{state.value ? <span>{t.text("relatedSummary", { shown: t.number(state.value.items.length), total: t.number(state.value.total) })}</span> : null}</div>
    {state.loading && !state.value ? <p className="pc-related__state">{t.text("loadingWorkspaces")}</p> : null}
    {state.error && !state.value ? <p className="pc-related__state">{t.text("relatedWorkspacesFailed")} <button onClick={() => setAttempt((value) => value + 1)}>{t.text("retry")}</button></p> : null}
    {!state.loading && state.value?.items.length === 0 ? <p className="pc-related__state">{t.text("noRelatedWorkspaces")}</p> : null}
    <div className="pc-related__list">{state.value?.items.map((workspace) => <article key={workspace.workspaceId}><div><strong>{workspace.workspaceId}</strong><StateBadge value={workspace.state} t={t} /></div><span>{workspace.relativePath}</span></article>)}</div>
  </section>;
}

function WorkspaceSheet({ value, t, close }: { value?: WorkspaceItem; t: Translator; close(): void }) {
  return <Dialog open={Boolean(value)} onOpenChange={(open) => { if (!open) close(); }}>{value ? <SheetContent title={t.text("workspaceDetails")} description={t.text("workspaceDetailsDescription")} closeLabel={t.text("close")}>
    <DetailSection title={t.text("identity")} values={[[t.text("workspaceId"), value.workspaceId], [t.text("userId"), value.userId], [t.text("runtimeId"), value.runtimeId], [t.text("executionProfile"), value.executionProfile], [t.text("path"), value.relativePath]]} />
    <DetailSection title={t.text("health")} values={[[t.text("status"), t.text(value.state)], [t.text("created"), t.dateTime(value.createdAtMilliseconds)], [t.text("updated"), t.dateTime(value.updatedAtMilliseconds)]]} />
  </SheetContent> : null}</Dialog>;
}

function DetailSection({ title, values }: { title: string; values: Array<[string, string]> }) { return <section className="pc-detail-section"><h2>{title}</h2><dl>{values.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}</dl></section>; }
function PrimaryCell({ primary, secondary }: { primary: string; secondary: string }) { return <span className="pc-primary-cell"><strong>{primary}</strong><small>{secondary}</small></span>; }
function StateBadge({ value, t }: { value: RuntimeState | WorkspaceState; t: Translator }) { const tone = value === "ready" || value === "active" ? "success" : value === "failed" ? "danger" : value === "provisioning" || value === "stopping" || value === "deleting" ? "warning" : "neutral"; return <Badge tone={tone}>{t.text(value)}</Badge>; }
function StateRow({ columns, text, action, onAction }: { columns: number; text: string; action?: string; onAction?(): void }) { return <tr><td colSpan={columns}><div className="pc-state">{text}{action && onAction ? <button onClick={onAction}>{action}</button> : null}</div></td></tr>; }
function failureState<T>(current: LoadState<T>, error: unknown): LoadState<T> { const failure = error instanceof ApiFailure ? error : new ApiFailure(503, "request_failed"); return { ...current, value: failure.status === 401 || failure.status === 403 ? undefined : current.value, loading: false, error: failure }; }
function failureText(error: ApiFailure | undefined, t: Translator): string { if (error?.status === 403) return t.text("forbidden"); if (error?.status === 429) return t.text("rateLimited"); return t.text("loadFailed"); }
function validFilterIdentifier(value: string): boolean { return /^[\p{L}\p{N}][\p{L}\p{N}_.:-]{0,190}$/u.test(value); }
