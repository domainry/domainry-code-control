package runtimecontrol

import (
	"context"
	"errors"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

const runtimeReconciliationBatchSize = 256

type RuntimeReconciliation struct {
	Owner domain.Owner
	Spec  domain.RuntimeSpec
	State domain.RuntimeState
}

func (value RuntimeReconciliation) Validate() error {
	if value.Owner.Validate() != nil || value.Spec.Validate() != nil || value.State.Validate() != nil || value.Owner.TenantID != value.Spec.TenantID {
		return domain.ErrInvalid
	}
	return nil
}

type ListRuntimeReconciliationCapabilities interface {
	ListRuntimeReconciliation(context.Context, domain.DriverKind, uint16) ([]RuntimeReconciliation, error)
}

type RuntimeConnectionBinding interface {
	BindRuntimeConnection(context.Context, domain.Owner, domain.RuntimeSpec, domain.Observation, time.Time) error
}

type RuntimeReconciler struct {
	list        ListRuntimeReconciliationCapabilities
	persistence EnsureRuntimePersistence
	bootstrap   RuntimeBootstrapAuthority
	driver      RuntimeDriver
	connections RuntimeConnectionBinding
	driverKind  domain.DriverKind
}

func NewRuntimeReconciler(
	list ListRuntimeReconciliationCapabilities,
	persistence EnsureRuntimePersistence,
	bootstrap RuntimeBootstrapAuthority,
	driver RuntimeDriver,
	connections RuntimeConnectionBinding,
	driverKind domain.DriverKind,
) (*RuntimeReconciler, error) {
	if list == nil || persistence == nil || bootstrap == nil || driver == nil || connections == nil ||
		(driverKind != domain.DriverKubernetes && driverKind != domain.DriverLocalDocker) {
		return nil, errors.New("Runtime reconciliation dependencies are invalid")
	}
	return &RuntimeReconciler{
		list: list, persistence: persistence, bootstrap: bootstrap, driver: driver,
		connections: connections, driverKind: driverKind,
	}, nil
}

func (reconciler *RuntimeReconciler) Reconcile(ctx context.Context, now time.Time) error {
	if reconciler == nil || ctx == nil || now.IsZero() {
		return domain.ErrInvalid
	}
	items, err := reconciler.list.ListRuntimeReconciliation(ctx, reconciler.driverKind, runtimeReconciliationBatchSize)
	if err != nil {
		return err
	}
	var first error
	for _, item := range items {
		if item.Validate() != nil || item.Spec.Driver != reconciler.driverKind {
			if first == nil {
				first = domain.ErrObservationDrift
			}
			continue
		}
		itemContext, cancel := context.WithTimeout(ctx, 90*time.Second)
		observation, reconcileErr := EnsureRuntime(
			itemContext, reconciler.persistence, reconciler.bootstrap, reconciler.driver,
			EnsureRuntimeInput{Owner: item.Owner, Desired: item.Spec},
		)
		if reconcileErr == nil && observation.State == domain.StateReady {
			reconcileErr = reconciler.connections.BindRuntimeConnection(itemContext, item.Owner, item.Spec, observation, now.UTC())
		}
		cancel()
		if reconcileErr != nil && first == nil {
			first = reconcileErr
		}
	}
	return first
}
