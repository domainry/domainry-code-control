package runtimecontrol

import (
	"context"
	"time"

	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

func newTestWorkspace(tenantID string, workspaceID domain.WorkspaceID, ownerKey domain.OwnerKey, now time.Time) (domain.Workspace, error) {
	return domain.NewWorkspace(tenantID, workspaceID, ownerKey, domain.WorkspaceSpec{
		DisplayName: "Test Workspace", CodingAgentProvider: "codex-acp", CodingAgentMode: domain.CodingAgentSmartApprove,
		ExecutionProfile: "standard", WorkspaceDiskBytes: 20 << 30,
	}, "fixture_"+string(workspaceID), now)
}

func (repository *SQLRepository) CreateWorkspace(ctx context.Context, workspace domain.Workspace) error {
	statement, arguments, err := query.NewInsertBuilder(repository.renderer, workspaceTable).Columns(workspaceColumns...).Values(workspaceValues(workspace)...).Build()
	if err != nil {
		return err
	}
	_, err = repository.database.ExecContext(ctx, statement, arguments...)
	return err
}

func (repository *SQLRepository) ListWorkspaces(ctx context.Context, tenantID string, ownerKey domain.OwnerKey) ([]domain.Workspace, error) {
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, workspaceTable).Columns(workspaceColumns...).Where(query.And(
		query.Equal("tenant_id", tenantID), query.Equal("owner_key", string(ownerKey)),
	)).OrderBy(query.Ascending("workspace_id")).Build()
	if err != nil {
		return nil, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.Workspace{}
	for rows.Next() {
		item, err := scanWorkspace(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (repository *SQLRepository) RemoveWorkspace(ctx context.Context, tenantID string, ownerKey domain.OwnerKey, workspaceID domain.WorkspaceID) error {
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
