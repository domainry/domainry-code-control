package runtimecontrol

import (
	"fmt"
	"strings"
	"time"
)

const RuntimePrincipalAudience = "praxis-runtime"

type RuntimeIdentityBootstrap struct {
	IdentityEndpoint string
	BootstrapID      string
	BootstrapSecret  string
	Audience         string
	ExecutionProfile string
	ExpiresAt        time.Time
}

func (value RuntimeIdentityBootstrap) Validate(now time.Time) error {
	if value.IdentityEndpoint == "" || len(value.IdentityEndpoint) > 2<<10 || strings.ContainsAny(value.IdentityEndpoint, "\x00\r\n") ||
		!validIdentifier(value.BootstrapID) || value.BootstrapSecret == "" || value.BootstrapSecret != strings.TrimSpace(value.BootstrapSecret) ||
		len(value.BootstrapSecret) > 16<<10 || strings.ContainsAny(value.BootstrapSecret, " \t\r\n") || value.Audience != RuntimePrincipalAudience ||
		!validIdentifier(value.ExecutionProfile) || value.ExpiresAt.IsZero() || !value.ExpiresAt.UTC().After(now.UTC()) {
		return ErrInvalid
	}
	return nil
}

func (value RuntimeIdentityBootstrap) String() string {
	return fmt.Sprintf("RuntimeIdentityBootstrap{identity_endpoint:%q, bootstrap_id:%q, bootstrap_secret:[redacted], audience:%q, execution_profile:%q, expires_at:%s}",
		value.IdentityEndpoint, value.BootstrapID, value.Audience, value.ExecutionProfile, value.ExpiresAt.UTC().Format(time.RFC3339))
}

func (value RuntimeIdentityBootstrap) GoString() string { return value.String() }

type RuntimeAssignment struct {
	Owner                    Owner
	Spec                     RuntimeSpec
	PrincipalFencingRevision string
}

func (value RuntimeAssignment) Validate() error {
	if value.Owner.Validate() != nil || value.Spec.Validate() != nil || value.Owner.TenantID != value.Spec.TenantID ||
		!validAuthorizationValue(value.PrincipalFencingRevision) {
		return ErrInvalid
	}
	return nil
}

type RuntimePrincipal struct {
	TenantID              string
	UserID                string
	RuntimeID             RuntimeID
	ExecutionProfile      string
	NodeID                NodeID
	ImageDigest           string
	Audience              string
	FencingRevision       string
	AuthorizationRevision string
	PublicKeyThumbprint   string
	ExpiresAt             time.Time
}

func (value RuntimePrincipal) Validate(now time.Time) error {
	now = now.UTC()
	if !validIdentifier(value.TenantID) || !validIdentifier(value.UserID) || value.RuntimeID.Validate() != nil ||
		!validIdentifier(value.ExecutionProfile) || value.NodeID == "" || value.NodeID.Validate() != nil ||
		(Image{Reference: "principal", Digest: value.ImageDigest}).Validate() != nil || value.Audience != RuntimePrincipalAudience ||
		!validAuthorizationValue(value.FencingRevision) || !validAuthorizationValue(value.AuthorizationRevision) ||
		!validAuthorizationValue(value.PublicKeyThumbprint) || value.ExpiresAt.IsZero() || !value.ExpiresAt.UTC().After(now) {
		return ErrInvalid
	}
	return nil
}

func (value RuntimeAssignment) AcceptsPrincipal(principal RuntimePrincipal, now time.Time) error {
	if value.Validate() != nil || principal.Validate(now) != nil || principal.TenantID != value.Owner.TenantID ||
		principal.UserID != value.Owner.UserID || principal.RuntimeID != value.Spec.RuntimeID ||
		principal.ExecutionProfile != value.Owner.ExecutionProfile || principal.NodeID != value.Spec.NodeID ||
		principal.ImageDigest != value.Spec.Image.Digest || principal.FencingRevision != value.PrincipalFencingRevision {
		return ErrObservationDrift
	}
	return nil
}

func validAuthorizationValue(value string) bool {
	if value == "" || len(value) > 256 || value != strings.TrimSpace(value) || strings.ContainsAny(value, "\x00\r\n") {
		return false
	}
	return true
}
