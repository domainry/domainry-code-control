package runtimecontrol

import (
	"context"
	"database/sql"
	"errors"

	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
)

func (repository *SQLRepository) ResolveRepository(
	ctx context.Context,
	input handlers.RepositoryResolutionRequest,
) (handlers.RepositoryResolution, error) {
	if repository == nil || ctx == nil || input.Validate() != nil {
		return handlers.RepositoryResolution{}, domain.ErrInvalid
	}
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, workspaceTable).Alias("w").Projections(
		qualified("w", "tenant_id"), qualified("o", "user_id"), qualified("r", "runtime_id"), qualified("w", "workspace_id"),
		qualified("b", "repository_binding_id"), qualified("b", "connection_id"), qualified("b", "repository_path"),
		qualified("b", "default_branch"), qualified("b", "access"), qualified("b", "revision"), qualified("b", "active"),
		qualified("c", "provider"), qualified("c", "upstream_origin"), qualified("c", "credential_secret_id"),
		qualified("c", "credential_grant_id"), qualified("c", "revision"), qualified("c", "active"),
	).Join(
		ownerWorkspaceJoin("w", "o"), runtimeWorkspaceJoin("w", "r"),
		query.InnerJoin(repositoryBindingTable, "b", query.And(
			query.EqualExpressions(query.QualifiedColumn("w", "tenant_id"), query.QualifiedColumn("b", "tenant_id")),
			query.EqualExpressions(query.QualifiedColumn("w", "repository_binding_id"), query.QualifiedColumn("b", "repository_binding_id")),
		)),
		query.InnerJoin(gitConnectionTable, "c", query.And(
			query.EqualExpressions(query.QualifiedColumn("b", "tenant_id"), query.QualifiedColumn("c", "tenant_id")),
			query.EqualExpressions(query.QualifiedColumn("b", "connection_id"), query.QualifiedColumn("c", "connection_id")),
		)),
	).Where(query.And(
		query.EqualValue(query.QualifiedColumn("w", "tenant_id"), input.TenantID),
		query.EqualValue(query.QualifiedColumn("o", "user_id"), input.UserID),
		query.EqualValue(query.QualifiedColumn("r", "runtime_id"), string(input.RuntimeID)),
		query.EqualValue(query.QualifiedColumn("w", "workspace_id"), string(input.WorkspaceID)),
		query.EqualValue(query.QualifiedColumn("w", "state"), string(domain.WorkspaceReady)),
		query.EqualValue(query.QualifiedColumn("r", "state"), string(domain.StateReady)),
		query.EqualValue(query.QualifiedColumn("b", "repository_binding_id"), input.RepositoryBindingID),
		query.EqualValue(query.QualifiedColumn("b", "revision"), input.BindingRevision),
		query.EqualValue(query.QualifiedColumn("b", "active"), true),
		query.EqualValue(query.QualifiedColumn("c", "active"), true),
	)).Limit(2).Build()
	if err != nil {
		return handlers.RepositoryResolution{}, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return handlers.RepositoryResolution{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return handlers.RepositoryResolution{}, err
		}
		return handlers.RepositoryResolution{}, domain.ErrNotFound
	}
	var resolved handlers.RepositoryResolution
	var tenantID, userID, runtimeID, workspaceID string
	var bindingID, connectionID, provider, access string
	if err := rows.Scan(
		&tenantID, &userID, &runtimeID, &workspaceID,
		&bindingID, &connectionID, &resolved.Binding.RepositoryPath, &resolved.Binding.DefaultBranch,
		&access, &resolved.Binding.Revision, &resolved.Binding.Active,
		&provider, &resolved.Connection.UpstreamOrigin, &resolved.Connection.CredentialSecretID,
		&resolved.Connection.CredentialGrantID, &resolved.Connection.Revision, &resolved.Connection.Active,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return handlers.RepositoryResolution{}, domain.ErrNotFound
		}
		return handlers.RepositoryResolution{}, err
	}
	if rows.Next() {
		return handlers.RepositoryResolution{}, domain.ErrObservationDrift
	}
	resolved.Request = input
	resolved.Binding.TenantID, resolved.Binding.RepositoryBindingID, resolved.Binding.ConnectionID = tenantID, bindingID, connectionID
	resolved.Binding.Access = domain.RepositoryAccess(access)
	resolved.Connection.TenantID, resolved.Connection.ConnectionID = tenantID, connectionID
	resolved.Connection.Provider = domain.GitProvider(provider)
	if tenantID != input.TenantID || userID != input.UserID || runtimeID != string(input.RuntimeID) || workspaceID != string(input.WorkspaceID) || resolved.Validate() != nil {
		return handlers.RepositoryResolution{}, domain.ErrObservationDrift
	}
	return resolved, rows.Err()
}

var _ handlers.ResolveRepositoryCapabilities = (*SQLRepository)(nil)
