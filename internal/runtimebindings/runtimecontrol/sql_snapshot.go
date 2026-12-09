package runtimecontrol

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

const artifactUploadLifetime = 2 * time.Minute

var (
	_ handlers.SnapshotRepository         = (*SQLRepository)(nil)
	_ handlers.NodeSnapshotCapabilities   = (*SQLRepository)(nil)
	_ handlers.ArtifactUploadCapabilities = (*SQLRepository)(nil)
)

func (repository *SQLRepository) SnapshotByRequest(
	ctx context.Context,
	tenantID string,
	requestCommandID string,
) (domain.RuntimeSnapshot, bool, error) {
	if repository == nil || ctx == nil || tenantID == "" || requestCommandID == "" {
		return domain.RuntimeSnapshot{}, false, domain.ErrInvalid
	}
	return snapshotByRequest(ctx, repository.database, repository.renderer, tenantID, requestCommandID)
}

func (repository *SQLRepository) RuntimeSnapshotTarget(
	ctx context.Context,
	tenantID string,
	runtimeID domain.RuntimeID,
) (domain.RuntimeSpec, domain.RuntimeState, error) {
	if repository == nil || ctx == nil || tenantID == "" || runtimeID.Validate() != nil {
		return domain.RuntimeSpec{}, "", domain.ErrInvalid
	}
	projections := make([]query.Projection, 0, len(runtimeColumns)+2)
	for _, column := range runtimeColumns {
		projections = append(projections, qualified("r", column))
	}
	projections = append(projections, qualified("o", "user_id"), qualified("o", "execution_profile"))
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, runtimeTable).Alias("r").Projections(projections...).
		Join(ownerRuntimeJoin("r", "o")).Where(query.And(
		query.EqualValue(query.QualifiedColumn("r", "tenant_id"), tenantID),
		query.EqualValue(query.QualifiedColumn("r", "runtime_id"), string(runtimeID)),
	)).Build()
	if err != nil {
		return domain.RuntimeSpec{}, "", err
	}
	item, err := scanRuntimeReconciliation(repository.database.QueryRowContext(ctx, statement, arguments...))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RuntimeSpec{}, "", handlers.ErrRuntimeNotFound
	}
	if err != nil || item.Spec.TenantID != tenantID || item.Spec.RuntimeID != runtimeID {
		return domain.RuntimeSpec{}, "", domain.ErrObservationDrift
	}
	return item.Spec, item.State, nil
}

func (repository *SQLRepository) RequestRemoteSnapshot(
	ctx context.Context,
	spec domain.RuntimeSpec,
	requestCommandID string,
	snapshotID string,
	checkpoint protocol.SafeCheckpoint,
	now time.Time,
) (returned domain.RuntimeSnapshot, returnedErr error) {
	if repository == nil || ctx == nil || spec.Validate() != nil || spec.Driver != domain.DriverRemoteDocker ||
		requestCommandID == "" || snapshotID == "" || checkpoint.CheckpointID == "" || checkpoint.CreatedAt <= 0 || now.IsZero() {
		return domain.RuntimeSnapshot{}, domain.ErrInvalid
	}
	transaction, err := repository.profile.BeginWrite(ctx, repository.database)
	if err != nil {
		return domain.RuntimeSnapshot{}, err
	}
	defer func() {
		if returnedErr != nil {
			_ = transaction.Rollback(ctx)
		}
	}()
	if existing, found, err := snapshotByRequest(ctx, transaction, repository.renderer, spec.TenantID, requestCommandID); err != nil {
		return domain.RuntimeSnapshot{}, err
	} else if found {
		if existing.SnapshotID != snapshotID || existing.RuntimeID != spec.RuntimeID || existing.OwnerKey != spec.OwnerKey ||
			existing.NodeID != spec.NodeID || existing.FencingRevision != spec.FencingRevision || existing.CheckpointID != checkpoint.CheckpointID ||
			existing.CheckpointCreated.UnixMilli() != int64(checkpoint.CreatedAt) {
			return domain.RuntimeSnapshot{}, domain.ErrConflict
		}
		if err := transaction.Commit(ctx); err != nil {
			return domain.RuntimeSnapshot{}, err
		}
		return existing, nil
	}
	statement, arguments, err := query.NewUpdateBuilder(repository.renderer, runtimeTable).
		Set("state", string(domain.StateStopping)).Set("updated_at_ms", now.UTC().UnixMilli()).
		Where(query.And(
			query.Equal("tenant_id", spec.TenantID), query.Equal("runtime_id", string(spec.RuntimeID)),
			query.Equal("owner_key", string(spec.OwnerKey)), query.Equal("node_id", string(spec.NodeID)),
			query.Equal("driver", string(domain.DriverRemoteDocker)), query.Equal("fencing_revision", int64(spec.FencingRevision)),
			query.Equal("state", string(domain.StateReady)),
		)).Build()
	if err != nil {
		return domain.RuntimeSnapshot{}, err
	}
	result, err := transaction.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return domain.RuntimeSnapshot{}, err
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		return domain.RuntimeSnapshot{}, domain.ErrConflict
	}
	nodeCommandID, err := newCommandID()
	if err != nil {
		return domain.RuntimeSnapshot{}, err
	}
	nodeSnapshotID, err := newSnapshotID()
	if err != nil {
		return domain.RuntimeSnapshot{}, err
	}
	returned = domain.RuntimeSnapshot{
		TenantID: spec.TenantID, RequestCommandID: requestCommandID, NodeCommandID: nodeCommandID, SnapshotID: snapshotID, NodeSnapshotID: nodeSnapshotID,
		RuntimeID: spec.RuntimeID, OwnerKey: spec.OwnerKey, NodeID: spec.NodeID, FencingRevision: spec.FencingRevision,
		CheckpointID: checkpoint.CheckpointID, CheckpointCreated: time.UnixMilli(int64(checkpoint.CreatedAt)).UTC(),
		State: domain.SnapshotRequested, CreatedAt: now.UTC(), UpdatedAt: now.UTC(),
	}
	if returned.Validate() != nil {
		return domain.RuntimeSnapshot{}, domain.ErrInvalid
	}
	statement, arguments, err = query.NewInsertBuilder(repository.renderer, snapshotTable).Columns(
		"tenant_id", "snapshot_id", "node_snapshot_id", "request_command_id", "node_command_id", "runtime_id", "owner_key", "node_id", "fencing_revision",
		"checkpoint_id", "checkpoint_created_at_ms", "state", "artifact_upload_id", "content_digest", "size_bytes",
		"created_at_ms", "updated_at_ms", "command_delivered_at_ms",
	).Values(
		returned.TenantID, returned.SnapshotID, returned.NodeSnapshotID, returned.RequestCommandID, returned.NodeCommandID, string(returned.RuntimeID), string(returned.OwnerKey),
		string(returned.NodeID), int64(returned.FencingRevision), returned.CheckpointID, returned.CheckpointCreated.UnixMilli(), string(returned.State), "", "", int64(0),
		returned.CreatedAt.UnixMilli(), returned.UpdatedAt.UnixMilli(), int64(0),
	).Build()
	if err != nil {
		return domain.RuntimeSnapshot{}, err
	}
	if _, err := transaction.ExecContext(ctx, statement, arguments...); err != nil {
		return domain.RuntimeSnapshot{}, err
	}
	statement, arguments, err = query.NewDeleteBuilder(repository.renderer, commandTable).Where(query.And(
		query.Equal("tenant_id", spec.TenantID), query.Equal("runtime_id", string(spec.RuntimeID)),
		query.Equal("owner_key", string(spec.OwnerKey)), query.Equal("fencing_revision", int64(spec.FencingRevision)),
		query.Equal("command_type", string(domain.CommandStop)),
		query.Or(query.Equal("status", string(domain.CommandCompleted)), query.Equal("status", string(domain.CommandFailed))),
	)).Build()
	if err != nil {
		return domain.RuntimeSnapshot{}, err
	}
	if _, err := transaction.ExecContext(ctx, statement, arguments...); err != nil {
		return domain.RuntimeSnapshot{}, err
	}
	if err := enqueueRuntimeCommand(ctx, transaction, repository.renderer, spec, domain.CommandStop, "snapshot", true, 3, now.UTC().UnixMilli()); err != nil {
		return domain.RuntimeSnapshot{}, err
	}
	if err := transaction.Commit(ctx); err != nil {
		return domain.RuntimeSnapshot{}, err
	}
	return returned, nil
}

func (repository *SQLRepository) ListNodeSnapshotCommands(
	ctx context.Context,
	nodeID domain.NodeID,
	limit uint16,
) ([]handlers.SnapshotDispatch, error) {
	if repository == nil || ctx == nil || nodeID.Validate() != nil || limit == 0 || limit > 128 {
		return nil, domain.ErrInvalid
	}
	columns := []string{
		"tenant_id", "snapshot_id", "node_snapshot_id", "request_command_id", "node_command_id", "runtime_id", "owner_key", "node_id", "fencing_revision",
		"checkpoint_id", "checkpoint_created_at_ms", "state", "artifact_upload_id", "content_digest", "size_bytes",
		"created_at_ms", "updated_at_ms", "command_delivered_at_ms",
	}
	projections := make([]query.Projection, 0, len(columns))
	for _, column := range columns {
		projections = append(projections, qualified("s", column))
	}
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, snapshotTable).Alias("s").Projections(projections...).Join(query.InnerJoin(runtimeTable, "r", query.And(
		query.EqualExpressions(query.QualifiedColumn("s", "tenant_id"), query.QualifiedColumn("r", "tenant_id")),
		query.EqualExpressions(query.QualifiedColumn("s", "runtime_id"), query.QualifiedColumn("r", "runtime_id")),
		query.EqualExpressions(query.QualifiedColumn("s", "owner_key"), query.QualifiedColumn("r", "owner_key")),
		query.EqualExpressions(query.QualifiedColumn("s", "fencing_revision"), query.QualifiedColumn("r", "fencing_revision")),
	))).Where(query.And(
		query.EqualValue(query.QualifiedColumn("s", "node_id"), string(nodeID)),
		query.EqualValue(query.QualifiedColumn("s", "state"), string(domain.SnapshotRequested)),
		query.EqualValue(query.QualifiedColumn("r", "state"), string(domain.StateStopped)),
	)).OrderBy(
		query.AscendingExpression(query.QualifiedColumn("s", "created_at_ms")),
		query.AscendingExpression(query.QualifiedColumn("s", "snapshot_id")),
	).Limit(int(limit)).Build()
	if err != nil {
		return nil, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make([]domain.RuntimeSnapshot, 0, limit)
	for rows.Next() {
		value, err := scanRuntimeSnapshot(rows)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	items := make([]handlers.SnapshotDispatch, 0, len(values))
	for _, value := range values {
		var maxBytes int64
		lookup, lookupArguments, err := query.NewSelectBuilder(repository.renderer, runtimeTable).Columns("volume_bytes").Where(query.And(
			query.Equal("tenant_id", value.TenantID), query.Equal("runtime_id", string(value.RuntimeID)),
			query.Equal("owner_key", string(value.OwnerKey)), query.Equal("fencing_revision", int64(value.FencingRevision)),
		)).Build()
		if err != nil {
			return nil, err
		}
		if err := repository.database.QueryRowContext(ctx, lookup, lookupArguments...).Scan(&maxBytes); err != nil || maxBytes <= 0 {
			return nil, domain.ErrObservationDrift
		}
		item := handlers.SnapshotDispatch{Snapshot: value, MaxBytes: uint64(maxBytes)}
		if item.Validate() != nil {
			return nil, domain.ErrObservationDrift
		}
		items = append(items, item)
	}
	return items, nil
}

func (repository *SQLRepository) IssueSnapshotUpload(
	ctx context.Context,
	dispatch handlers.SnapshotDispatch,
	now time.Time,
) (domain.ArtifactUploadCapability, error) {
	if repository == nil || ctx == nil || dispatch.Validate() != nil || now.IsZero() || dispatch.MaxBytes > math.MaxInt64 {
		return domain.ArtifactUploadCapability{}, domain.ErrInvalid
	}
	uploadID, token, err := newUploadCredential()
	if err != nil {
		return domain.ArtifactUploadCapability{}, err
	}
	capability := domain.ArtifactUploadCapability{
		UploadID: uploadID, Token: token, SnapshotID: dispatch.Snapshot.NodeSnapshotID, RuntimeID: dispatch.Snapshot.RuntimeID,
		NodeID: dispatch.Snapshot.NodeID, MaxBytes: dispatch.MaxBytes, ExpiresAt: now.UTC().Add(artifactUploadLifetime),
	}
	if capability.Validate() != nil {
		return domain.ArtifactUploadCapability{}, domain.ErrInvalid
	}
	transaction, err := repository.profile.BeginWrite(ctx, repository.database)
	if err != nil {
		return domain.ArtifactUploadCapability{}, err
	}
	defer transaction.Rollback(ctx)
	statement, arguments, err := query.NewUpdateBuilder(repository.renderer, artifactUploadTable).
		Set("status", "failed").Where(query.And(
		query.Equal("tenant_id", dispatch.Snapshot.TenantID), query.Equal("node_snapshot_id", dispatch.Snapshot.NodeSnapshotID),
		query.Or(query.Equal("status", "issued"), query.Equal("status", "uploading")),
	)).Build()
	if err != nil {
		return domain.ArtifactUploadCapability{}, err
	}
	if _, err := transaction.ExecContext(ctx, statement, arguments...); err != nil {
		return domain.ArtifactUploadCapability{}, err
	}
	statement, arguments, err = query.NewInsertBuilder(repository.renderer, artifactUploadTable).Columns(
		"upload_id", "token_digest", "tenant_id", "node_snapshot_id", "runtime_id", "node_id", "purpose", "status", "max_bytes", "expires_at_ms",
		"object_path", "content_digest", "size_bytes", "created_at_ms", "completed_at_ms",
	).Values(
		capability.UploadID, domain.ArtifactTokenDigest(capability.Token), dispatch.Snapshot.TenantID, dispatch.Snapshot.NodeSnapshotID,
		string(dispatch.Snapshot.RuntimeID), string(dispatch.Snapshot.NodeID), "runtime_snapshot", "issued", int64(capability.MaxBytes),
		capability.ExpiresAt.UnixMilli(), "", "", int64(0), now.UTC().UnixMilli(), int64(0),
	).Build()
	if err != nil {
		return domain.ArtifactUploadCapability{}, err
	}
	if _, err := transaction.ExecContext(ctx, statement, arguments...); err != nil {
		return domain.ArtifactUploadCapability{}, err
	}
	if err := transaction.Commit(ctx); err != nil {
		return domain.ArtifactUploadCapability{}, err
	}
	return capability, nil
}

func (repository *SQLRepository) MarkNodeSnapshotCommandsDelivered(
	ctx context.Context,
	nodeID domain.NodeID,
	commandIDs []string,
	now time.Time,
) error {
	if repository == nil || ctx == nil || nodeID.Validate() != nil || len(commandIDs) > 128 || now.IsZero() {
		return domain.ErrInvalid
	}
	for _, commandID := range commandIDs {
		statement, arguments, err := query.NewUpdateBuilder(repository.renderer, snapshotTable).
			Set("command_delivered_at_ms", now.UTC().UnixMilli()).Set("updated_at_ms", now.UTC().UnixMilli()).Where(query.And(
			query.Equal("node_id", string(nodeID)), query.Equal("node_command_id", commandID), query.Equal("state", string(domain.SnapshotRequested)),
		)).Build()
		if err != nil {
			return err
		}
		if _, err := repository.database.ExecContext(ctx, statement, arguments...); err != nil {
			return err
		}
	}
	return nil
}

func (repository *SQLRepository) ReconcileNodeSnapshots(
	ctx context.Context,
	nodeID domain.NodeID,
	observations []domain.SnapshotObservation,
	now time.Time,
) error {
	if repository == nil || ctx == nil || nodeID.Validate() != nil || len(observations) > 4096 || now.IsZero() {
		return domain.ErrInvalid
	}
	for _, observation := range observations {
		if observation.Validate() != nil || observation.NodeID != nodeID {
			return domain.ErrObservationDrift
		}
		stored, found, err := snapshotByObservation(ctx, repository.database, repository.renderer, observation)
		if err != nil || !found || stored.TenantID == "" || stored.RuntimeID != observation.RuntimeID || stored.OwnerKey != observation.OwnerKey ||
			stored.NodeID != nodeID || stored.FencingRevision != observation.FencingRevision || stored.CheckpointID != observation.CheckpointID ||
			stored.CheckpointCreated.UnixMilli() != observation.CheckpointAt.UnixMilli() {
			return domain.ErrObservationDrift
		}
		if observation.State == domain.SnapshotFailed {
			if err := repository.updateSnapshotFailed(ctx, stored, now); err != nil {
				return err
			}
			continue
		}
		if observation.State != domain.SnapshotReady {
			return domain.ErrObservationDrift
		}
		var status, digest string
		var size int64
		statement, arguments, err := query.NewSelectBuilder(repository.renderer, artifactUploadTable).Columns("status", "content_digest", "size_bytes").Where(query.And(
			query.Equal("upload_id", observation.ArtifactUploadID), query.Equal("tenant_id", stored.TenantID),
			query.Equal("node_snapshot_id", stored.NodeSnapshotID), query.Equal("runtime_id", string(stored.RuntimeID)), query.Equal("node_id", string(nodeID)),
		)).Build()
		if err != nil {
			return err
		}
		if err := repository.database.QueryRowContext(ctx, statement, arguments...).Scan(&status, &digest, &size); err != nil ||
			status != "completed" || size <= 0 || digest != observation.ContentDigest || uint64(size) != observation.SizeBytes {
			return domain.ErrObservationDrift
		}
		statement, arguments, err = query.NewUpdateBuilder(repository.renderer, snapshotTable).
			Set("state", string(domain.SnapshotReady)).Set("artifact_upload_id", observation.ArtifactUploadID).
			Set("content_digest", observation.ContentDigest).Set("size_bytes", size).Set("updated_at_ms", now.UTC().UnixMilli()).
			Where(query.And(
				query.Equal("tenant_id", stored.TenantID), query.Equal("snapshot_id", stored.SnapshotID), query.Equal("state", string(domain.SnapshotRequested)),
			)).Build()
		if err != nil {
			return err
		}
		if _, err := repository.database.ExecContext(ctx, statement, arguments...); err != nil {
			return err
		}
	}
	return nil
}

func (repository *SQLRepository) BeginArtifactUpload(
	ctx context.Context,
	uploadID string,
	tokenDigest string,
	now time.Time,
) (domain.ArtifactUploadClaim, error) {
	if repository == nil || ctx == nil || uploadID == "" || len(tokenDigest) != 64 || now.IsZero() {
		return domain.ArtifactUploadClaim{}, domain.ErrInvalid
	}
	transaction, err := repository.profile.BeginWrite(ctx, repository.database)
	if err != nil {
		return domain.ArtifactUploadClaim{}, err
	}
	defer transaction.Rollback(ctx)
	var storedDigest, snapshotID, runtimeID, nodeID, purpose, status string
	var maxBytes, expiresAt int64
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, artifactUploadTable).Columns(
		"token_digest", "node_snapshot_id", "runtime_id", "node_id", "purpose", "status", "max_bytes", "expires_at_ms",
	).Where(query.Equal("upload_id", uploadID)).Build()
	if err != nil {
		return domain.ArtifactUploadClaim{}, err
	}
	if err := transaction.QueryRowContext(ctx, statement, arguments...).Scan(
		&storedDigest, &snapshotID, &runtimeID, &nodeID, &purpose, &status, &maxBytes, &expiresAt,
	); err != nil {
		return domain.ArtifactUploadClaim{}, domain.ErrNotFound
	}
	if subtle.ConstantTimeCompare([]byte(storedDigest), []byte(tokenDigest)) != 1 || purpose != "runtime_snapshot" || status != "issued" ||
		maxBytes <= 0 || expiresAt <= now.UTC().UnixMilli() {
		return domain.ArtifactUploadClaim{}, domain.ErrConflict
	}
	statement, arguments, err = query.NewUpdateBuilder(repository.renderer, artifactUploadTable).Set("status", "uploading").Where(query.And(
		query.Equal("upload_id", uploadID), query.Equal("status", "issued"), query.Equal("token_digest", storedDigest),
	)).Build()
	if err != nil {
		return domain.ArtifactUploadClaim{}, err
	}
	result, err := transaction.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return domain.ArtifactUploadClaim{}, err
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		return domain.ArtifactUploadClaim{}, domain.ErrConflict
	}
	claim := domain.ArtifactUploadClaim{
		UploadID: uploadID, SnapshotID: snapshotID, RuntimeID: domain.RuntimeID(runtimeID), NodeID: domain.NodeID(nodeID),
		MaxBytes: uint64(maxBytes), ExpiresAt: time.UnixMilli(expiresAt).UTC(),
	}
	if claim.Validate() != nil {
		return domain.ArtifactUploadClaim{}, domain.ErrObservationDrift
	}
	if err := transaction.Commit(ctx); err != nil {
		return domain.ArtifactUploadClaim{}, err
	}
	return claim, nil
}

func (repository *SQLRepository) CompleteArtifactUpload(ctx context.Context, result domain.ArtifactUploadResult, objectPath string) error {
	if repository == nil || ctx == nil || result.Validate() != nil || objectPath == "" || len(objectPath) > 512 ||
		strings.Contains(objectPath, "..") || strings.HasPrefix(objectPath, "/") || result.SizeBytes > math.MaxInt64 {
		return domain.ErrInvalid
	}
	statement, arguments, err := query.NewUpdateBuilder(repository.renderer, artifactUploadTable).
		Set("status", "completed").Set("object_path", objectPath).Set("content_digest", result.ContentDigest).
		Set("size_bytes", int64(result.SizeBytes)).Set("completed_at_ms", result.CompletedAt.UTC().UnixMilli()).
		Where(query.And(query.Equal("upload_id", result.UploadID), query.Equal("status", "uploading"))).Build()
	if err != nil {
		return err
	}
	resultValue, err := repository.database.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return err
	}
	changed, err := resultValue.RowsAffected()
	if err != nil || changed != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (repository *SQLRepository) FailArtifactUpload(ctx context.Context, uploadID string, now time.Time) error {
	if repository == nil || ctx == nil || uploadID == "" || now.IsZero() {
		return domain.ErrInvalid
	}
	statement, arguments, err := query.NewUpdateBuilder(repository.renderer, artifactUploadTable).Set("status", "failed").Where(query.And(
		query.Equal("upload_id", uploadID), query.Equal("status", "uploading"),
	)).Build()
	if err != nil {
		return err
	}
	_, err = repository.database.ExecContext(ctx, statement, arguments...)
	return err
}

func snapshotByRequest(
	ctx context.Context,
	executor interface {
		QueryRowContext(context.Context, string, ...any) *sql.Row
	},
	renderer query.Renderer,
	tenantID string,
	requestCommandID string,
) (domain.RuntimeSnapshot, bool, error) {
	statement, arguments, err := query.NewSelectBuilder(renderer, snapshotTable).Columns(
		"tenant_id", "snapshot_id", "node_snapshot_id", "request_command_id", "node_command_id", "runtime_id", "owner_key", "node_id", "fencing_revision",
		"checkpoint_id", "checkpoint_created_at_ms", "state", "artifact_upload_id", "content_digest", "size_bytes",
		"created_at_ms", "updated_at_ms", "command_delivered_at_ms",
	).Where(query.And(query.Equal("tenant_id", tenantID), query.Equal("request_command_id", requestCommandID))).Build()
	if err != nil {
		return domain.RuntimeSnapshot{}, false, err
	}
	value, err := scanRuntimeSnapshot(executor.QueryRowContext(ctx, statement, arguments...))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RuntimeSnapshot{}, false, nil
	}
	return value, err == nil, err
}

func snapshotByObservation(
	ctx context.Context,
	executor interface {
		QueryRowContext(context.Context, string, ...any) *sql.Row
	},
	renderer query.Renderer,
	observation domain.SnapshotObservation,
) (domain.RuntimeSnapshot, bool, error) {
	statement, arguments, err := query.NewSelectBuilder(renderer, snapshotTable).Columns(
		"tenant_id", "snapshot_id", "node_snapshot_id", "request_command_id", "node_command_id", "runtime_id", "owner_key", "node_id", "fencing_revision",
		"checkpoint_id", "checkpoint_created_at_ms", "state", "artifact_upload_id", "content_digest", "size_bytes",
		"created_at_ms", "updated_at_ms", "command_delivered_at_ms",
	).Where(query.And(
		query.Equal("node_snapshot_id", observation.SnapshotID), query.Equal("runtime_id", string(observation.RuntimeID)),
		query.Equal("owner_key", string(observation.OwnerKey)), query.Equal("node_id", string(observation.NodeID)),
		query.Equal("fencing_revision", int64(observation.FencingRevision)),
	)).Build()
	if err != nil {
		return domain.RuntimeSnapshot{}, false, err
	}
	value, err := scanRuntimeSnapshot(executor.QueryRowContext(ctx, statement, arguments...))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RuntimeSnapshot{}, false, nil
	}
	return value, err == nil, err
}

func scanRuntimeSnapshot(row rowScanner) (domain.RuntimeSnapshot, error) {
	var value domain.RuntimeSnapshot
	var runtimeID, ownerKey, nodeID, state string
	var fencing, checkpointAt, size, createdAt, updatedAt, deliveredAt int64
	if err := row.Scan(
		&value.TenantID, &value.SnapshotID, &value.NodeSnapshotID, &value.RequestCommandID, &value.NodeCommandID, &runtimeID, &ownerKey, &nodeID, &fencing,
		&value.CheckpointID, &checkpointAt, &state, &value.ArtifactUploadID, &value.ContentDigest, &size, &createdAt, &updatedAt, &deliveredAt,
	); err != nil {
		return domain.RuntimeSnapshot{}, err
	}
	if fencing <= 0 || checkpointAt <= 0 || size < 0 || createdAt <= 0 || updatedAt <= 0 || deliveredAt < 0 {
		return domain.RuntimeSnapshot{}, domain.ErrObservationDrift
	}
	value.RuntimeID, value.OwnerKey, value.NodeID = domain.RuntimeID(runtimeID), domain.OwnerKey(ownerKey), domain.NodeID(nodeID)
	value.FencingRevision, value.CheckpointCreated, value.State = uint64(fencing), time.UnixMilli(checkpointAt).UTC(), domain.SnapshotState(state)
	value.SizeBytes, value.CreatedAt, value.UpdatedAt = uint64(size), time.UnixMilli(createdAt).UTC(), time.UnixMilli(updatedAt).UTC()
	if deliveredAt > 0 {
		value.CommandDeliveredAt = time.UnixMilli(deliveredAt).UTC()
	}
	if value.Validate() != nil {
		return domain.RuntimeSnapshot{}, domain.ErrObservationDrift
	}
	return value, nil
}

func (repository *SQLRepository) updateSnapshotFailed(ctx context.Context, stored domain.RuntimeSnapshot, now time.Time) error {
	transaction, err := repository.profile.BeginWrite(ctx, repository.database)
	if err != nil {
		return err
	}
	defer transaction.Rollback(ctx)
	statement, arguments, err := query.NewUpdateBuilder(repository.renderer, artifactUploadTable).
		Set("status", "failed").Where(query.And(
		query.Equal("tenant_id", stored.TenantID), query.Equal("node_snapshot_id", stored.NodeSnapshotID),
		query.Or(query.Equal("status", "issued"), query.Equal("status", "uploading")),
	)).Build()
	if err != nil {
		return err
	}
	if _, err := transaction.ExecContext(ctx, statement, arguments...); err != nil {
		return err
	}
	statement, arguments, err = query.NewUpdateBuilder(repository.renderer, snapshotTable).
		Set("state", string(domain.SnapshotFailed)).Set("artifact_upload_id", "").Set("content_digest", "").Set("size_bytes", int64(0)).
		Set("updated_at_ms", now.UTC().UnixMilli()).Where(query.And(
		query.Equal("tenant_id", stored.TenantID), query.Equal("snapshot_id", stored.SnapshotID), query.Equal("state", string(domain.SnapshotRequested)),
	)).Build()
	if err != nil {
		return err
	}
	if _, err := transaction.ExecContext(ctx, statement, arguments...); err != nil {
		return err
	}
	return transaction.Commit(ctx)
}

func newUploadCredential() (string, string, error) {
	var identifier [18]byte
	var secret [32]byte
	if _, err := rand.Read(identifier[:]); err != nil {
		return "", "", errors.New("secure upload identity generation failed")
	}
	if _, err := rand.Read(secret[:]); err != nil {
		return "", "", errors.New("secure upload token generation failed")
	}
	return "upload_" + base64.RawURLEncoding.EncodeToString(identifier[:]), base64.RawURLEncoding.EncodeToString(secret[:]), nil
}

func newSnapshotID() (string, error) {
	var value [18]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", errors.New("secure Snapshot identity generation failed")
	}
	return "snapshot_" + base64.RawURLEncoding.EncodeToString(value[:]), nil
}
