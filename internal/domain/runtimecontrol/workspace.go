package runtimecontrol

import (
	"crypto/sha256"
	"encoding/hex"
	"path"
	"strconv"
	"strings"
	"time"
)

type WorkspaceID string

func (value WorkspaceID) Validate() error {
	if !validIdentifier(string(value)) || len(value) > 128 {
		return ErrInvalid
	}
	for _, character := range value {
		if character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' || character == '-' || character == '_' {
			continue
		}
		return ErrInvalid
	}
	return nil
}

type WorkspaceState string

const (
	WorkspacePending     WorkspaceState = "pending"
	WorkspaceStarting    WorkspaceState = "starting"
	WorkspaceReady       WorkspaceState = "ready"
	WorkspaceStopping    WorkspaceState = "stopping"
	WorkspaceStopped     WorkspaceState = "stopped"
	WorkspaceSleeping    WorkspaceState = "sleeping"
	WorkspaceUnavailable WorkspaceState = "unavailable"
	WorkspaceFailed      WorkspaceState = "failed"
	WorkspaceDeleting    WorkspaceState = "deleting"
)

func (value WorkspaceState) Validate() error {
	switch value {
	case WorkspacePending, WorkspaceStarting, WorkspaceReady, WorkspaceStopping, WorkspaceStopped, WorkspaceSleeping, WorkspaceUnavailable, WorkspaceFailed, WorkspaceDeleting:
		return nil
	default:
		return ErrInvalid
	}
}

type WorkspaceDesiredState string

const (
	WorkspaceDesiredReady    WorkspaceDesiredState = "ready"
	WorkspaceDesiredStopped  WorkspaceDesiredState = "stopped"
	WorkspaceDesiredSleeping WorkspaceDesiredState = "sleeping"
	WorkspaceDesiredDeleted  WorkspaceDesiredState = "deleted"
)

func (value WorkspaceDesiredState) Validate() error {
	switch value {
	case WorkspaceDesiredReady, WorkspaceDesiredStopped, WorkspaceDesiredSleeping, WorkspaceDesiredDeleted:
		return nil
	default:
		return ErrInvalid
	}
}

type CodingAgentMode string

const (
	CodingAgentAuto         CodingAgentMode = "auto"
	CodingAgentApprove      CodingAgentMode = "approve"
	CodingAgentSmartApprove CodingAgentMode = "smart_approve"
)

func (value CodingAgentMode) Validate() error {
	switch value {
	case CodingAgentAuto, CodingAgentApprove, CodingAgentSmartApprove:
		return nil
	default:
		return ErrInvalid
	}
}

type WorkspaceSpec struct {
	DisplayName         string
	CodingAgentProvider string
	CodingAgentMode     CodingAgentMode
	RequestedModelID    string
	ExecutionProfile    string
	WorkspaceDiskBytes  uint64
	RepositoryBindingID string
	EnvironmentID       string
	BudgetID            string
}

func (value WorkspaceSpec) Validate() error {
	if !validText(value.DisplayName, 1, 128) || !validIdentifier(value.CodingAgentProvider) || len(value.CodingAgentProvider) > 128 ||
		value.CodingAgentMode.Validate() != nil || !validIdentifier(value.ExecutionProfile) || value.WorkspaceDiskBytes == 0 ||
		value.WorkspaceDiskBytes > uint64(MaxVolumeBytes) || !validOptionalText(value.RequestedModelID, 256) ||
		!validOptionalIdentifier(value.RepositoryBindingID) || !validOptionalIdentifier(value.EnvironmentID) || !validOptionalIdentifier(value.BudgetID) {
		return ErrInvalid
	}
	return nil
}

func (value WorkspaceSpec) PolicyRevision() (string, error) {
	if value.Validate() != nil {
		return "", ErrInvalid
	}
	parts := []string{
		value.CodingAgentProvider, string(value.CodingAgentMode), value.RequestedModelID, value.ExecutionProfile,
		strconv.FormatUint(value.WorkspaceDiskBytes, 10), value.RepositoryBindingID, value.EnvironmentID, value.BudgetID,
	}
	hash := sha256.New()
	for _, part := range parts {
		_, _ = hash.Write([]byte(strconv.Itoa(len(part))))
		_, _ = hash.Write([]byte{':'})
		_, _ = hash.Write([]byte(part))
		_, _ = hash.Write([]byte{'\n'})
	}
	return "sha256:" + hex.EncodeToString(hash.Sum(nil)), nil
}

type Workspace struct {
	TenantID              string
	WorkspaceID           WorkspaceID
	OwnerKey              OwnerKey
	Spec                  WorkspaceSpec
	RelativePath          string
	DesiredState          WorkspaceDesiredState
	State                 WorkspaceState
	PolicyRevision        string
	AppliedPolicyRevision string
	DesiredRevision       uint64
	DesiredCommandID      string
	DeleteData            bool
	LastErrorCode         string
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type WorkspaceReconciliation struct {
	Workspace    Workspace
	Owner        Owner
	Runtime      RuntimeSpec
	RuntimeState RuntimeState
}

func (value WorkspaceReconciliation) Validate() error {
	if value.Workspace.Validate() != nil || value.Owner.Validate() != nil || value.Runtime.Validate() != nil || value.RuntimeState.Validate() != nil ||
		value.Workspace.TenantID != value.Owner.TenantID || value.Runtime.TenantID != value.Owner.TenantID ||
		value.Workspace.OwnerKey != value.Runtime.OwnerKey || value.Workspace.Spec.ExecutionProfile != value.Owner.ExecutionProfile {
		return ErrInvalid
	}
	return nil
}

func NewWorkspace(tenantID string, workspaceID WorkspaceID, ownerKey OwnerKey, spec WorkspaceSpec, commandID string, now time.Time) (Workspace, error) {
	policyRevision, err := spec.PolicyRevision()
	if err != nil {
		return Workspace{}, err
	}
	value := Workspace{
		TenantID: tenantID, WorkspaceID: workspaceID, OwnerKey: ownerKey, Spec: spec,
		RelativePath: path.Join("/workspaces", string(workspaceID)), DesiredState: WorkspaceDesiredReady, State: WorkspacePending,
		PolicyRevision: policyRevision, DesiredRevision: 1, DesiredCommandID: commandID,
		CreatedAt: now.UTC(), UpdatedAt: now.UTC(),
	}
	if err := value.Validate(); err != nil {
		return Workspace{}, err
	}
	return value, nil
}

func (value Workspace) Validate() error {
	expectedPath := "/workspaces/" + string(value.WorkspaceID)
	if !validIdentifier(value.TenantID) || value.WorkspaceID.Validate() != nil || value.OwnerKey.Validate() != nil || value.Spec.Validate() != nil ||
		value.DesiredState.Validate() != nil || value.State.Validate() != nil || value.CreatedAt.IsZero() || value.UpdatedAt.Before(value.CreatedAt) ||
		value.RelativePath != expectedPath || path.Clean(value.RelativePath) != value.RelativePath || strings.Contains(value.RelativePath, "..") ||
		value.DesiredRevision == 0 || !validIdentifier(value.DesiredCommandID) || !validPolicyRevision(value.PolicyRevision) ||
		value.AppliedPolicyRevision != "" && !validPolicyRevision(value.AppliedPolicyRevision) ||
		value.LastErrorCode != "" && !validIdentifier(value.LastErrorCode) {
		return ErrInvalid
	}
	return nil
}

func (value Workspace) Request(desired WorkspaceDesiredState, state WorkspaceState, commandID string, deleteData bool, now time.Time) (Workspace, error) {
	if value.Validate() != nil || desired.Validate() != nil || state.Validate() != nil || !validIdentifier(commandID) || now.IsZero() || now.UTC().Before(value.UpdatedAt) {
		return Workspace{}, ErrInvalid
	}
	value.DesiredState = desired
	value.State = state
	value.DesiredRevision++
	value.DesiredCommandID = commandID
	value.DeleteData = deleteData
	value.LastErrorCode = ""
	value.UpdatedAt = now.UTC()
	return value, value.Validate()
}

func (value Workspace) Observe(state WorkspaceState, appliedPolicyRevision, errorCode string, now time.Time) (Workspace, error) {
	if value.Validate() != nil || state.Validate() != nil || now.IsZero() || now.UTC().Before(value.UpdatedAt) ||
		appliedPolicyRevision != "" && !validPolicyRevision(appliedPolicyRevision) || errorCode != "" && !validIdentifier(errorCode) {
		return Workspace{}, ErrInvalid
	}
	value.State = state
	value.AppliedPolicyRevision = appliedPolicyRevision
	value.LastErrorCode = errorCode
	value.UpdatedAt = now.UTC()
	return value, value.Validate()
}

func validPolicyRevision(value string) bool {
	hash, found := strings.CutPrefix(value, "sha256:")
	if !found || len(hash) != sha256.Size*2 {
		return false
	}
	_, err := hex.DecodeString(hash)
	return err == nil && hash == strings.ToLower(hash)
}

func validText(value string, minimum, maximum int) bool {
	return value == strings.TrimSpace(value) && len(value) >= minimum && len(value) <= maximum && !strings.ContainsAny(value, "\x00\r\n")
}

func validOptionalText(value string, maximum int) bool {
	return value == "" || validText(value, 1, maximum)
}

func validOptionalIdentifier(value string) bool {
	return value == "" || validIdentifier(value)
}
