package runtimecontrol

import (
	"errors"
	"testing"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

func TestSQLiteSnapshotCapabilitiesAreTenantBoundAndSingleUse(t *testing.T) {
	repository := newSQLiteRepository(t)
	now := time.Now().UTC()
	externalSnapshotID := "snapshot-shared-external-id"

	first := reserveReadyRemoteRuntime(t, repository, "tenant-a", "user-a", "runtime-a", "owner-a", "node-a")
	second := reserveReadyRemoteRuntime(t, repository, "tenant-b", "user-b", "runtime-b", "owner-b", "node-a")
	checkpoint := protocol.SafeCheckpoint{CheckpointID: "checkpoint-safe", CreatedAt: protocol.UnixMillis(now.Add(-time.Second).UnixMilli())}
	firstSnapshot, err := repository.RequestRemoteSnapshot(t.Context(), first, "request-a", externalSnapshotID, checkpoint, now)
	if err != nil {
		t.Fatal(err)
	}
	secondSnapshot, err := repository.RequestRemoteSnapshot(t.Context(), second, "request-b", externalSnapshotID, checkpoint, now)
	if err != nil {
		t.Fatal(err)
	}
	if firstSnapshot.SnapshotID != secondSnapshot.SnapshotID || firstSnapshot.NodeSnapshotID == secondSnapshot.NodeSnapshotID {
		t.Fatalf("tenant snapshot identities were not isolated: first=%+v second=%+v", firstSnapshot, secondSnapshot)
	}

	capability, err := repository.IssueSnapshotUpload(t.Context(), handlers.SnapshotDispatch{Snapshot: firstSnapshot, MaxBytes: 4096}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.BeginArtifactUpload(t.Context(), capability.UploadID, domain.ArtifactTokenDigest("wrong-token-value-that-is-long-enough"), now); err == nil {
		t.Fatal("wrong upload token was accepted")
	}
	claim, err := repository.BeginArtifactUpload(t.Context(), capability.UploadID, domain.ArtifactTokenDigest(capability.Token), now)
	if err != nil || claim.SnapshotID != firstSnapshot.NodeSnapshotID || claim.RuntimeID != first.RuntimeID || claim.NodeID != first.NodeID {
		t.Fatalf("unexpected upload claim: %+v err=%v", claim, err)
	}
	if _, err := repository.BeginArtifactUpload(t.Context(), capability.UploadID, domain.ArtifactTokenDigest(capability.Token), now); err == nil {
		t.Fatal("single-use upload token was accepted twice")
	}
}

func TestSQLiteFailedSnapshotRevokesOutstandingUpload(t *testing.T) {
	repository := newSQLiteRepository(t)
	now := time.Now().UTC()
	spec := reserveReadyRemoteRuntime(t, repository, "tenant-a", "user-a", "runtime-a", "owner-a", "node-a")
	checkpoint := protocol.SafeCheckpoint{CheckpointID: "checkpoint-safe", CreatedAt: protocol.UnixMillis(now.Add(-time.Second).UnixMilli())}
	snapshot, err := repository.RequestRemoteSnapshot(t.Context(), spec, "request-a", "snapshot-a", checkpoint, now)
	if err != nil {
		t.Fatal(err)
	}
	capability, err := repository.IssueSnapshotUpload(t.Context(), handlers.SnapshotDispatch{Snapshot: snapshot, MaxBytes: 4096}, now)
	if err != nil {
		t.Fatal(err)
	}
	observation := domain.SnapshotObservation{
		SnapshotID: snapshot.NodeSnapshotID, RuntimeID: snapshot.RuntimeID, OwnerKey: snapshot.OwnerKey, NodeID: snapshot.NodeID,
		FencingRevision: snapshot.FencingRevision, CheckpointID: snapshot.CheckpointID, CheckpointAt: snapshot.CheckpointCreated,
		State: domain.SnapshotFailed, ObservedAt: now.Add(time.Second),
	}
	if err := repository.ReconcileNodeSnapshots(t.Context(), snapshot.NodeID, []domain.SnapshotObservation{observation}, now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.BeginArtifactUpload(t.Context(), capability.UploadID, domain.ArtifactTokenDigest(capability.Token), now.Add(time.Second)); err == nil {
		t.Fatal("failed snapshot retained an active upload capability")
	}
	stored, found, err := repository.SnapshotByRequest(t.Context(), snapshot.TenantID, snapshot.RequestCommandID)
	if err != nil || !found || stored.State != domain.SnapshotFailed {
		t.Fatalf("failed snapshot state was not persisted: %+v found=%t err=%v", stored, found, err)
	}
}

func TestSQLiteReadySnapshotRequiresMatchingCompletedUpload(t *testing.T) {
	repository := newSQLiteRepository(t)
	now := time.Now().UTC()
	spec := reserveReadyRemoteRuntime(t, repository, "tenant-a", "user-a", "runtime-a", "owner-a", "node-a")
	checkpoint := protocol.SafeCheckpoint{CheckpointID: "checkpoint-safe", CreatedAt: protocol.UnixMillis(now.Add(-time.Second).UnixMilli())}
	snapshot, err := repository.RequestRemoteSnapshot(t.Context(), spec, "request-a", "snapshot-a", checkpoint, now)
	if err != nil {
		t.Fatal(err)
	}
	capability, err := repository.IssueSnapshotUpload(t.Context(), handlers.SnapshotDispatch{Snapshot: snapshot, MaxBytes: 4096}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.BeginArtifactUpload(t.Context(), capability.UploadID, domain.ArtifactTokenDigest(capability.Token), now); err != nil {
		t.Fatal(err)
	}
	digest := "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if err := repository.CompleteArtifactUpload(t.Context(), domain.ArtifactUploadResult{
		UploadID: capability.UploadID, ContentDigest: digest, SizeBytes: 1024, CompletedAt: now.Add(time.Second),
	}, capability.UploadID+".tar"); err != nil {
		t.Fatal(err)
	}
	observation := domain.SnapshotObservation{
		SnapshotID: snapshot.NodeSnapshotID, RuntimeID: snapshot.RuntimeID, OwnerKey: snapshot.OwnerKey, NodeID: snapshot.NodeID,
		FencingRevision: snapshot.FencingRevision, CheckpointID: snapshot.CheckpointID, CheckpointAt: snapshot.CheckpointCreated,
		State: domain.SnapshotReady, ArtifactUploadID: capability.UploadID,
		ContentDigest: "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", SizeBytes: 1024, ObservedAt: now.Add(2 * time.Second),
	}
	if err := repository.ReconcileNodeSnapshots(t.Context(), snapshot.NodeID, []domain.SnapshotObservation{observation}, now.Add(2*time.Second)); !errors.Is(err, domain.ErrObservationDrift) {
		t.Fatalf("mismatched digest returned %v", err)
	}
	observation.ContentDigest = digest
	if err := repository.ReconcileNodeSnapshots(t.Context(), snapshot.NodeID, []domain.SnapshotObservation{observation}, now.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
}

func reserveReadyRemoteRuntime(
	t *testing.T,
	repository *SQLRepository,
	tenantID string,
	userID string,
	runtimeID string,
	ownerKey string,
	nodeID string,
) domain.RuntimeSpec {
	t.Helper()
	spec := integrationSpec(tenantID, runtimeID, ownerKey)
	spec.Driver = domain.DriverRemoteDocker
	spec.NodeID = domain.NodeID(nodeID)
	reserved, err := repository.Reserve(t.Context(), domain.Owner{TenantID: tenantID, UserID: userID, ExecutionProfile: "standard"}, spec)
	if err != nil {
		t.Fatal(err)
	}
	result, err := repository.database.ExecContext(t.Context(),
		"UPDATE praxis_runtimes SET state = ?, observed_at_ms = ?, updated_at_ms = ? WHERE tenant_id = ? AND runtime_id = ?",
		string(domain.StateReady), time.Now().UTC().UnixMilli(), time.Now().UTC().UnixMilli(), tenantID, runtimeID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := result.RowsAffected(); err != nil || changed != 1 {
		t.Fatalf("runtime ready update changed=%d err=%v", changed, err)
	}
	return reserved
}
