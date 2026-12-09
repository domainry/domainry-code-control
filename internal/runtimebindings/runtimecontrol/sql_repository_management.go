package runtimecontrol

import (
	"context"
	"database/sql"
	"errors"

	ormdriver "github.com/domainry/domainry-orm/driver"
	"github.com/domainry/domainry-orm/query"
	"github.com/domainry/domainry-orm/sqlhost"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
)

type repositoryManagementCommand struct {
	Operation        string
	ResourceID       string
	RequestDigest    string
	ResourceRevision string
}

func (repository *SQLRepository) RepositoryBinding(
	ctx context.Context,
	tenantID string,
	bindingID string,
) (domain.RepositoryBinding, error) {
	if repository == nil || ctx == nil || !handlers.ValidTenantID(tenantID) || !handlers.ValidScopeIdentifier(bindingID) {
		return domain.RepositoryBinding{}, domain.ErrInvalid
	}
	binding, err := repository.loadRepositoryBinding(ctx, repository.database, tenantID, bindingID)
	if err != nil {
		return domain.RepositoryBinding{}, err
	}
	connection, err := repository.loadGitProviderConnection(ctx, repository.database, tenantID, binding.ConnectionID)
	if err != nil {
		return domain.RepositoryBinding{}, err
	}
	if !binding.Active || !connection.Active {
		return domain.RepositoryBinding{}, domain.ErrConflict
	}
	return binding, nil
}

func (repository *SQLRepository) CreateGitProviderConnection(
	ctx context.Context,
	value domain.GitProviderConnection,
	mutation handlers.RepositoryMutation,
) (domain.GitProviderConnection, bool, error) {
	if repository == nil || ctx == nil || value.Validate() != nil || mutation.Validate() != nil ||
		value.TenantID != mutation.TenantID || value.ConnectionID != mutation.ResourceID || value.Revision != mutation.ResourceRevision ||
		mutation.Operation != "git_connection.created" {
		return domain.GitProviderConnection{}, false, domain.ErrInvalid
	}
	transaction, err := repository.profile.BeginWrite(ctx, repository.database)
	if err != nil {
		return domain.GitProviderConnection{}, false, err
	}
	defer transaction.Rollback(ctx)
	replayed, err := repository.repositoryCommandReplay(ctx, transaction, mutation)
	if err != nil {
		return domain.GitProviderConnection{}, false, err
	}
	if replayed {
		existing, loadErr := repository.loadGitProviderConnection(ctx, transaction, value.TenantID, value.ConnectionID)
		return existing, true, loadErr
	}
	statement, arguments, err := query.NewInsertBuilder(repository.renderer, gitConnectionTable).Columns(
		"tenant_id", "connection_id", "provider", "upstream_origin", "credential_secret_id", "credential_grant_id",
		"revision", "active", "created_at_ms", "updated_at_ms",
	).Values(
		value.TenantID, value.ConnectionID, string(value.Provider), value.UpstreamOrigin, value.CredentialSecretID,
		value.CredentialGrantID, value.Revision, value.Active, mutation.OccurredAt.UnixMilli(), mutation.OccurredAt.UnixMilli(),
	).Build()
	if err != nil {
		return domain.GitProviderConnection{}, false, err
	}
	if _, err := transaction.ExecContext(ctx, statement, arguments...); err != nil {
		if repository.profile.ClassifyError(err) == ormdriver.ErrorConstraintViolation {
			return domain.GitProviderConnection{}, false, domain.ErrConflict
		}
		return domain.GitProviderConnection{}, false, err
	}
	if err := repository.insertRepositoryMutation(ctx, transaction, mutation); err != nil {
		return domain.GitProviderConnection{}, false, err
	}
	if err := transaction.Commit(ctx); err != nil {
		return domain.GitProviderConnection{}, false, err
	}
	return value, false, nil
}

func (repository *SQLRepository) CreateRepositoryBinding(
	ctx context.Context,
	value domain.RepositoryBinding,
	mutation handlers.RepositoryMutation,
) (domain.RepositoryBinding, bool, error) {
	if repository == nil || ctx == nil || value.Validate() != nil || mutation.Validate() != nil ||
		value.TenantID != mutation.TenantID || value.RepositoryBindingID != mutation.ResourceID || value.Revision != mutation.ResourceRevision ||
		mutation.Operation != "repository_binding.created" {
		return domain.RepositoryBinding{}, false, domain.ErrInvalid
	}
	transaction, err := repository.profile.BeginWrite(ctx, repository.database)
	if err != nil {
		return domain.RepositoryBinding{}, false, err
	}
	defer transaction.Rollback(ctx)
	replayed, err := repository.repositoryCommandReplay(ctx, transaction, mutation)
	if err != nil {
		return domain.RepositoryBinding{}, false, err
	}
	if replayed {
		existing, loadErr := repository.loadRepositoryBinding(ctx, transaction, value.TenantID, value.RepositoryBindingID)
		return existing, true, loadErr
	}
	connection, err := repository.loadGitProviderConnection(ctx, transaction, value.TenantID, value.ConnectionID)
	if err != nil || value.Active && !connection.Active {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, domain.ErrNotFound) || value.Active && !connection.Active {
			return domain.RepositoryBinding{}, false, domain.ErrConflict
		}
		return domain.RepositoryBinding{}, false, err
	}
	statement, arguments, err := query.NewInsertBuilder(repository.renderer, repositoryBindingTable).Columns(
		"tenant_id", "repository_binding_id", "connection_id", "repository_path", "default_branch", "access",
		"revision", "active", "created_at_ms", "updated_at_ms",
	).Values(
		value.TenantID, value.RepositoryBindingID, value.ConnectionID, value.RepositoryPath, value.DefaultBranch,
		string(value.Access), value.Revision, value.Active, mutation.OccurredAt.UnixMilli(), mutation.OccurredAt.UnixMilli(),
	).Build()
	if err != nil {
		return domain.RepositoryBinding{}, false, err
	}
	if _, err := transaction.ExecContext(ctx, statement, arguments...); err != nil {
		if repository.profile.ClassifyError(err) == ormdriver.ErrorConstraintViolation {
			return domain.RepositoryBinding{}, false, domain.ErrConflict
		}
		return domain.RepositoryBinding{}, false, err
	}
	if err := repository.insertRepositoryMutation(ctx, transaction, mutation); err != nil {
		return domain.RepositoryBinding{}, false, err
	}
	if err := transaction.Commit(ctx); err != nil {
		return domain.RepositoryBinding{}, false, err
	}
	return value, false, nil
}

func (repository *SQLRepository) repositoryCommandReplay(
	ctx context.Context,
	database sqlhost.DBTX,
	mutation handlers.RepositoryMutation,
) (bool, error) {
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, repositoryCommandTable).
		Columns("operation", "resource_id", "request_digest", "resource_revision").Where(query.And(
		query.Equal("tenant_id", mutation.TenantID), query.Equal("user_id", mutation.UserID),
		query.Equal("command_id", mutation.IdempotencyKey),
	)).Build()
	if err != nil {
		return false, err
	}
	var existing repositoryManagementCommand
	err = database.QueryRowContext(ctx, statement, arguments...).Scan(
		&existing.Operation, &existing.ResourceID, &existing.RequestDigest, &existing.ResourceRevision,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if existing.Operation != mutation.Operation || existing.ResourceID != mutation.ResourceID ||
		existing.RequestDigest != mutation.RequestDigest || existing.ResourceRevision != mutation.ResourceRevision {
		return false, domain.ErrIdempotencyConflict
	}
	return true, nil
}

func (repository *SQLRepository) insertRepositoryMutation(
	ctx context.Context,
	database sqlhost.DBTX,
	mutation handlers.RepositoryMutation,
) error {
	statement, arguments, err := query.NewInsertBuilder(repository.renderer, repositoryCommandTable).Columns(
		"tenant_id", "user_id", "command_id", "operation", "resource_id", "request_digest", "resource_revision", "created_at_ms",
	).Values(
		mutation.TenantID, mutation.UserID, mutation.IdempotencyKey, mutation.Operation, mutation.ResourceID,
		mutation.RequestDigest, mutation.ResourceRevision, mutation.OccurredAt.UnixMilli(),
	).Build()
	if err != nil {
		return err
	}
	if _, err := database.ExecContext(ctx, statement, arguments...); err != nil {
		return err
	}
	statement, arguments, err = query.NewInsertBuilder(repository.renderer, repositoryAuditTable).Columns(
		"event_id", "tenant_id", "user_id", "authorization_revision", "operation", "resource_id", "resource_revision", "occurred_at_ms",
	).Values(
		mutation.EventID, mutation.TenantID, mutation.UserID, mutation.AuthorizationRevision, mutation.Operation,
		mutation.ResourceID, mutation.ResourceRevision, mutation.OccurredAt.UnixMilli(),
	).Build()
	if err != nil {
		return err
	}
	_, err = database.ExecContext(ctx, statement, arguments...)
	return err
}

func (repository *SQLRepository) loadGitProviderConnection(
	ctx context.Context,
	database sqlhost.DBTX,
	tenantID string,
	connectionID string,
) (domain.GitProviderConnection, error) {
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, gitConnectionTable).Columns(
		"tenant_id", "connection_id", "provider", "upstream_origin", "credential_secret_id", "credential_grant_id", "revision", "active",
	).Where(query.And(query.Equal("tenant_id", tenantID), query.Equal("connection_id", connectionID))).Build()
	if err != nil {
		return domain.GitProviderConnection{}, err
	}
	var value domain.GitProviderConnection
	var provider string
	err = database.QueryRowContext(ctx, statement, arguments...).Scan(
		&value.TenantID, &value.ConnectionID, &provider, &value.UpstreamOrigin, &value.CredentialSecretID,
		&value.CredentialGrantID, &value.Revision, &value.Active,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.GitProviderConnection{}, domain.ErrNotFound
	}
	value.Provider = domain.GitProvider(provider)
	if err != nil || value.Validate() != nil || value.TenantID != tenantID || value.ConnectionID != connectionID {
		if err != nil {
			return domain.GitProviderConnection{}, err
		}
		return domain.GitProviderConnection{}, domain.ErrObservationDrift
	}
	return value, nil
}

func (repository *SQLRepository) loadRepositoryBinding(
	ctx context.Context,
	database sqlhost.DBTX,
	tenantID string,
	bindingID string,
) (domain.RepositoryBinding, error) {
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, repositoryBindingTable).Columns(
		"tenant_id", "repository_binding_id", "connection_id", "repository_path", "default_branch", "access", "revision", "active",
	).Where(query.And(query.Equal("tenant_id", tenantID), query.Equal("repository_binding_id", bindingID))).Build()
	if err != nil {
		return domain.RepositoryBinding{}, err
	}
	var value domain.RepositoryBinding
	var access string
	err = database.QueryRowContext(ctx, statement, arguments...).Scan(
		&value.TenantID, &value.RepositoryBindingID, &value.ConnectionID, &value.RepositoryPath, &value.DefaultBranch,
		&access, &value.Revision, &value.Active,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RepositoryBinding{}, domain.ErrNotFound
	}
	value.Access = domain.RepositoryAccess(access)
	if err != nil || value.Validate() != nil || value.TenantID != tenantID || value.RepositoryBindingID != bindingID {
		if err != nil {
			return domain.RepositoryBinding{}, err
		}
		return domain.RepositoryBinding{}, domain.ErrObservationDrift
	}
	return value, nil
}

var _ handlers.CreateGitConnectionCapabilities = (*SQLRepository)(nil)
var _ handlers.CreateRepositoryBindingCapabilities = (*SQLRepository)(nil)
