package runtimecontrol

import (
	"path"
	"strings"
	"time"
)

type WorkspaceID string

func (value WorkspaceID) Validate() error {
	if !validIdentifier(string(value)) {
		return ErrInvalid
	}
	return nil
}

type WorkspaceState string

const (
	WorkspaceActive   WorkspaceState = "active"
	WorkspaceDeleting WorkspaceState = "deleting"
)

func (value WorkspaceState) Validate() error {
	switch value {
	case WorkspaceActive, WorkspaceDeleting:
		return nil
	default:
		return ErrInvalid
	}
}

type Workspace struct {
	TenantID     string
	WorkspaceID  WorkspaceID
	OwnerKey     OwnerKey
	RelativePath string
	State        WorkspaceState
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewWorkspace(tenantID string, workspaceID WorkspaceID, ownerKey OwnerKey, now time.Time) (Workspace, error) {
	value := Workspace{
		TenantID: tenantID, WorkspaceID: workspaceID, OwnerKey: ownerKey,
		RelativePath: path.Join("/workspaces", string(workspaceID)), State: WorkspaceActive,
		CreatedAt: now.UTC(), UpdatedAt: now.UTC(),
	}
	if err := value.Validate(); err != nil {
		return Workspace{}, err
	}
	return value, nil
}

func (value Workspace) Validate() error {
	expectedPath := "/workspaces/" + string(value.WorkspaceID)
	if !validIdentifier(value.TenantID) || value.WorkspaceID.Validate() != nil || value.OwnerKey.Validate() != nil ||
		value.State.Validate() != nil || value.CreatedAt.IsZero() || value.UpdatedAt.Before(value.CreatedAt) ||
		value.RelativePath != expectedPath || path.Clean(value.RelativePath) != value.RelativePath ||
		strings.Contains(value.RelativePath, "..") {
		return ErrInvalid
	}
	return nil
}

func (value Workspace) MarkDeleting(now time.Time) (Workspace, error) {
	if value.Validate() != nil || value.State != WorkspaceActive || now.IsZero() || now.UTC().Before(value.UpdatedAt) {
		return Workspace{}, ErrInvalid
	}
	value.State = WorkspaceDeleting
	value.UpdatedAt = now.UTC()
	return value, nil
}
