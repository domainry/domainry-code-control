package runtimecontrol

import (
	"context"
	"errors"
	"strings"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

var ErrRuntimePrincipalRejected = errors.New("runtime principal rejected")

type ResolveRuntimeAssignmentCapabilities interface {
	ResolveRuntimeAssignment(context.Context, domain.RuntimeID, domain.OwnerKey, domain.NodeID, uint64) (domain.Owner, domain.RuntimeSpec, error)
}

type RuntimePrincipalAuthority interface {
	ExpectedFencingRevision(domain.RuntimeSpec) (string, error)
	IssueRuntimeBootstrap(context.Context, domain.Owner, domain.RuntimeSpec, time.Time) (domain.RuntimeIdentityBootstrap, error)
	IntrospectRuntimePrincipal(context.Context, string, string, string) (domain.RuntimePrincipal, error)
}

type RuntimePrincipalObservation struct {
	RuntimeID       domain.RuntimeID
	OwnerKey        domain.OwnerKey
	NodeID          domain.NodeID
	FencingRevision uint64
	AccessToken     string
	Audience        string
}

func ValidateRuntimePrincipalObservation(
	ctx context.Context,
	capabilities ResolveRuntimeAssignmentCapabilities,
	authority RuntimePrincipalAuthority,
	input RuntimePrincipalObservation,
	now time.Time,
) (domain.RuntimeAssignment, domain.RuntimePrincipal, error) {
	if ctx == nil || capabilities == nil || authority == nil || input.RuntimeID.Validate() != nil || input.OwnerKey.Validate() != nil ||
		input.NodeID == "" || input.NodeID.Validate() != nil || input.FencingRevision == 0 || input.AccessToken == "" ||
		input.AccessToken != strings.TrimSpace(input.AccessToken) || strings.ContainsAny(input.AccessToken, " \t\r\n") ||
		input.Audience != domain.RuntimePrincipalAudience || now.IsZero() {
		return domain.RuntimeAssignment{}, domain.RuntimePrincipal{}, domain.ErrInvalid
	}
	owner, spec, err := capabilities.ResolveRuntimeAssignment(ctx, input.RuntimeID, input.OwnerKey, input.NodeID, input.FencingRevision)
	if err != nil {
		return domain.RuntimeAssignment{}, domain.RuntimePrincipal{}, err
	}
	expectedFencing, err := authority.ExpectedFencingRevision(spec)
	if err != nil {
		return domain.RuntimeAssignment{}, domain.RuntimePrincipal{}, err
	}
	assignment := domain.RuntimeAssignment{Owner: owner, Spec: spec, PrincipalFencingRevision: expectedFencing}
	if assignment.Validate() != nil {
		return domain.RuntimeAssignment{}, domain.RuntimePrincipal{}, domain.ErrObservationDrift
	}
	principal, err := authority.IntrospectRuntimePrincipal(ctx, owner.TenantID, input.AccessToken, input.Audience)
	if err != nil {
		return domain.RuntimeAssignment{}, domain.RuntimePrincipal{}, err
	}
	if err := assignment.AcceptsPrincipal(principal, now); err != nil {
		return domain.RuntimeAssignment{}, domain.RuntimePrincipal{}, ErrRuntimePrincipalRejected
	}
	return assignment, principal, nil
}
