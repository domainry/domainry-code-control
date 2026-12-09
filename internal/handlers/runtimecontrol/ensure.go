package runtimecontrol

import (
	"context"
	"errors"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

type EnsureRuntimePersistence interface {
	Reserve(context.Context, domain.Owner, domain.RuntimeSpec) (domain.RuntimeSpec, error)
	RecordObservation(context.Context, domain.Observation) error
	RecordProvisionFailure(context.Context, domain.Identity) error
}

type RuntimeBootstrapAuthority interface {
	IssueBootstrap(context.Context, domain.Owner, domain.RuntimeSpec) (RuntimeBootstrap, error)
}

type EnsureRuntimeInput struct {
	Owner   domain.Owner
	Desired domain.RuntimeSpec
}

func EnsureRuntime(
	ctx context.Context,
	persistence EnsureRuntimePersistence,
	bootstrapAuthority RuntimeBootstrapAuthority,
	driver RuntimeDriver,
	input EnsureRuntimeInput,
) (domain.Observation, error) {
	if persistence == nil || bootstrapAuthority == nil || driver == nil || input.Owner.Validate() != nil || input.Desired.Validate() != nil || input.Owner.TenantID != input.Desired.TenantID {
		return domain.Observation{}, domain.ErrInvalid
	}
	desired, err := persistence.Reserve(ctx, input.Owner, input.Desired)
	if err != nil {
		return domain.Observation{}, err
	}
	if err := desired.Validate(); err != nil || desired.TenantID != input.Owner.TenantID {
		return domain.Observation{}, domain.ErrInvalid
	}

	observation, err := driver.Inspect(ctx, desired.Identity())
	if err == nil && (observation.State == domain.StateFailed || observation.State == domain.StateStopped) {
		if removeErr := driver.Remove(ctx, desired.Identity()); removeErr != nil && !errors.Is(removeErr, ErrRuntimeNotFound) {
			_ = persistence.RecordProvisionFailure(ctx, desired.Identity())
			return domain.Observation{}, removeErr
		}
		err = ErrRuntimeNotFound
	}
	if errors.Is(err, ErrRuntimeNotFound) {
		bootstrap, bootstrapErr := bootstrapAuthority.IssueBootstrap(ctx, input.Owner, desired)
		if bootstrapErr != nil {
			_ = persistence.RecordProvisionFailure(ctx, desired.Identity())
			return domain.Observation{}, bootstrapErr
		}
		if bootstrap == nil {
			_ = persistence.RecordProvisionFailure(ctx, desired.Identity())
			return domain.Observation{}, domain.ErrInvalid
		}
		observation, err = driver.Provision(ctx, ProvisionRequest{Spec: desired, Bootstrap: bootstrap})
	}
	if err != nil {
		_ = persistence.RecordProvisionFailure(ctx, desired.Identity())
		return domain.Observation{}, err
	}
	if err := desired.Accepts(observation); err != nil {
		_ = persistence.RecordProvisionFailure(ctx, desired.Identity())
		return domain.Observation{}, err
	}
	if err := persistence.RecordObservation(ctx, observation); err != nil {
		return domain.Observation{}, err
	}
	return observation, nil
}
