package runtimecontrol

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"time"

	ormdriver "github.com/domainry/domainry-orm/driver"
	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

var workspaceColumns = []string{
	"tenant_id", "workspace_id", "owner_key", "relative_path", "display_name", "coding_agent_provider", "coding_agent_mode",
	"requested_model_id", "execution_profile", "workspace_disk_bytes", "repository_binding_id", "environment_id", "budget_id",
	"desired_state", "state", "policy_revision", "applied_policy_revision", "desired_revision", "desired_command_id", "delete_data", "last_error_code",
	"created_at_ms", "updated_at_ms",
}

type workspaceTransaction interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (repository *SQLRepository) FindWorkspaceCommand(
	ctx context.Context,
	tenantID string,
	userID string,
	commandID string,
) (domain.WorkspaceCommandRecord, bool, error) {
	if repository == nil || ctx == nil || !validTenant(tenantID) || !validTenant(userID) || !validTenant(commandID) {
		return domain.WorkspaceCommandRecord{}, false, domain.ErrInvalid
	}
	return repository.loadWorkspaceCommand(ctx, repository.database, tenantID, userID, commandID)
}

func (repository *SQLRepository) CreateWorkspaceCommand(
	ctx context.Context,
	owner domain.Owner,
	workspace domain.Workspace,
	command domain.WorkspaceCommandRecord,
) (domain.Workspace, bool, error) {
	if repository == nil || ctx == nil || owner.Validate() != nil || workspace.Validate() != nil || command.Validate() != nil ||
		owner.TenantID != workspace.TenantID || owner.TenantID != command.TenantID || owner.UserID != command.UserID ||
		workspace.OwnerKey == "" || workspace.WorkspaceID != command.WorkspaceID || command.Kind != domain.WorkspaceCommandCreate ||
		workspace.DesiredCommandID != command.CommandID || workspace.State != command.ObservedState || workspace.Spec.ExecutionProfile != owner.ExecutionProfile {
		return domain.Workspace{}, false, domain.ErrInvalid
	}
	transaction, err := repository.profile.BeginWrite(ctx, repository.database)
	if err != nil {
		return domain.Workspace{}, false, err
	}
	defer transaction.Rollback(ctx)
	existingCommand, found, err := repository.loadWorkspaceCommand(ctx, transaction, command.TenantID, command.UserID, command.CommandID)
	if err != nil {
		return domain.Workspace{}, false, err
	}
	if found {
		if existingCommand.WorkspaceID != command.WorkspaceID || existingCommand.Kind != command.Kind || existingCommand.RequestDigest != command.RequestDigest {
			return domain.Workspace{}, false, domain.ErrIdempotencyConflict
		}
		existing, err := repository.loadWorkspaceForUser(ctx, transaction, command.TenantID, command.UserID, command.WorkspaceID)
		return existing, true, err
	}
	if err := verifyWorkspaceOwner(ctx, transaction, repository.renderer, owner, workspace.OwnerKey); err != nil {
		return domain.Workspace{}, false, err
	}
	statement, arguments, err := query.NewInsertBuilder(repository.renderer, workspaceTable).Columns(workspaceColumns...).Values(workspaceValues(workspace)...).Build()
	if err != nil {
		return domain.Workspace{}, false, err
	}
	if _, err := transaction.ExecContext(ctx, statement, arguments...); err != nil {
		if repository.profile.ClassifyError(err) == ormdriver.ErrorConstraintViolation {
			return domain.Workspace{}, false, domain.ErrConflict
		}
		return domain.Workspace{}, false, err
	}
	if err := repository.insertWorkspaceCommand(ctx, transaction, command); err != nil {
		return domain.Workspace{}, false, err
	}
	if err := transaction.Commit(ctx); err != nil {
		return domain.Workspace{}, false, err
	}
	return workspace, false, nil
}

func (repository *SQLRepository) RequestWorkspaceState(
	ctx context.Context,
	tenantID string,
	userID string,
	workspaceID domain.WorkspaceID,
	command domain.WorkspaceCommandRecord,
	desired domain.WorkspaceDesiredState,
	state domain.WorkspaceState,
	deleteData bool,
	now time.Time,
) (domain.Workspace, bool, error) {
	if repository == nil || ctx == nil || !validTenant(tenantID) || !validTenant(userID) || workspaceID.Validate() != nil || command.Validate() != nil ||
		command.TenantID != tenantID || command.UserID != userID || command.WorkspaceID != workspaceID || command.ObservedState != state ||
		desired.Validate() != nil || state.Validate() != nil || now.IsZero() {
		return domain.Workspace{}, false, domain.ErrInvalid
	}
	transaction, err := repository.profile.BeginWrite(ctx, repository.database)
	if err != nil {
		return domain.Workspace{}, false, err
	}
	defer transaction.Rollback(ctx)
	existingCommand, found, err := repository.loadWorkspaceCommand(ctx, transaction, tenantID, userID, command.CommandID)
	if err != nil {
		return domain.Workspace{}, false, err
	}
	if found {
		if existingCommand.WorkspaceID != workspaceID || existingCommand.Kind != command.Kind || existingCommand.RequestDigest != command.RequestDigest {
			return domain.Workspace{}, false, domain.ErrIdempotencyConflict
		}
		existing, loadErr := repository.loadWorkspaceForUser(ctx, transaction, tenantID, userID, workspaceID)
		if errors.Is(loadErr, domain.ErrNotFound) && command.Kind == domain.WorkspaceCommandDelete {
			return domain.Workspace{TenantID: tenantID, WorkspaceID: workspaceID, State: existingCommand.ObservedState}, true, nil
		}
		return existing, true, loadErr
	}
	current, err := repository.loadWorkspaceForUser(ctx, transaction, tenantID, userID, workspaceID)
	if err != nil {
		return domain.Workspace{}, false, err
	}
	if !validWorkspaceTransition(current.State, command.Kind, desired, state) {
		return domain.Workspace{}, false, domain.ErrConflict
	}
	next, err := current.Request(desired, state, command.CommandID, deleteData, now)
	if err != nil {
		return domain.Workspace{}, false, err
	}
	if desired == domain.WorkspaceDesiredReady {
		statement, arguments, err := buildRuntimeByOwnerQuery(repository.renderer, tenantID, current.OwnerKey)
		if err != nil {
			return domain.Workspace{}, false, err
		}
		runtime, runtimeState, err := scanRuntime(transaction.QueryRowContext(ctx, statement, arguments...))
		if err != nil {
			return domain.Workspace{}, false, err
		}
		if runtimeState == domain.StateStopped {
			if err := wakeRuntime(ctx, transaction, repository.renderer, runtime, now.UTC()); err != nil {
				return domain.Workspace{}, false, err
			}
		}
	}
	statement, arguments, err := query.NewUpdateBuilder(repository.renderer, workspaceTable).
		Set("desired_state", string(next.DesiredState)).Set("state", string(next.State)).Set("desired_revision", int64(next.DesiredRevision)).
		Set("desired_command_id", next.DesiredCommandID).Set("delete_data", next.DeleteData).Set("last_error_code", "").Set("updated_at_ms", next.UpdatedAt.UnixMilli()).
		Where(query.And(
			query.Equal("tenant_id", tenantID), query.Equal("workspace_id", string(workspaceID)), query.Equal("owner_key", string(current.OwnerKey)),
			query.Equal("desired_revision", int64(current.DesiredRevision)),
		)).Build()
	if err != nil {
		return domain.Workspace{}, false, err
	}
	result, err := transaction.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return domain.Workspace{}, false, err
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		return domain.Workspace{}, false, domain.ErrConflict
	}
	if err := repository.insertWorkspaceCommand(ctx, transaction, command); err != nil {
		return domain.Workspace{}, false, err
	}
	if err := transaction.Commit(ctx); err != nil {
		return domain.Workspace{}, false, err
	}
	return next, false, nil
}

func validWorkspaceTransition(current domain.WorkspaceState, kind domain.WorkspaceCommandKind, desired domain.WorkspaceDesiredState, next domain.WorkspaceState) bool {
	switch kind {
	case domain.WorkspaceCommandStart:
		return current == domain.WorkspaceStopped && desired == domain.WorkspaceDesiredReady && next == domain.WorkspaceStarting
	case domain.WorkspaceCommandStop:
		return current == domain.WorkspaceReady && desired == domain.WorkspaceDesiredStopped && next == domain.WorkspaceStopping
	case domain.WorkspaceCommandSleep:
		return current == domain.WorkspaceReady && desired == domain.WorkspaceDesiredSleeping && next == domain.WorkspaceStopping
	case domain.WorkspaceCommandResume:
		return current == domain.WorkspaceSleeping && desired == domain.WorkspaceDesiredReady && next == domain.WorkspaceStarting
	case domain.WorkspaceCommandDelete:
		return current != domain.WorkspaceDeleting && desired == domain.WorkspaceDesiredDeleted && next == domain.WorkspaceDeleting
	default:
		return false
	}
}

func (repository *SQLRepository) GetWorkspaceForUser(ctx context.Context, tenantID, userID string, workspaceID domain.WorkspaceID) (domain.Workspace, error) {
	if repository == nil || ctx == nil || !validTenant(tenantID) || !validTenant(userID) || workspaceID.Validate() != nil {
		return domain.Workspace{}, domain.ErrInvalid
	}
	return repository.loadWorkspaceForUser(ctx, repository.database, tenantID, userID, workspaceID)
}

func (repository *SQLRepository) ListWorkspacesForUser(ctx context.Context, tenantID, userID string, after *domain.WorkspaceID, limit uint32) ([]domain.Workspace, *domain.WorkspaceID, error) {
	if repository == nil || ctx == nil || !validTenant(tenantID) || !validTenant(userID) || limit == 0 || limit > 100 || after != nil && after.Validate() != nil {
		return nil, nil, domain.ErrInvalid
	}
	predicate := query.And(
		query.EqualValue(query.QualifiedColumn("w", "tenant_id"), tenantID), query.EqualValue(query.QualifiedColumn("o", "user_id"), userID),
	)
	if after != nil {
		predicate = query.And(predicate, query.GreaterThanExpression(query.QualifiedColumn("w", "workspace_id"), string(*after)))
	}
	projections := workspaceProjections("w")
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, workspaceTable).Alias("w").Projections(projections...).
		Join(ownerWorkspaceJoin("w", "o")).Where(predicate).OrderBy(query.AscendingExpression(query.QualifiedColumn("w", "workspace_id"))).
		Limit(int(limit) + 1).Build()
	if err != nil {
		return nil, nil, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	items := make([]domain.Workspace, 0, limit)
	for rows.Next() {
		workspace, err := scanWorkspace(rows)
		if err != nil || workspace.TenantID != tenantID {
			return nil, nil, domain.ErrInvalid
		}
		items = append(items, workspace)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	var next *domain.WorkspaceID
	if len(items) > int(limit) {
		items = items[:limit]
		cursor := items[len(items)-1].WorkspaceID
		next = &cursor
	}
	return items, next, nil
}

func (repository *SQLRepository) ListWorkspacesForReconciliation(ctx context.Context, limit uint16) ([]domain.WorkspaceReconciliation, error) {
	if repository == nil || ctx == nil || limit == 0 || limit > 256 {
		return nil, domain.ErrInvalid
	}
	predicate := query.Or(
		query.And(
			query.EqualValue(query.QualifiedColumn("w", "desired_state"), string(domain.WorkspaceDesiredReady)),
			query.Or(
				query.NotEqualValue(query.QualifiedColumn("w", "state"), string(domain.WorkspaceReady)),
				query.NotEqualExpressions(query.QualifiedColumn("w", "applied_policy_revision"), query.QualifiedColumn("w", "policy_revision")),
			),
		),
		query.And(query.EqualValue(query.QualifiedColumn("w", "desired_state"), string(domain.WorkspaceDesiredStopped)), query.NotEqualValue(query.QualifiedColumn("w", "state"), string(domain.WorkspaceStopped))),
		query.And(query.EqualValue(query.QualifiedColumn("w", "desired_state"), string(domain.WorkspaceDesiredSleeping)), query.NotEqualValue(query.QualifiedColumn("w", "state"), string(domain.WorkspaceSleeping))),
		query.EqualValue(query.QualifiedColumn("w", "desired_state"), string(domain.WorkspaceDesiredDeleted)),
	)
	projections := workspaceProjections("w")
	for _, column := range runtimeColumns {
		projections = append(projections, qualified("r", column))
	}
	projections = append(projections, qualified("o", "user_id"), qualified("o", "execution_profile"))
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, workspaceTable).Alias("w").Projections(projections...).Join(
		ownerWorkspaceJoin("w", "o"), runtimeWorkspaceJoin("w", "r"),
	).Where(predicate).OrderBy(
		query.AscendingExpression(query.QualifiedColumn("w", "updated_at_ms")), query.AscendingExpression(query.QualifiedColumn("w", "workspace_id")),
	).Limit(int(limit)).Build()
	if err != nil {
		return nil, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.WorkspaceReconciliation, 0, limit)
	for rows.Next() {
		item, err := scanWorkspaceReconciliation(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (repository *SQLRepository) ApplyWorkspaceObservation(
	ctx context.Context,
	userID string,
	workspace domain.Workspace,
	expectedRevision uint64,
	remove bool,
) error {
	if repository == nil || ctx == nil || !validTenant(userID) || workspace.Validate() != nil || expectedRevision == 0 || workspace.DesiredRevision != expectedRevision {
		return domain.ErrInvalid
	}
	transaction, err := repository.profile.BeginWrite(ctx, repository.database)
	if err != nil {
		return err
	}
	defer transaction.Rollback(ctx)
	statement, arguments, err := query.NewUpdateBuilder(repository.renderer, workspaceCommandTable).
		Set("observed_status", string(workspace.State)).Set("updated_at_ms", workspace.UpdatedAt.UnixMilli()).
		Where(query.And(
			query.Equal("tenant_id", workspace.TenantID), query.Equal("user_id", userID), query.Equal("command_id", workspace.DesiredCommandID),
			query.Equal("workspace_id", string(workspace.WorkspaceID)),
		)).Build()
	if err != nil {
		return err
	}
	commandResult, err := transaction.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return err
	}
	commandChanged, err := commandResult.RowsAffected()
	if err != nil || commandChanged != 1 {
		return domain.ErrConflict
	}
	if remove {
		statement, arguments, err = query.NewDeleteBuilder(repository.renderer, workspaceTable).Where(query.And(
			query.Equal("tenant_id", workspace.TenantID), query.Equal("workspace_id", string(workspace.WorkspaceID)),
			query.Equal("owner_key", string(workspace.OwnerKey)), query.Equal("desired_revision", int64(expectedRevision)),
		)).Build()
	} else {
		statement, arguments, err = query.NewUpdateBuilder(repository.renderer, workspaceTable).
			Set("state", string(workspace.State)).Set("applied_policy_revision", workspace.AppliedPolicyRevision).
			Set("last_error_code", workspace.LastErrorCode).Set("updated_at_ms", workspace.UpdatedAt.UnixMilli()).
			Where(query.And(
				query.Equal("tenant_id", workspace.TenantID), query.Equal("workspace_id", string(workspace.WorkspaceID)),
				query.Equal("owner_key", string(workspace.OwnerKey)), query.Equal("desired_revision", int64(expectedRevision)),
			)).Build()
	}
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
	return transaction.Commit(ctx)
}

func (repository *SQLRepository) loadWorkspaceForUser(ctx context.Context, database interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, tenantID, userID string, workspaceID domain.WorkspaceID) (domain.Workspace, error) {
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, workspaceTable).Alias("w").Projections(workspaceProjections("w")...).
		Join(ownerWorkspaceJoin("w", "o")).Where(query.And(
		query.EqualValue(query.QualifiedColumn("w", "tenant_id"), tenantID), query.EqualValue(query.QualifiedColumn("w", "workspace_id"), string(workspaceID)),
		query.EqualValue(query.QualifiedColumn("o", "user_id"), userID),
	)).Build()
	if err != nil {
		return domain.Workspace{}, err
	}
	workspace, err := scanWorkspace(database.QueryRowContext(ctx, statement, arguments...))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Workspace{}, domain.ErrNotFound
	}
	return workspace, err
}

func verifyWorkspaceOwner(ctx context.Context, database workspaceTransaction, renderer query.Renderer, owner domain.Owner, ownerKey domain.OwnerKey) error {
	statement, arguments, err := query.NewSelectBuilder(renderer, ownerTable).Columns("owner_key").Where(query.And(
		query.Equal("tenant_id", owner.TenantID), query.Equal("owner_key", string(ownerKey)), query.Equal("user_id", owner.UserID), query.Equal("execution_profile", owner.ExecutionProfile),
	)).Build()
	if err != nil {
		return err
	}
	var stored string
	if err := database.QueryRowContext(ctx, statement, arguments...).Scan(&stored); errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	} else if err != nil {
		return err
	}
	if stored != string(ownerKey) {
		return domain.ErrInvalid
	}
	return nil
}

func (repository *SQLRepository) insertWorkspaceCommand(ctx context.Context, database workspaceTransaction, value domain.WorkspaceCommandRecord) error {
	statement, arguments, err := query.NewInsertBuilder(repository.renderer, workspaceCommandTable).Columns(
		"tenant_id", "user_id", "command_id", "workspace_id", "command_kind", "request_digest", "observed_status", "created_at_ms", "updated_at_ms",
	).Values(
		value.TenantID, value.UserID, value.CommandID, string(value.WorkspaceID), string(value.Kind), value.RequestDigest, string(value.ObservedState),
		value.CreatedAt.UnixMilli(), value.UpdatedAt.UnixMilli(),
	).Build()
	if err != nil {
		return err
	}
	if _, err := database.ExecContext(ctx, statement, arguments...); err != nil {
		if repository.profile.ClassifyError(err) == ormdriver.ErrorConstraintViolation {
			return domain.ErrConflict
		}
		return err
	}
	return nil
}

func (repository *SQLRepository) loadWorkspaceCommand(ctx context.Context, database workspaceTransaction, tenantID, userID, commandID string) (domain.WorkspaceCommandRecord, bool, error) {
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, workspaceCommandTable).Columns(
		"tenant_id", "user_id", "command_id", "workspace_id", "command_kind", "request_digest", "observed_status", "created_at_ms", "updated_at_ms",
	).Where(query.And(query.Equal("tenant_id", tenantID), query.Equal("user_id", userID), query.Equal("command_id", commandID))).Build()
	if err != nil {
		return domain.WorkspaceCommandRecord{}, false, err
	}
	var value domain.WorkspaceCommandRecord
	var workspaceID, kind, state string
	var createdAt, updatedAt int64
	err = database.QueryRowContext(ctx, statement, arguments...).Scan(
		&value.TenantID, &value.UserID, &value.CommandID, &workspaceID, &kind, &value.RequestDigest, &state, &createdAt, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.WorkspaceCommandRecord{}, false, nil
	}
	if err != nil {
		return domain.WorkspaceCommandRecord{}, false, err
	}
	value.WorkspaceID, value.Kind, value.ObservedState = domain.WorkspaceID(workspaceID), domain.WorkspaceCommandKind(kind), domain.WorkspaceState(state)
	value.CreatedAt, value.UpdatedAt = time.UnixMilli(createdAt).UTC(), time.UnixMilli(updatedAt).UTC()
	if value.Validate() != nil {
		return domain.WorkspaceCommandRecord{}, false, domain.ErrInvalid
	}
	return value, true, nil
}

func workspaceProjections(alias string) []query.Projection {
	result := make([]query.Projection, 0, len(workspaceColumns))
	for _, column := range workspaceColumns {
		result = append(result, qualified(alias, column))
	}
	return result
}

func workspaceValues(value domain.Workspace) []any {
	return []any{
		value.TenantID, string(value.WorkspaceID), string(value.OwnerKey), value.RelativePath, value.Spec.DisplayName, value.Spec.CodingAgentProvider,
		string(value.Spec.CodingAgentMode), value.Spec.RequestedModelID, value.Spec.ExecutionProfile, int64(value.Spec.WorkspaceDiskBytes),
		value.Spec.RepositoryBindingID, value.Spec.EnvironmentID, value.Spec.BudgetID, string(value.DesiredState), string(value.State), value.PolicyRevision,
		value.AppliedPolicyRevision, int64(value.DesiredRevision), value.DesiredCommandID, value.DeleteData, value.LastErrorCode, value.CreatedAt.UnixMilli(), value.UpdatedAt.UnixMilli(),
	}
}

func scanWorkspace(row rowScanner) (domain.Workspace, error) {
	var value domain.Workspace
	var workspaceID, ownerKey, mode, desired, state string
	var diskBytes, desiredRevision, createdAt, updatedAt int64
	err := row.Scan(
		&value.TenantID, &workspaceID, &ownerKey, &value.RelativePath, &value.Spec.DisplayName, &value.Spec.CodingAgentProvider, &mode,
		&value.Spec.RequestedModelID, &value.Spec.ExecutionProfile, &diskBytes, &value.Spec.RepositoryBindingID, &value.Spec.EnvironmentID,
		&value.Spec.BudgetID, &desired, &state, &value.PolicyRevision, &value.AppliedPolicyRevision, &desiredRevision, &value.DesiredCommandID,
		&value.DeleteData, &value.LastErrorCode, &createdAt, &updatedAt,
	)
	if err != nil {
		return domain.Workspace{}, err
	}
	if diskBytes <= 0 || desiredRevision <= 0 || createdAt <= 0 || updatedAt < createdAt {
		return domain.Workspace{}, domain.ErrInvalid
	}
	value.WorkspaceID, value.OwnerKey = domain.WorkspaceID(workspaceID), domain.OwnerKey(ownerKey)
	value.Spec.CodingAgentMode, value.Spec.WorkspaceDiskBytes = domain.CodingAgentMode(mode), uint64(diskBytes)
	value.DesiredState, value.State, value.DesiredRevision = domain.WorkspaceDesiredState(desired), domain.WorkspaceState(state), uint64(desiredRevision)
	value.CreatedAt, value.UpdatedAt = time.UnixMilli(createdAt).UTC(), time.UnixMilli(updatedAt).UTC()
	if value.Validate() != nil {
		return domain.Workspace{}, domain.ErrInvalid
	}
	return value, nil
}

func scanWorkspaceReconciliation(row rowScanner) (domain.WorkspaceReconciliation, error) {
	var workspace domain.Workspace
	var workspaceID, workspaceOwnerKey, mode, desired, workspaceState string
	var diskBytes, desiredRevision, workspaceCreatedAt, workspaceUpdatedAt int64
	var runtime domain.RuntimeSpec
	var runtimeID, runtimeOwnerKey, driver, nodeID, runtimeState, endpoint string
	var cpuCount, pidLimit, fencingRevision, idleTimeoutMillis, observedAtMillis, runtimeCreatedAt, runtimeUpdatedAt int64
	var userID, executionProfile string
	if err := row.Scan(
		&workspace.TenantID, &workspaceID, &workspaceOwnerKey, &workspace.RelativePath, &workspace.Spec.DisplayName, &workspace.Spec.CodingAgentProvider, &mode,
		&workspace.Spec.RequestedModelID, &workspace.Spec.ExecutionProfile, &diskBytes, &workspace.Spec.RepositoryBindingID, &workspace.Spec.EnvironmentID,
		&workspace.Spec.BudgetID, &desired, &workspaceState, &workspace.PolicyRevision, &workspace.AppliedPolicyRevision, &desiredRevision,
		&workspace.DesiredCommandID, &workspace.DeleteData, &workspace.LastErrorCode, &workspaceCreatedAt, &workspaceUpdatedAt,
		&runtime.TenantID, &runtimeID, &runtimeOwnerKey, &driver, &nodeID, &runtime.Image.Reference, &runtime.Image.Digest, &cpuCount,
		&runtime.Resources.MemoryBytes, &runtime.Resources.VolumeBytes, &pidLimit, &idleTimeoutMillis, &runtime.Resources.ReadOnlyRootFS,
		&runtime.SecurityProfileRevision, &runtime.NetworkPolicyRevision, &fencingRevision, &runtimeState, &endpoint, &observedAtMillis,
		&runtimeCreatedAt, &runtimeUpdatedAt, &userID, &executionProfile,
	); err != nil {
		return domain.WorkspaceReconciliation{}, err
	}
	if diskBytes <= 0 || desiredRevision <= 0 || workspaceCreatedAt <= 0 || workspaceUpdatedAt < workspaceCreatedAt || cpuCount <= 0 || cpuCount > math.MaxUint16 ||
		pidLimit <= 0 || pidLimit > math.MaxUint32 || fencingRevision <= 0 || idleTimeoutMillis <= 0 || runtimeCreatedAt <= 0 || runtimeUpdatedAt <= 0 {
		return domain.WorkspaceReconciliation{}, domain.ErrInvalid
	}
	workspace.WorkspaceID, workspace.OwnerKey = domain.WorkspaceID(workspaceID), domain.OwnerKey(workspaceOwnerKey)
	workspace.Spec.CodingAgentMode, workspace.Spec.WorkspaceDiskBytes = domain.CodingAgentMode(mode), uint64(diskBytes)
	workspace.DesiredState, workspace.State, workspace.DesiredRevision = domain.WorkspaceDesiredState(desired), domain.WorkspaceState(workspaceState), uint64(desiredRevision)
	workspace.CreatedAt, workspace.UpdatedAt = time.UnixMilli(workspaceCreatedAt).UTC(), time.UnixMilli(workspaceUpdatedAt).UTC()
	runtime.RuntimeID, runtime.OwnerKey, runtime.Driver, runtime.NodeID = domain.RuntimeID(runtimeID), domain.OwnerKey(runtimeOwnerKey), domain.DriverKind(driver), domain.NodeID(nodeID)
	runtime.Resources.CPUCount, runtime.Resources.PIDLimit = uint16(cpuCount), uint32(pidLimit)
	runtime.Resources.IdleTimeout, runtime.FencingRevision = time.Duration(idleTimeoutMillis)*time.Millisecond, uint64(fencingRevision)
	parsedRuntimeState := domain.RuntimeState(runtimeState)
	owner := domain.Owner{TenantID: workspace.TenantID, UserID: userID, ExecutionProfile: executionProfile}
	if workspace.Validate() != nil || owner.Validate() != nil || runtime.Validate() != nil || parsedRuntimeState.Validate() != nil || runtime.TenantID != workspace.TenantID ||
		runtime.OwnerKey != workspace.OwnerKey || owner.ExecutionProfile != workspace.Spec.ExecutionProfile {
		return domain.WorkspaceReconciliation{}, domain.ErrInvalid
	}
	return domain.WorkspaceReconciliation{Workspace: workspace, Owner: owner, Runtime: runtime, RuntimeState: parsedRuntimeState}, nil
}

func validTenant(value string) bool {
	return domain.Owner{TenantID: value, UserID: "validation", ExecutionProfile: "validation"}.Validate() == nil
}
