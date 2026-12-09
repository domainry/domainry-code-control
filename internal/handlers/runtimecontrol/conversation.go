package runtimecontrol

import (
	"context"
	"errors"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

var (
	ErrConversationRuntimeNotFound = errors.New("conversation Runtime was not found")
	ErrConversationRuntimeWaking   = errors.New("conversation Runtime is waking")
)

type ConversationRuntime struct {
	TenantID    string
	UserID      string
	WorkspaceID domain.WorkspaceID
	RuntimeID   domain.RuntimeID
}

func (value ConversationRuntime) Validate() error {
	owner := domain.Owner{TenantID: value.TenantID, UserID: value.UserID, ExecutionProfile: "conversation"}
	if owner.Validate() != nil || value.WorkspaceID.Validate() != nil || value.RuntimeID.Validate() != nil {
		return domain.ErrInvalid
	}
	return nil
}

type ResolveConversationRuntimeCapabilities interface {
	ResolveConversationRuntime(context.Context, string, string, domain.WorkspaceID) (ConversationRuntime, error)
}

func ResolveConversationRuntime(
	ctx context.Context,
	capabilities ResolveConversationRuntimeCapabilities,
	tenantID string,
	userID string,
	workspaceID domain.WorkspaceID,
) (ConversationRuntime, error) {
	input := ConversationRuntime{TenantID: tenantID, UserID: userID, WorkspaceID: workspaceID, RuntimeID: "validation"}
	if ctx == nil || capabilities == nil || input.Validate() != nil {
		return ConversationRuntime{}, domain.ErrInvalid
	}
	resolved, err := capabilities.ResolveConversationRuntime(ctx, tenantID, userID, workspaceID)
	if err != nil {
		return ConversationRuntime{}, err
	}
	if resolved.Validate() != nil || resolved.TenantID != tenantID || resolved.UserID != userID || resolved.WorkspaceID != workspaceID {
		return ConversationRuntime{}, domain.ErrObservationDrift
	}
	return resolved, nil
}
