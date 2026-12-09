package runtimecontrol

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

func (repository *SQLRepository) CreateWorkspace(ctx context.Context, workspace domain.Workspace) (returnedErr error) {
	if repository == nil || ctx == nil || workspace.Validate() != nil {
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
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, ownerTable).Columns("owner_key").Where(query.And(
		query.Equal("tenant_id", workspace.TenantID), query.Equal("owner_key", string(workspace.OwnerKey)),
	)).Build()
	if err != nil {
		return err
	}
	var ownerKey string
	if err := transaction.QueryRowContext(ctx, statement, arguments...).Scan(&ownerKey); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrInvalid
		}
		return err
	}
	statement, arguments, err = query.NewInsertBuilder(repository.renderer, workspaceTable).Columns(
		"tenant_id", "workspace_id", "owner_key", "relative_path", "state", "created_at_ms", "updated_at_ms",
	).Values(
		workspace.TenantID, string(workspace.WorkspaceID), string(workspace.OwnerKey), workspace.RelativePath, string(workspace.State),
		workspace.CreatedAt.UTC().UnixMilli(), workspace.UpdatedAt.UTC().UnixMilli(),
	).Build()
	if err != nil {
		return err
	}
	if _, err := transaction.ExecContext(ctx, statement, arguments...); err != nil {
		return err
	}
	return transaction.Commit(ctx)
}

func (repository *SQLRepository) ListWorkspaces(ctx context.Context, tenantID string, ownerKey domain.OwnerKey) ([]domain.Workspace, error) {
	if repository == nil || ctx == nil || !validTenant(tenantID) || ownerKey.Validate() != nil {
		return nil, domain.ErrInvalid
	}
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, workspaceTable).Columns(
		"tenant_id", "workspace_id", "owner_key", "relative_path", "state", "created_at_ms", "updated_at_ms",
	).Where(query.And(query.Equal("tenant_id", tenantID), query.Equal("owner_key", string(ownerKey)))).
		OrderBy(query.Ascending("created_at_ms"), query.Ascending("workspace_id")).Build()
	if err != nil {
		return nil, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.Workspace, 0)
	for rows.Next() {
		var value domain.Workspace
		var workspaceID, owner, state string
		var createdAt, updatedAt int64
		if err := rows.Scan(&value.TenantID, &workspaceID, &owner, &value.RelativePath, &state, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		value.WorkspaceID, value.OwnerKey, value.State = domain.WorkspaceID(workspaceID), domain.OwnerKey(owner), domain.WorkspaceState(state)
		value.CreatedAt, value.UpdatedAt = time.UnixMilli(createdAt).UTC(), time.UnixMilli(updatedAt).UTC()
		if value.Validate() != nil || value.TenantID != tenantID || value.OwnerKey != ownerKey {
			return nil, domain.ErrInvalid
		}
		items = append(items, value)
	}
	return items, rows.Err()
}

func (repository *SQLRepository) RemoveWorkspace(ctx context.Context, tenantID string, ownerKey domain.OwnerKey, workspaceID domain.WorkspaceID) error {
	if repository == nil || ctx == nil || !validTenant(tenantID) || ownerKey.Validate() != nil || workspaceID.Validate() != nil {
		return domain.ErrInvalid
	}
	statement, arguments, err := query.NewDeleteBuilder(repository.renderer, workspaceTable).Where(query.And(
		query.Equal("tenant_id", tenantID), query.Equal("owner_key", string(ownerKey)), query.Equal("workspace_id", string(workspaceID)),
	)).Build()
	if err != nil {
		return err
	}
	result, err := repository.database.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return domain.ErrInvalid
	}
	return nil
}

func validTenant(value string) bool {
	return domain.Owner{TenantID: value, UserID: "validation", ExecutionProfile: "validation"}.Validate() == nil
}
