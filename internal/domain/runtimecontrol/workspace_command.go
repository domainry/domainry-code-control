package runtimecontrol

import "time"

type WorkspaceCommandKind string

const (
	WorkspaceCommandCreate WorkspaceCommandKind = "create"
	WorkspaceCommandStart  WorkspaceCommandKind = "start"
	WorkspaceCommandStop   WorkspaceCommandKind = "stop"
	WorkspaceCommandSleep  WorkspaceCommandKind = "sleep"
	WorkspaceCommandResume WorkspaceCommandKind = "resume"
	WorkspaceCommandDelete WorkspaceCommandKind = "delete"
)

func (value WorkspaceCommandKind) Validate() error {
	switch value {
	case WorkspaceCommandCreate, WorkspaceCommandStart, WorkspaceCommandStop, WorkspaceCommandSleep, WorkspaceCommandResume, WorkspaceCommandDelete:
		return nil
	default:
		return ErrInvalid
	}
}

type WorkspaceCommandRecord struct {
	TenantID      string
	UserID        string
	CommandID     string
	WorkspaceID   WorkspaceID
	Kind          WorkspaceCommandKind
	RequestDigest string
	ObservedState WorkspaceState
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (value WorkspaceCommandRecord) Validate() error {
	if !validIdentifier(value.TenantID) || !validIdentifier(value.UserID) || !validIdentifier(value.CommandID) || value.WorkspaceID.Validate() != nil ||
		value.Kind.Validate() != nil || !validPolicyRevision(value.RequestDigest) || value.ObservedState.Validate() != nil ||
		value.CreatedAt.IsZero() || value.UpdatedAt.Before(value.CreatedAt) {
		return ErrInvalid
	}
	return nil
}
