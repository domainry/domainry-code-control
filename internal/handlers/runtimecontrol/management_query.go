package runtimecontrol

import (
	"context"
	"errors"
	"strings"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

const (
	DefaultManagementPageSize = 25
	MaxManagementPageSize     = 100
)

type ManagementPage struct {
	Number int
	Size   int
}

func (value ManagementPage) Validate() error {
	if value.Number < 1 || value.Number > 100_000 || value.Size < 1 || value.Size > MaxManagementPageSize {
		return domain.ErrInvalid
	}
	return nil
}

func (value ManagementPage) Offset() int { return (value.Number - 1) * value.Size }

type ManagementSort struct {
	Field     string
	Direction string
}

func (value ManagementSort) Validate(allowed map[string]struct{}) error {
	if _, ok := allowed[value.Field]; !ok || value.Direction != "asc" && value.Direction != "desc" {
		return domain.ErrInvalid
	}
	return nil
}

type RuntimeManagementQuery struct {
	TenantID         string
	Page             ManagementPage
	Sort             ManagementSort
	State            domain.RuntimeState
	Driver           domain.DriverKind
	UserID           string
	ExecutionProfile string
}

func (value RuntimeManagementQuery) Validate() error {
	if !ValidTenantID(value.TenantID) || value.Page.Validate() != nil || value.Sort.Validate(map[string]struct{}{
		"updated_at": {}, "created_at": {}, "state": {}, "user_id": {},
	}) != nil {
		return domain.ErrInvalid
	}
	if value.State != "" && value.State.Validate() != nil || value.Driver != "" && value.Driver.Validate() != nil ||
		value.UserID != "" && !ValidScopeIdentifier(value.UserID) || value.ExecutionProfile != "" && !ValidScopeIdentifier(value.ExecutionProfile) {
		return domain.ErrInvalid
	}
	return nil
}

type RuntimeManagementItem struct {
	RuntimeID               domain.RuntimeID
	UserID                  string
	ExecutionProfile        string
	Driver                  domain.DriverKind
	NodeID                  domain.NodeID
	ImageReference          string
	ImageDigest             string
	CPUCount                uint16
	MemoryBytes             int64
	VolumeBytes             int64
	PIDLimit                uint32
	IdleTimeout             time.Duration
	ReadOnlyRootFS          bool
	SecurityProfileRevision string
	NetworkPolicyRevision   string
	FencingRevision         uint64
	State                   domain.RuntimeState
	ObservedAt              time.Time
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

func (value RuntimeManagementItem) Validate() error {
	if value.RuntimeID.Validate() != nil || !ValidScopeIdentifier(value.UserID) || !ValidScopeIdentifier(value.ExecutionProfile) ||
		value.Driver.Validate() != nil || value.NodeID.Validate() != nil ||
		(domain.Image{Reference: value.ImageReference, Digest: value.ImageDigest}).Validate() != nil ||
		(domain.ResourceProfile{CPUCount: value.CPUCount, MemoryBytes: value.MemoryBytes, VolumeBytes: value.VolumeBytes,
			PIDLimit: value.PIDLimit, IdleTimeout: value.IdleTimeout, ReadOnlyRootFS: value.ReadOnlyRootFS}).Validate() != nil ||
		!ValidScopeIdentifier(value.SecurityProfileRevision) || !ValidScopeIdentifier(value.NetworkPolicyRevision) ||
		value.FencingRevision == 0 || value.State.Validate() != nil || value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() {
		return domain.ErrInvalid
	}
	if value.Driver == domain.DriverRemoteDocker && value.NodeID == "" || value.Driver != domain.DriverRemoteDocker && value.NodeID != "" {
		return domain.ErrInvalid
	}
	if value.State == domain.StateReady && value.ObservedAt.IsZero() || !value.ObservedAt.IsZero() && value.ObservedAt.Before(value.CreatedAt) {
		return domain.ErrInvalid
	}
	return nil
}

type RuntimeManagementPage struct {
	Items []RuntimeManagementItem
	Page  ManagementPage
	Total int64
}

type ListRuntimeManagementCapabilities interface {
	ListRuntimeManagement(context.Context, RuntimeManagementQuery) (RuntimeManagementPage, error)
}

func ListRuntimeManagement(ctx context.Context, capabilities ListRuntimeManagementCapabilities, query RuntimeManagementQuery) (RuntimeManagementPage, error) {
	if ctx == nil || capabilities == nil || query.Validate() != nil {
		return RuntimeManagementPage{}, domain.ErrInvalid
	}
	page, err := capabilities.ListRuntimeManagement(ctx, query)
	if err != nil {
		return RuntimeManagementPage{}, err
	}
	if page.Page != query.Page || page.Total < 0 || int64(len(page.Items)) > int64(query.Page.Size) {
		return RuntimeManagementPage{}, errors.New("runtime management projection is invalid")
	}
	for _, item := range page.Items {
		if item.Validate() != nil {
			return RuntimeManagementPage{}, errors.New("runtime management projection is invalid")
		}
	}
	return page, nil
}

type WorkspaceManagementQuery struct {
	TenantID         string
	Page             ManagementPage
	Sort             ManagementSort
	State            domain.WorkspaceState
	RuntimeID        domain.RuntimeID
	UserID           string
	ExecutionProfile string
}

func (value WorkspaceManagementQuery) Validate() error {
	if !ValidTenantID(value.TenantID) || value.Page.Validate() != nil || value.Sort.Validate(map[string]struct{}{
		"updated_at": {}, "created_at": {}, "state": {}, "user_id": {},
	}) != nil {
		return domain.ErrInvalid
	}
	if value.State != "" && value.State.Validate() != nil || value.RuntimeID != "" && value.RuntimeID.Validate() != nil || value.UserID != "" && !ValidScopeIdentifier(value.UserID) ||
		value.ExecutionProfile != "" && !ValidScopeIdentifier(value.ExecutionProfile) {
		return domain.ErrInvalid
	}
	return nil
}

type WorkspaceManagementItem struct {
	WorkspaceID      domain.WorkspaceID
	RuntimeID        domain.RuntimeID
	UserID           string
	ExecutionProfile string
	RelativePath     string
	State            domain.WorkspaceState
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (value WorkspaceManagementItem) Validate() error {
	workspace := domain.Workspace{
		TenantID: "validation", WorkspaceID: value.WorkspaceID, OwnerKey: "validation", RelativePath: value.RelativePath,
		State: value.State, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt,
	}
	if workspace.Validate() != nil || value.RuntimeID.Validate() != nil || !ValidScopeIdentifier(value.UserID) ||
		!ValidScopeIdentifier(value.ExecutionProfile) {
		return domain.ErrInvalid
	}
	return nil
}

type WorkspaceManagementPage struct {
	Items []WorkspaceManagementItem
	Page  ManagementPage
	Total int64
}

type ListWorkspaceManagementCapabilities interface {
	ListWorkspaceManagement(context.Context, WorkspaceManagementQuery) (WorkspaceManagementPage, error)
}

func ListWorkspaceManagement(ctx context.Context, capabilities ListWorkspaceManagementCapabilities, query WorkspaceManagementQuery) (WorkspaceManagementPage, error) {
	if ctx == nil || capabilities == nil || query.Validate() != nil {
		return WorkspaceManagementPage{}, domain.ErrInvalid
	}
	page, err := capabilities.ListWorkspaceManagement(ctx, query)
	if err != nil {
		return WorkspaceManagementPage{}, err
	}
	if page.Page != query.Page || page.Total < 0 || int64(len(page.Items)) > int64(query.Page.Size) {
		return WorkspaceManagementPage{}, errors.New("workspace management projection is invalid")
	}
	for _, item := range page.Items {
		if item.Validate() != nil {
			return WorkspaceManagementPage{}, errors.New("workspace management projection is invalid")
		}
	}
	return page, nil
}

func ValidTenantID(value string) bool { return ValidScopeIdentifier(value) }

func ValidScopeIdentifier(value string) bool {
	trimmed := strings.TrimSpace(value)
	return value == trimmed && domain.Owner{TenantID: value, UserID: "validation", ExecutionProfile: "validation"}.Validate() == nil
}
