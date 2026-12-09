package runtimecontrol

import (
	"context"
	"time"

	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
)

var _ handlers.IdleRuntimeRepository = (*SQLRepository)(nil)

func (repository *SQLRepository) ListIdleRuntimeCandidates(
	ctx context.Context,
	driver domain.DriverKind,
	limit uint16,
) ([]handlers.RuntimeReconciliation, error) {
	if repository == nil || ctx == nil || driver.Validate() != nil || limit == 0 || limit > 4096 {
		return nil, domain.ErrInvalid
	}
	projections := make([]query.Projection, 0, len(runtimeColumns)+2)
	for _, column := range runtimeColumns {
		projections = append(projections, qualified("r", column))
	}
	projections = append(projections, qualified("o", "user_id"), qualified("o", "execution_profile"))
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, runtimeTable).Alias("r").Projections(projections...).
		Join(ownerRuntimeJoin("r", "o")).Where(query.And(
		query.EqualValue(query.QualifiedColumn("r", "driver"), string(driver)),
		query.EqualValue(query.QualifiedColumn("r", "state"), string(domain.StateReady)),
	)).OrderBy(
		query.AscendingExpression(query.QualifiedColumn("r", "updated_at_ms")),
		query.AscendingExpression(query.QualifiedColumn("r", "runtime_id")),
	).Limit(int(limit)).Build()
	if err != nil {
		return nil, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]handlers.RuntimeReconciliation, 0, limit)
	for rows.Next() {
		item, err := scanRuntimeReconciliation(rows)
		if err != nil || item.State != domain.StateReady || item.Spec.Driver != driver {
			return nil, domain.ErrObservationDrift
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (repository *SQLRepository) RequestRemoteRuntimeIdleStop(
	ctx context.Context,
	spec domain.RuntimeSpec,
	now time.Time,
) (returnedErr error) {
	if repository == nil || ctx == nil || spec.Validate() != nil || spec.Driver != domain.DriverRemoteDocker || now.IsZero() {
		return domain.ErrInvalid
	}
	transaction, err := repository.profile.BeginWrite(ctx, repository.database)
	if err != nil {
		return err
	}
	defer func() {
		if returnedErr != nil {
			_ = transaction.Rollback(ctx)
		}
	}()
	statement, arguments, err := query.NewUpdateBuilder(repository.renderer, runtimeTable).
		Set("state", string(domain.StateStopping)).Set("updated_at_ms", now.UTC().UnixMilli()).
		Where(query.And(
			query.Equal("tenant_id", spec.TenantID), query.Equal("runtime_id", string(spec.RuntimeID)),
			query.Equal("owner_key", string(spec.OwnerKey)), query.Equal("driver", string(spec.Driver)),
			query.Equal("node_id", string(spec.NodeID)), query.Equal("fencing_revision", int64(spec.FencingRevision)),
			query.Equal("state", string(domain.StateReady)),
		)).Build()
	if err != nil {
		return err
	}
	result, err := transaction.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		return domain.ErrConflict
	}
	statement, arguments, err = query.NewDeleteBuilder(repository.renderer, commandTable).Where(query.And(
		query.Equal("tenant_id", spec.TenantID), query.Equal("runtime_id", string(spec.RuntimeID)),
		query.Equal("owner_key", string(spec.OwnerKey)), query.Equal("fencing_revision", int64(spec.FencingRevision)),
		query.Equal("command_type", string(domain.CommandStop)),
		query.Or(query.Equal("status", string(domain.CommandCompleted)), query.Equal("status", string(domain.CommandFailed))),
	)).Build()
	if err != nil {
		return err
	}
	if _, err := transaction.ExecContext(ctx, statement, arguments...); err != nil {
		return err
	}
	if err := enqueueRuntimeCommand(ctx, transaction, repository.renderer, spec, domain.CommandStop, "idle_timeout", true, 3, now.UTC().UnixMilli()); err != nil {
		return err
	}
	return transaction.Commit(ctx)
}

func wakeRuntime(
	ctx context.Context,
	executor commandExecutor,
	renderer query.Renderer,
	spec domain.RuntimeSpec,
	now time.Time,
) error {
	if ctx == nil || executor == nil || spec.Validate() != nil || now.IsZero() {
		return domain.ErrInvalid
	}
	statement, arguments, err := query.NewUpdateBuilder(renderer, runtimeTable).
		Set("state", string(domain.StateProvisioning)).Set("endpoint", "").Set("updated_at_ms", now.UTC().UnixMilli()).
		Where(query.And(
			query.Equal("tenant_id", spec.TenantID), query.Equal("runtime_id", string(spec.RuntimeID)),
			query.Equal("owner_key", string(spec.OwnerKey)), query.Equal("driver", string(spec.Driver)),
			query.Equal("node_id", string(spec.NodeID)), query.Equal("fencing_revision", int64(spec.FencingRevision)),
			query.Equal("state", string(domain.StateStopped)),
		)).Build()
	if err != nil {
		return err
	}
	result, err := executor.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		return domain.ErrConflict
	}
	if spec.Driver != domain.DriverRemoteDocker {
		return nil
	}
	statement, arguments, err = query.NewDeleteBuilder(renderer, commandTable).Where(query.And(
		query.Equal("tenant_id", spec.TenantID), query.Equal("runtime_id", string(spec.RuntimeID)),
		query.Equal("owner_key", string(spec.OwnerKey)), query.Equal("fencing_revision", int64(spec.FencingRevision)),
		query.Or(query.Equal("command_type", string(domain.CommandStart)), query.Equal("command_type", string(domain.CommandStop))),
		query.Or(query.Equal("status", string(domain.CommandCompleted)), query.Equal("status", string(domain.CommandFailed))),
	)).Build()
	if err != nil {
		return err
	}
	if _, err := executor.ExecContext(ctx, statement, arguments...); err != nil {
		return err
	}
	return enqueueRuntimeCommand(ctx, executor, renderer, spec, domain.CommandStart, "", false, 2, now.UTC().UnixMilli())
}
