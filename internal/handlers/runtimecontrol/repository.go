package runtimecontrol

import (
	"context"
	"errors"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

var ErrRepositoryForbidden = errors.New("Repository access forbidden")

type RepositoryOperation string

const (
	RepositoryFetch RepositoryOperation = "fetch"
	RepositoryPush  RepositoryOperation = "push"
)

type RepositoryResolutionRequest struct {
	TenantID            string
	UserID              string
	RuntimeID           domain.RuntimeID
	WorkspaceID         domain.WorkspaceID
	RepositoryBindingID string
	BindingRevision     string
	Operation           RepositoryOperation
}

func (value RepositoryResolutionRequest) Validate() error {
	if !ValidTenantID(value.TenantID) || !ValidScopeIdentifier(value.UserID) || value.RuntimeID.Validate() != nil ||
		value.WorkspaceID.Validate() != nil || !ValidScopeIdentifier(value.RepositoryBindingID) ||
		!validResolutionRevision(value.BindingRevision) || value.Operation != RepositoryFetch && value.Operation != RepositoryPush {
		return domain.ErrInvalid
	}
	return nil
}

func validResolutionRevision(value string) bool {
	return len(value) == 71 && value[:7] == "sha256:" && ValidScopeIdentifier(value[7:])
}

type RepositoryResolution struct {
	Request    RepositoryResolutionRequest
	Binding    domain.RepositoryBinding
	Connection domain.GitProviderConnection
}

func (value RepositoryResolution) Validate() error {
	if value.Request.Validate() != nil || value.Binding.Validate() != nil || value.Connection.Validate() != nil ||
		value.Binding.TenantID != value.Request.TenantID || value.Connection.TenantID != value.Request.TenantID ||
		value.Binding.RepositoryBindingID != value.Request.RepositoryBindingID || value.Binding.Revision != value.Request.BindingRevision ||
		value.Binding.ConnectionID != value.Connection.ConnectionID || !value.Binding.Active || !value.Connection.Active ||
		value.Request.Operation == RepositoryPush && value.Binding.Access != domain.RepositoryReadWrite {
		return ErrRepositoryForbidden
	}
	return nil
}

type ResolveRepositoryCapabilities interface {
	ResolveRepository(context.Context, RepositoryResolutionRequest) (RepositoryResolution, error)
}

func ResolveRepository(ctx context.Context, capabilities ResolveRepositoryCapabilities, input RepositoryResolutionRequest) (RepositoryResolution, error) {
	if ctx == nil || capabilities == nil || input.Validate() != nil {
		return RepositoryResolution{}, ErrRepositoryForbidden
	}
	resolved, err := capabilities.ResolveRepository(ctx, input)
	if err != nil || resolved.Validate() != nil {
		return RepositoryResolution{}, ErrRepositoryForbidden
	}
	return resolved, nil
}
