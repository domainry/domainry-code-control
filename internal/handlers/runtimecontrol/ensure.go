package runtimecontrol

import (
	"context"
	"errors"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

type EnsureRuntimeCapabilities interface {
	Reserve(context.Context, domain.Owner, domain.RuntimeSpec) (domain.RuntimeSpec, error)
	IssueBootstrap(context.Context, domain.RuntimeSpec) (RuntimeBootstrap, error)
	RecordObservation(context.Context, domain.Observation) error
	RecordProvisionFailure(context.Context, domain.Identity) error
}

type EnsureRuntimeInput struct {
	Owner   domain.Owner
	Desired domain.RuntimeSpec
}

func EnsureRuntime(
	ctx context.Context,
	capabilities EnsureRuntimeCapabilities,
	driver RuntimeDriver,
	input EnsureRuntimeInput,
) (domain.Observation, error) {
	if capabilities == nil || driver == nil || input.Owner.Validate() != nil || input.Desired.Validate() != nil || input.Owner.TenantID != input.Desired.TenantID {
		return domain.Observation{}, domain.ErrInvalid
	}
	desired, err := capabilities.Reserve(ctx, input.Owner, input.Desired)
	if err != nil {
		return domain.Observation{}, err
	}
	if err := desired.Validate(); err != nil || desired.TenantID != input.Owner.TenantID {
		return domain.Observation{}, domain.ErrInvalid
	}

	observation, err := driver.Inspect(ctx, desired.Identity())
	if errors.Is(err, ErrRuntimeNotFound) {
		bootstrap, bootstrapErr := capabilities.IssueBootstrap(ctx, desired)
		if bootstrapErr != nil {
			_ = capabilities.RecordProvisionFailure(ctx, desired.Identity())
			return domain.Observation{}, bootstrapErr
		}
		if bootstrap == nil {
			_ = capabilities.RecordProvisionFailure(ctx, desired.Identity())
			return domain.Observation{}, domain.ErrInvalid
		}
		observation, err = driver.Provision(ctx, ProvisionRequest{Spec: desired, Bootstrap: bootstrap})
	}
	if err != nil {
		_ = capabilities.RecordProvisionFailure(ctx, desired.Identity())
		return domain.Observation{}, err
	}
	if err := desired.Accepts(observation); err != nil {
		_ = capabilities.RecordProvisionFailure(ctx, desired.Identity())
		return domain.Observation{}, err
	}
	if err := capabilities.RecordObservation(ctx, observation); err != nil {
		return domain.Observation{}, err
	}
	return observation, nil
}
