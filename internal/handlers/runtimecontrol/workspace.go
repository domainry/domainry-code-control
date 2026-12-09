package runtimecontrol

import (
	"context"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

type CreateWorkspaceCapabilities interface {
	CreateWorkspace(context.Context, domain.Workspace) error
}

func CreateWorkspace(ctx context.Context, capabilities CreateWorkspaceCapabilities, workspace domain.Workspace) error {
	if ctx == nil || capabilities == nil || workspace.Validate() != nil {
		return domain.ErrInvalid
	}
	return capabilities.CreateWorkspace(ctx, workspace)
}

type RemoveWorkspaceCapabilities interface {
	RemoveWorkspace(context.Context, string, domain.OwnerKey, domain.WorkspaceID) error
}

func RemoveWorkspace(ctx context.Context, capabilities RemoveWorkspaceCapabilities, tenantID string, ownerKey domain.OwnerKey, workspaceID domain.WorkspaceID) error {
	if ctx == nil || capabilities == nil || (domain.Owner{TenantID: tenantID, UserID: "validation", ExecutionProfile: "validation"}).Validate() != nil ||
		ownerKey.Validate() != nil || workspaceID.Validate() != nil {
		return domain.ErrInvalid
	}
	return capabilities.RemoveWorkspace(ctx, tenantID, ownerKey, workspaceID)
}
