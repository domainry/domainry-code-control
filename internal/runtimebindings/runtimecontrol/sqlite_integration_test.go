package runtimecontrol

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/domainry/praxis-control/internal/composition/databasehost"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
)

func TestSQLiteRuntimeAllocationIsOnePerTenantUserProfile(t *testing.T) {
	repository := newSQLiteRepository(t)
	ownerA := domain.Owner{TenantID: "tenant-a", UserID: "same-user", ExecutionProfile: "standard"}
	first, err := repository.Reserve(t.Context(), ownerA, integrationSpec("tenant-a", "runtime-a", "owner-a"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := repository.Reserve(t.Context(), ownerA, integrationSpec("tenant-a", "runtime-other", "owner-other"))
	if err != nil {
		t.Fatal(err)
	}
	if first.RuntimeID != second.RuntimeID || first.OwnerKey != second.OwnerKey || first.FencingRevision != second.FencingRevision {
		t.Fatalf("same owner allocated different runtimes first=%+v second=%+v", first, second)
	}

	ownerB := domain.Owner{TenantID: "tenant-b", UserID: "same-user", ExecutionProfile: "standard"}
	third, err := repository.Reserve(t.Context(), ownerB, integrationSpec("tenant-b", "runtime-b", "owner-b"))
	if err != nil {
		t.Fatal(err)
	}
	if third.RuntimeID == first.RuntimeID || third.OwnerKey == first.OwnerKey {
		t.Fatalf("cross-tenant owner reused runtime first=%+v third=%+v", first, third)
	}
}

func TestSQLiteRuntimeReconciliationFencesOnlyTheCurrentTenant(t *testing.T) {
	repository := newSQLiteRepository(t)
	ownerA := domain.Owner{TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard"}
	ownerB := domain.Owner{TenantID: "tenant-b", UserID: "user-a", ExecutionProfile: "standard"}
	firstA, _ := repository.Reserve(t.Context(), ownerA, integrationSpec("tenant-a", "runtime-a", "owner-a"))
	firstB, _ := repository.Reserve(t.Context(), ownerB, integrationSpec("tenant-b", "runtime-b", "owner-b"))

	changed := integrationSpec("tenant-a", "ignored-runtime", "ignored-owner")
	changed.Image.Digest = "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	secondA, err := repository.Reserve(t.Context(), ownerA, changed)
	if err != nil {
		t.Fatal(err)
	}
	if secondA.RuntimeID != firstA.RuntimeID || secondA.OwnerKey != firstA.OwnerKey || secondA.FencingRevision != firstA.FencingRevision+1 {
		t.Fatalf("tenant A was not fenced correctly first=%+v second=%+v", firstA, secondA)
	}
	secondB, err := repository.Reserve(t.Context(), ownerB, integrationSpec("tenant-b", "ignored-b", "ignored-owner-b"))
	if err != nil {
		t.Fatal(err)
	}
	if secondB != firstB {
		t.Fatalf("tenant B changed with tenant A: first=%+v second=%+v", firstB, secondB)
	}
}

func TestSQLiteObservationCannotCrossTenantOrFencingBoundary(t *testing.T) {
	repository := newSQLiteRepository(t)
	owner := domain.Owner{TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard"}
	spec, err := repository.Reserve(t.Context(), owner, integrationSpec("tenant-a", "runtime-a", "owner-a"))
	if err != nil {
		t.Fatal(err)
	}
	valid := integrationObservation(spec)
	if err := repository.RecordObservation(t.Context(), valid); err != nil {
		t.Fatal(err)
	}
	var podUID, volumeUID, serviceUID, networkPolicyUID string
	err = repository.database.QueryRowContext(t.Context(), "SELECT pod_uid, persistent_volume_claim_uid, service_uid, network_policy_uid FROM praxis_kubernetes_launch_receipts WHERE tenant_id = ? AND runtime_id = ?", spec.TenantID, string(spec.RuntimeID)).Scan(
		&podUID, &volumeUID, &serviceUID, &networkPolicyUID,
	)
	if err != nil || podUID != valid.KubernetesLaunchReceipt.PodUID || volumeUID != valid.KubernetesLaunchReceipt.PersistentVolumeClaimUID ||
		serviceUID != valid.KubernetesLaunchReceipt.ServiceUID || networkPolicyUID != valid.KubernetesLaunchReceipt.NetworkPolicyUID {
		t.Fatalf("Kubernetes Launch Receipt was not persisted exactly: pod=%q volume=%q service=%q network=%q err=%v", podUID, volumeUID, serviceUID, networkPolicyUID, err)
	}

	crossTenant := valid
	crossTenant.TenantID = "tenant-b"
	crossTenantReceipt := *valid.KubernetesLaunchReceipt
	crossTenantReceipt.TenantID = "tenant-b"
	crossTenant.KubernetesLaunchReceipt = &crossTenantReceipt
	if err := repository.RecordObservation(t.Context(), crossTenant); !errors.Is(err, domain.ErrObservationDrift) {
		t.Fatalf("cross-tenant observation returned %v", err)
	}
	stale := valid
	stale.FencingRevision++
	staleReceipt := *valid.KubernetesLaunchReceipt
	staleReceipt.FencingRevision++
	stale.KubernetesLaunchReceipt = &staleReceipt
	if err := repository.RecordObservation(t.Context(), stale); !errors.Is(err, domain.ErrObservationDrift) {
		t.Fatalf("stale observation returned %v", err)
	}
	wrongIdentity := spec.Identity()
	wrongIdentity.TenantID = "tenant-b"
	if err := repository.RecordProvisionFailure(t.Context(), wrongIdentity); !errors.Is(err, domain.ErrObservationDrift) {
		t.Fatalf("cross-tenant failure update returned %v", err)
	}
	if err := repository.RecordProvisionFailure(t.Context(), spec.Identity()); err != nil {
		t.Fatal(err)
	}
	var receiptCount int
	if err := repository.database.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM praxis_kubernetes_launch_receipts WHERE tenant_id = ? AND runtime_id = ?", spec.TenantID, string(spec.RuntimeID)).Scan(&receiptCount); err != nil || receiptCount != 0 {
		t.Fatalf("failed Runtime retained a stale Kubernetes Launch Receipt: count=%d err=%v", receiptCount, err)
	}
}

func TestSQLiteWorkspaceRemovalCannotDeleteRuntimeOrSiblingWorkspace(t *testing.T) {
	repository := newSQLiteRepository(t)
	owner := domain.Owner{TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard"}
	spec, err := repository.Reserve(t.Context(), owner, integrationSpec("tenant-a", "runtime-a", "owner-a"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	first, _ := newTestWorkspace("tenant-a", "workspace-a", spec.OwnerKey, now)
	second, _ := newTestWorkspace("tenant-a", "workspace-b", spec.OwnerKey, now.Add(time.Millisecond))
	if err := repository.CreateWorkspace(t.Context(), first); err != nil {
		t.Fatal(err)
	}
	if err := repository.CreateWorkspace(t.Context(), second); err != nil {
		t.Fatal(err)
	}

	if err := repository.RemoveWorkspace(t.Context(), "tenant-b", spec.OwnerKey, first.WorkspaceID); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("cross-tenant removal returned %v", err)
	}
	if err := repository.RemoveWorkspace(t.Context(), "tenant-a", spec.OwnerKey, first.WorkspaceID); err != nil {
		t.Fatal(err)
	}
	remaining, err := repository.ListWorkspaces(t.Context(), "tenant-a", spec.OwnerKey)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 1 || remaining[0].WorkspaceID != second.WorkspaceID {
		t.Fatalf("remaining workspaces=%+v", remaining)
	}
	reserved, err := repository.Reserve(t.Context(), owner, integrationSpec("tenant-a", "ignored", "ignored"))
	if err != nil || reserved.RuntimeID != spec.RuntimeID || reserved.OwnerKey != spec.OwnerKey {
		t.Fatalf("runtime changed after workspace deletion: %+v err=%v", reserved, err)
	}
}

func TestSQLiteManagementProjectionIsTenantBoundAndPaginated(t *testing.T) {
	repository := newSQLiteRepository(t)
	now := time.Now().UTC()
	first, err := repository.Reserve(t.Context(), domain.Owner{TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard"}, integrationSpec("tenant-a", "runtime-a", "owner-a"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := repository.Reserve(t.Context(), domain.Owner{TenantID: "tenant-a", UserID: "user-b", ExecutionProfile: "large"}, integrationSpec("tenant-a", "runtime-b", "owner-b"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Reserve(t.Context(), domain.Owner{TenantID: "tenant-b", UserID: "user-a", ExecutionProfile: "standard"}, integrationSpec("tenant-b", "runtime-other", "owner-other")); err != nil {
		t.Fatal(err)
	}
	workspaceA, _ := newTestWorkspace("tenant-a", "workspace-a", first.OwnerKey, now)
	workspaceB, _ := newTestWorkspace("tenant-a", "workspace-b", second.OwnerKey, now.Add(time.Millisecond))
	workspaceOther, _ := newTestWorkspace("tenant-b", "workspace-other", "owner-other", now)
	for _, workspace := range []domain.Workspace{workspaceA, workspaceB, workspaceOther} {
		if err := repository.CreateWorkspace(t.Context(), workspace); err != nil {
			t.Fatal(err)
		}
	}

	runtimes, err := repository.ListRuntimeManagement(t.Context(), handlers.RuntimeManagementQuery{
		TenantID: "tenant-a", Page: handlers.ManagementPage{Number: 1, Size: 1},
		Sort: handlers.ManagementSort{Field: "user_id", Direction: "asc"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if runtimes.Total != 2 || len(runtimes.Items) != 1 || runtimes.Items[0].UserID != "user-a" || runtimes.Items[0].RuntimeID != first.RuntimeID {
		t.Fatalf("unexpected runtime projection: %+v", runtimes)
	}
	secondPage, err := repository.ListRuntimeManagement(t.Context(), handlers.RuntimeManagementQuery{
		TenantID: "tenant-a", Page: handlers.ManagementPage{Number: 2, Size: 1},
		Sort: handlers.ManagementSort{Field: "user_id", Direction: "asc"},
	})
	if err != nil || len(secondPage.Items) != 1 || secondPage.Items[0].RuntimeID != second.RuntimeID {
		t.Fatalf("unexpected second runtime page: %+v err=%v", secondPage, err)
	}
	workspaces, err := repository.ListWorkspaceManagement(t.Context(), handlers.WorkspaceManagementQuery{
		TenantID: "tenant-a", Page: handlers.ManagementPage{Number: 1, Size: 10},
		Sort: handlers.ManagementSort{Field: "created_at", Direction: "asc"}, UserID: "user-b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if workspaces.Total != 1 || len(workspaces.Items) != 1 || workspaces.Items[0].WorkspaceID != workspaceB.WorkspaceID || workspaces.Items[0].RuntimeID != second.RuntimeID {
		t.Fatalf("unexpected workspace projection: %+v", workspaces)
	}
	byRuntime, err := repository.ListWorkspaceManagement(t.Context(), handlers.WorkspaceManagementQuery{
		TenantID: "tenant-a", RuntimeID: first.RuntimeID, Page: handlers.ManagementPage{Number: 1, Size: 10},
		Sort: handlers.ManagementSort{Field: "created_at", Direction: "asc"},
	})
	if err != nil || byRuntime.Total != 1 || len(byRuntime.Items) != 1 || byRuntime.Items[0].WorkspaceID != workspaceA.WorkspaceID {
		t.Fatalf("unexpected runtime-bound workspace projection: %+v err=%v", byRuntime, err)
	}
	crossTenantRuntime, err := repository.ListWorkspaceManagement(t.Context(), handlers.WorkspaceManagementQuery{
		TenantID: "tenant-b", RuntimeID: first.RuntimeID, Page: handlers.ManagementPage{Number: 1, Size: 10},
		Sort: handlers.ManagementSort{Field: "created_at", Direction: "asc"},
	})
	if err != nil || crossTenantRuntime.Total != 0 || len(crossTenantRuntime.Items) != 0 {
		t.Fatalf("runtime filter escaped tenant boundary: %+v err=%v", crossTenantRuntime, err)
	}
}

func TestSQLiteManagementRateLimitAndSecurityEventsAreDurable(t *testing.T) {
	repository := newSQLiteRepository(t)
	request := handlers.ManagementRateLimitRequest{
		TenantID: "tenant-a", UserID: "user-a", PolicyID: "control.runtime.list", Limit: 2, Window: time.Minute, Now: time.Now().UTC(),
	}
	for index := 0; index < 2; index++ {
		decision, err := repository.AllowManagementRequest(t.Context(), request)
		if err != nil || !decision.Allowed {
			t.Fatalf("request %d decision=%+v err=%v", index, decision, err)
		}
	}
	decision, err := repository.AllowManagementRequest(t.Context(), request)
	if err != nil || decision.Allowed || decision.RetryAfter <= 0 || decision.RetryAfter > time.Minute {
		t.Fatalf("limited decision=%+v err=%v", decision, err)
	}

	event := handlers.ManagementSecurityEvent{
		EventID: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", PolicyID: "control.runtime.list", Method: "GET",
		Reason: "tenant_wide_scope_required", TenantID: "tenant-a", UserID: "user-a", AuthorizationRevision: "revision-a",
		OriginDigest: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", OccurredAt: time.Now().UTC(),
	}
	if err := repository.RecordManagementSecurityEvent(t.Context(), event); err != nil {
		t.Fatal(err)
	}
	if err := repository.RecordManagementSecurityEvent(t.Context(), event); err != nil {
		t.Fatalf("idempotent security event insert failed: %v", err)
	}
	var count int
	if err := repository.database.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM praxis_control_management_security_events").Scan(&count); err != nil || count != 1 {
		t.Fatalf("security event count=%d err=%v", count, err)
	}
}

func TestSQLiteManagementRateLimitNeverExceedsLimitConcurrently(t *testing.T) {
	repository := newSQLiteRepository(t)
	request := handlers.ManagementRateLimitRequest{
		TenantID: "tenant-a", UserID: "user-a", PolicyID: "control.workspace.list", Limit: 10, Window: time.Minute, Now: time.Now().UTC(),
	}
	var allowed atomic.Int64
	var failures atomic.Int64
	var wait sync.WaitGroup
	for range 32 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			decision, err := repository.AllowManagementRequest(t.Context(), request)
			if err != nil {
				failures.Add(1)
				return
			}
			if decision.Allowed {
				allowed.Add(1)
			}
		}()
	}
	wait.Wait()
	if failures.Load() != 0 || allowed.Load() != request.Limit {
		t.Fatalf("allowed=%d failures=%d", allowed.Load(), failures.Load())
	}
}

func newSQLiteRepository(t *testing.T) *SQLRepository {
	t.Helper()
	host, err := databasehost.Open(t.Context(), databasehost.Config{Driver: "sqlite", SQLitePath: filepath.Join(t.TempDir(), "control.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = host.Close() })
	migrations, err := databasehost.NewMigrationCoordinator(host)
	if err != nil {
		t.Fatal(err)
	}
	repository, err := NewSQLRepository(host.Database(), host.Profile(), host.Renderer())
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.Prepare(t.Context(), migrations); err != nil {
		t.Fatal(err)
	}
	if err := repository.Prepare(t.Context(), migrations); err != nil {
		t.Fatalf("migration replay failed: %v", err)
	}
	return repository
}

func integrationSpec(tenantID, runtimeID, ownerKey string) domain.RuntimeSpec {
	return domain.RuntimeSpec{
		TenantID: tenantID, RuntimeID: domain.RuntimeID(runtimeID), OwnerKey: domain.OwnerKey(ownerKey), Driver: domain.DriverKubernetes,
		Image:                   domain.Image{Reference: "registry.example.com/praxis/code-runtime:3.0.0", Digest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		Resources:               domain.ResourceProfile{CPUCount: 4, MemoryBytes: 8 << 30, VolumeBytes: 100 << 30, PIDLimit: 2048, IdleTimeout: time.Hour, ReadOnlyRootFS: true},
		SecurityProfileRevision: "security-v1", NetworkPolicyRevision: "network-v1", FencingRevision: 1,
	}
}

func integrationObservation(spec domain.RuntimeSpec) domain.Observation {
	observedAt := time.Now().UTC()
	value := domain.Observation{
		TenantID: spec.TenantID, RuntimeID: spec.RuntimeID, OwnerKey: spec.OwnerKey, Driver: spec.Driver, NodeID: spec.NodeID,
		ImageDigest: spec.Image.Digest, SecurityProfileRevision: spec.SecurityProfileRevision, NetworkPolicyRevision: spec.NetworkPolicyRevision,
		FencingRevision: spec.FencingRevision, State: domain.StateReady, Endpoint: "https://runtime.internal", ObservedAt: observedAt,
	}
	value.KubernetesLaunchReceipt = &domain.KubernetesLaunchReceipt{
		TenantID: spec.TenantID, RuntimeID: spec.RuntimeID, OwnerKey: spec.OwnerKey, ImageDigest: spec.Image.Digest,
		SecurityProfileRevision: spec.SecurityProfileRevision, NetworkPolicyRevision: spec.NetworkPolicyRevision, FencingRevision: spec.FencingRevision,
		PodUID: "pod-" + spec.TenantID + "-" + string(spec.RuntimeID), PersistentVolumeClaimUID: "pvc-" + spec.TenantID + "-" + string(spec.OwnerKey),
		ServiceUID: "service-" + spec.TenantID + "-" + string(spec.RuntimeID), NetworkPolicyUID: "network-" + spec.TenantID + "-" + string(spec.RuntimeID),
		LaunchedAt: observedAt.Add(-time.Second), ObservedAt: observedAt,
	}
	return value
}
