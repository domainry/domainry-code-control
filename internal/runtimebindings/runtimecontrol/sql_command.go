package runtimecontrol

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"math"
	"time"

	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
)

var _ handlers.NodeCommandCapabilities = (*SQLRepository)(nil)

type commandExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func enqueueRuntimeProvision(ctx context.Context, executor commandExecutor, renderer query.Renderer, spec domain.RuntimeSpec, now int64) error {
	if ctx == nil || executor == nil || spec.Validate() != nil || spec.Driver != domain.DriverRemoteDocker || now <= 0 {
		return domain.ErrInvalid
	}
	for order, kind := range []domain.RuntimeCommandKind{domain.CommandCreate, domain.CommandStart} {
		commandID, err := newCommandID()
		if err != nil {
			return err
		}
		statement, arguments, err := query.NewInsertBuilder(renderer, commandTable).Columns(
			"tenant_id", "command_id", "runtime_id", "owner_key", "node_id", "command_type", "command_reason", "sleep", "command_order", "fencing_revision", "status", "error_code",
			"created_at_ms", "delivered_at_ms", "completed_at_ms",
		).Values(
			spec.TenantID, commandID, string(spec.RuntimeID), string(spec.OwnerKey), string(spec.NodeID), string(kind), "", false, int64(order+1), int64(spec.FencingRevision), string(domain.CommandPending), "",
			now, int64(0), int64(0),
		).Build()
		if err != nil {
			return err
		}
		if _, err := executor.ExecContext(ctx, statement, arguments...); err != nil {
			return err
		}
	}
	return nil
}

func enqueueRuntimeCommand(
	ctx context.Context,
	executor commandExecutor,
	renderer query.Renderer,
	spec domain.RuntimeSpec,
	kind domain.RuntimeCommandKind,
	reason string,
	sleep bool,
	order uint16,
	now int64,
) error {
	if ctx == nil || executor == nil || spec.Validate() != nil || spec.Driver != domain.DriverRemoteDocker ||
		kind.Validate() != nil || order == 0 || now <= 0 || kind == domain.CommandStop && !handlers.ValidScopeIdentifier(reason) ||
		kind != domain.CommandStop && (reason != "" || sleep) {
		return domain.ErrInvalid
	}
	commandID, err := newCommandID()
	if err != nil {
		return err
	}
	statement, arguments, err := query.NewInsertBuilder(renderer, commandTable).Columns(
		"tenant_id", "command_id", "runtime_id", "owner_key", "node_id", "command_type", "command_reason", "sleep", "command_order", "fencing_revision", "status", "error_code",
		"created_at_ms", "delivered_at_ms", "completed_at_ms",
	).Values(
		spec.TenantID, commandID, string(spec.RuntimeID), string(spec.OwnerKey), string(spec.NodeID), string(kind), reason, sleep, int64(order), int64(spec.FencingRevision), string(domain.CommandPending), "",
		now, int64(0), int64(0),
	).Build()
	if err != nil {
		return err
	}
	_, err = executor.ExecContext(ctx, statement, arguments...)
	return err
}

func newCommandID() (string, error) {
	var value [18]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", errors.New("secure command identity generation failed")
	}
	return "cmd_" + base64.RawURLEncoding.EncodeToString(value[:]), nil
}

func (repository *SQLRepository) ReconcileNodeCommands(
	ctx context.Context,
	nodeID domain.NodeID,
	observations []domain.RuntimeCommandObservation,
	now time.Time,
) error {
	if repository == nil || ctx == nil || nodeID == "" || nodeID.Validate() != nil || now.IsZero() || len(observations) > 4096 {
		return domain.ErrInvalid
	}
	for _, observation := range observations {
		if observation.Validate() != nil {
			return domain.ErrInvalid
		}
		if observation.FencingRevision > math.MaxInt64 {
			return domain.ErrInvalid
		}
		if observation.Status == "failed" {
			if err := repository.finishCommands(ctx, nodeID, observation, domain.CommandFailed, "node_runtime_failed", now); err != nil {
				return err
			}
			continue
		}
		if observation.Status != "requested" {
			if err := repository.finishCommandKind(ctx, nodeID, observation, domain.CommandCreate, domain.CommandCompleted, "", now); err != nil {
				return err
			}
		}
		if observation.Status == "ready" {
			if err := repository.finishCommandKind(ctx, nodeID, observation, domain.CommandStart, domain.CommandCompleted, "", now); err != nil {
				return err
			}
		}
		if observation.Status == "stopped" {
			if err := repository.finishCommandKind(ctx, nodeID, observation, domain.CommandStop, domain.CommandCompleted, "", now); err != nil {
				return err
			}
		}
	}
	return nil
}

func (repository *SQLRepository) finishCommands(
	ctx context.Context,
	nodeID domain.NodeID,
	observation domain.RuntimeCommandObservation,
	status domain.RuntimeCommandStatus,
	errorCode string,
	now time.Time,
) error {
	for _, kind := range []domain.RuntimeCommandKind{domain.CommandCreate, domain.CommandStart, domain.CommandStop, domain.CommandDelete} {
		if err := repository.finishCommandKind(ctx, nodeID, observation, kind, status, errorCode, now); err != nil {
			return err
		}
	}
	return nil
}

func (repository *SQLRepository) finishCommandKind(
	ctx context.Context,
	nodeID domain.NodeID,
	observation domain.RuntimeCommandObservation,
	kind domain.RuntimeCommandKind,
	status domain.RuntimeCommandStatus,
	errorCode string,
	now time.Time,
) error {
	statement, arguments, err := query.NewUpdateBuilder(repository.renderer, commandTable).
		Set("status", string(status)).Set("error_code", errorCode).Set("completed_at_ms", now.UTC().UnixMilli()).
		Where(query.And(
			query.Equal("runtime_id", string(observation.RuntimeID)), query.Equal("fencing_revision", int64(observation.FencingRevision)),
			query.Equal("owner_key", string(observation.OwnerKey)), query.Equal("node_id", string(nodeID)),
			query.Equal("command_type", string(kind)), query.Or(query.Equal("status", string(domain.CommandPending)), query.Equal("status", string(domain.CommandDelivered))),
		)).Build()
	if err != nil {
		return err
	}
	_, err = repository.database.ExecContext(ctx, statement, arguments...)
	return err
}

func (repository *SQLRepository) ListNodeCommands(ctx context.Context, nodeID domain.NodeID, limit uint16) ([]domain.QueuedRuntimeCommand, error) {
	if repository == nil || ctx == nil || nodeID == "" || nodeID.Validate() != nil || limit == 0 || limit > 128 {
		return nil, domain.ErrInvalid
	}
	projections := []query.Projection{
		qualified("c", "command_id"), qualified("c", "command_type"), qualified("c", "command_reason"), qualified("c", "sleep"),
		qualified("c", "command_order"), qualified("c", "status"),
		qualified("c", "created_at_ms"), qualified("c", "delivered_at_ms"),
	}
	for _, column := range runtimeColumns {
		projections = append(projections, qualified("r", column))
	}
	projections = append(projections, qualified("o", "user_id"), qualified("o", "execution_profile"))
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, commandTable).Alias("c").Projections(projections...).Join(
		query.InnerJoin(runtimeTable, "r", query.And(
			query.EqualExpressions(query.QualifiedColumn("c", "tenant_id"), query.QualifiedColumn("r", "tenant_id")),
			query.EqualExpressions(query.QualifiedColumn("c", "runtime_id"), query.QualifiedColumn("r", "runtime_id")),
			query.EqualExpressions(query.QualifiedColumn("c", "owner_key"), query.QualifiedColumn("r", "owner_key")),
			query.EqualExpressions(query.QualifiedColumn("c", "fencing_revision"), query.QualifiedColumn("r", "fencing_revision")),
		)),
		ownerRuntimeJoin("r", "o"),
	).Where(query.And(
		query.EqualValue(query.QualifiedColumn("r", "node_id"), string(nodeID)),
		query.EqualValue(query.QualifiedColumn("r", "driver"), string(domain.DriverRemoteDocker)),
		query.Or(
			query.EqualValue(query.QualifiedColumn("c", "status"), string(domain.CommandPending)),
			query.EqualValue(query.QualifiedColumn("c", "status"), string(domain.CommandDelivered)),
		),
	)).OrderBy(
		query.AscendingExpression(query.QualifiedColumn("c", "created_at_ms")),
		query.AscendingExpression(query.QualifiedColumn("c", "command_order")),
		query.AscendingExpression(query.QualifiedColumn("c", "command_id")),
	).Limit(int(limit)).Build()
	if err != nil {
		return nil, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	commands := make([]domain.QueuedRuntimeCommand, 0, limit)
	for rows.Next() {
		command, err := scanNodeCommand(rows)
		if err != nil {
			return nil, err
		}
		commands = append(commands, command)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return commands, nil
}

func scanNodeCommand(row rowScanner) (domain.QueuedRuntimeCommand, error) {
	var command domain.QueuedRuntimeCommand
	var kind, status string
	var order, createdAt, deliveredAt int64
	var spec domain.RuntimeSpec
	var driver, state, runtimeID, ownerKey, nodeID, userID, executionProfile string
	var cpuCount, pidLimit, fencingRevision int64
	var idleTimeoutMillis, observedAtMillis, runtimeCreatedAt, updatedAtMillis int64
	var endpoint string
	if err := row.Scan(
		&command.CommandID, &kind, &command.Reason, &command.Sleep, &order, &status, &createdAt, &deliveredAt,
		&spec.TenantID, &runtimeID, &ownerKey, &driver, &nodeID, &spec.Image.Reference, &spec.Image.Digest, &cpuCount,
		&spec.Resources.MemoryBytes, &spec.Resources.VolumeBytes, &pidLimit, &idleTimeoutMillis, &spec.Resources.ReadOnlyRootFS,
		&spec.SecurityProfileRevision, &spec.NetworkPolicyRevision, &fencingRevision, &state, &endpoint, &observedAtMillis,
		&runtimeCreatedAt, &updatedAtMillis, &userID, &executionProfile,
	); err != nil {
		return domain.QueuedRuntimeCommand{}, err
	}
	if order <= 0 || order > math.MaxUint16 || createdAt <= 0 || deliveredAt < 0 || cpuCount <= 0 || cpuCount > math.MaxUint16 ||
		pidLimit <= 0 || pidLimit > math.MaxUint32 || fencingRevision <= 0 || idleTimeoutMillis <= 0 || runtimeCreatedAt <= 0 || updatedAtMillis <= 0 {
		return domain.QueuedRuntimeCommand{}, errors.New("runtime command row is invalid")
	}
	spec.RuntimeID, spec.OwnerKey, spec.Driver, spec.NodeID = domain.RuntimeID(runtimeID), domain.OwnerKey(ownerKey), domain.DriverKind(driver), domain.NodeID(nodeID)
	spec.Resources.CPUCount, spec.Resources.PIDLimit = uint16(cpuCount), uint32(pidLimit)
	spec.Resources.IdleTimeout, spec.FencingRevision = time.Duration(idleTimeoutMillis)*time.Millisecond, uint64(fencingRevision)
	owner := domain.Owner{TenantID: spec.TenantID, UserID: userID, ExecutionProfile: executionProfile}
	if owner.Validate() != nil || spec.Validate() != nil || domain.RuntimeState(state).Validate() != nil || owner.TenantID != spec.TenantID {
		return domain.QueuedRuntimeCommand{}, errors.New("runtime command row is invalid")
	}
	command.Kind, command.Order, command.Status = domain.RuntimeCommandKind(kind), uint16(order), domain.RuntimeCommandStatus(status)
	command.Owner, command.Spec, command.CreatedAt = owner, spec, time.UnixMilli(createdAt).UTC()
	if deliveredAt > 0 {
		command.DeliveredAt = time.UnixMilli(deliveredAt).UTC()
	}
	if command.Validate() != nil {
		return domain.QueuedRuntimeCommand{}, errors.New("runtime command row is invalid")
	}
	return command, nil
}

func (repository *SQLRepository) MarkNodeCommandsDelivered(ctx context.Context, nodeID domain.NodeID, commandIDs []string, now time.Time) error {
	if repository == nil || ctx == nil || nodeID == "" || nodeID.Validate() != nil || len(commandIDs) > 128 || now.IsZero() {
		return domain.ErrInvalid
	}
	for _, commandID := range commandIDs {
		if commandID == "" || len(commandID) > domain.MaxIdentifierBytes {
			return domain.ErrInvalid
		}
		statement, arguments, err := query.NewUpdateBuilder(repository.renderer, commandTable).
			Set("status", string(domain.CommandDelivered)).Set("delivered_at_ms", now.UTC().UnixMilli()).
			Where(query.And(
				query.Equal("command_id", commandID), query.Equal("node_id", string(nodeID)), query.Equal("status", string(domain.CommandPending)),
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
