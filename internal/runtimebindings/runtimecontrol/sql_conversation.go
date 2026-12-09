package runtimecontrol

import (
	"context"
	"database/sql"
	"errors"

	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
)

func (repository *SQLRepository) ResolveConversationRuntime(
	ctx context.Context,
	tenantID string,
	userID string,
	workspaceID domain.WorkspaceID,
) (handlers.ConversationRuntime, error) {
	input := handlers.ConversationRuntime{TenantID: tenantID, UserID: userID, WorkspaceID: workspaceID, RuntimeID: "validation"}
	if repository == nil || ctx == nil || input.Validate() != nil {
		return handlers.ConversationRuntime{}, domain.ErrInvalid
	}
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, workspaceTable).Alias("w").Projections(
		qualified("w", "tenant_id"), qualified("o", "user_id"), qualified("w", "workspace_id"), qualified("r", "runtime_id"),
	).Join(ownerWorkspaceJoin("w", "o"), runtimeWorkspaceJoin("w", "r")).Where(query.And(
		query.EqualValue(query.QualifiedColumn("w", "tenant_id"), tenantID),
		query.EqualValue(query.QualifiedColumn("w", "workspace_id"), string(workspaceID)),
		query.EqualValue(query.QualifiedColumn("w", "state"), string(domain.WorkspaceActive)),
		query.EqualValue(query.QualifiedColumn("o", "user_id"), userID),
		query.EqualValue(query.QualifiedColumn("r", "state"), string(domain.StateReady)),
	)).Limit(2).Build()
	if err != nil {
		return handlers.ConversationRuntime{}, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return handlers.ConversationRuntime{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return handlers.ConversationRuntime{}, err
		}
		return handlers.ConversationRuntime{}, handlers.ErrConversationRuntimeNotFound
	}
	var resolved handlers.ConversationRuntime
	var workspace, runtime string
	if err := rows.Scan(&resolved.TenantID, &resolved.UserID, &workspace, &runtime); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return handlers.ConversationRuntime{}, handlers.ErrConversationRuntimeNotFound
		}
		return handlers.ConversationRuntime{}, err
	}
	resolved.WorkspaceID, resolved.RuntimeID = domain.WorkspaceID(workspace), domain.RuntimeID(runtime)
	if rows.Next() || resolved.Validate() != nil || resolved.TenantID != tenantID || resolved.UserID != userID || resolved.WorkspaceID != workspaceID {
		return handlers.ConversationRuntime{}, domain.ErrObservationDrift
	}
	if err := rows.Err(); err != nil {
		return handlers.ConversationRuntime{}, err
	}
	return resolved, nil
}

var _ handlers.ResolveConversationRuntimeCapabilities = (*SQLRepository)(nil)
