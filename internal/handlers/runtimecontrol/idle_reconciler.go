package runtimecontrol

import (
	"context"
	"errors"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v8"
)

const idleRuntimeBatchSize = 256

type IdleRuntimeRepository interface {
	ListIdleRuntimeCandidates(context.Context, domain.DriverKind, uint16) ([]RuntimeReconciliation, error)
	RequestRemoteRuntimeIdleStop(context.Context, domain.RuntimeSpec, time.Time) error
	RecordObservation(context.Context, domain.Observation) error
}

type RuntimeActivityPort interface {
	RuntimeActivity(context.Context, time.Time, string, string) (protocol.WorkspaceActivity, error)
	QuiesceRuntime(context.Context, time.Time, string, string) (protocol.WorkspaceActivity, error)
	ResumeRuntime(context.Context, time.Time, string, string) (protocol.WorkspaceActivity, error)
}

type RuntimeIdleReconciler struct {
	repository IdleRuntimeRepository
	runtimes   RuntimeActivityPort
	driver     RuntimeDriver
	driverKind domain.DriverKind
}

func NewRuntimeIdleReconciler(
	repository IdleRuntimeRepository,
	runtimes RuntimeActivityPort,
	driver RuntimeDriver,
	driverKind domain.DriverKind,
) (*RuntimeIdleReconciler, error) {
	if repository == nil || runtimes == nil || driverKind.Validate() != nil ||
		driverKind == domain.DriverRemoteDocker && driver != nil || driverKind != domain.DriverRemoteDocker && driver == nil {
		return nil, errors.New("Runtime idle reconciliation dependencies are invalid")
	}
	return &RuntimeIdleReconciler{repository: repository, runtimes: runtimes, driver: driver, driverKind: driverKind}, nil
}

func (reconciler *RuntimeIdleReconciler) Reconcile(ctx context.Context, now time.Time) error {
	if reconciler == nil || ctx == nil || now.IsZero() {
		return domain.ErrInvalid
	}
	items, err := reconciler.repository.ListIdleRuntimeCandidates(ctx, reconciler.driverKind, idleRuntimeBatchSize)
	if err != nil {
		return err
	}
	var first error
	for _, item := range items {
		itemContext, cancel := context.WithTimeout(ctx, 90*time.Second)
		err := reconciler.reconcileOne(itemContext, item, now.UTC())
		cancel()
		if err != nil && first == nil {
			first = err
		}
	}
	return first
}

func (reconciler *RuntimeIdleReconciler) reconcileOne(ctx context.Context, item RuntimeReconciliation, now time.Time) error {
	if item.Validate() != nil || item.Spec.Driver != reconciler.driverKind || item.State != domain.StateReady {
		return domain.ErrObservationDrift
	}
	activity, err := reconciler.runtimes.RuntimeActivity(ctx, now, item.Spec.TenantID, string(item.Spec.RuntimeID))
	if err != nil || !idleThresholdReached(activity, item.Spec.Resources.IdleTimeout, now) {
		return err
	}
	quiesced, err := reconciler.runtimes.QuiesceRuntime(ctx, now, item.Spec.TenantID, string(item.Spec.RuntimeID))
	if err != nil {
		return err
	}
	if !idleThresholdReached(quiesced, item.Spec.Resources.IdleTimeout, now) || quiesced.SafeCheckpoint == nil {
		_, resumeErr := reconciler.runtimes.ResumeRuntime(ctx, now, item.Spec.TenantID, string(item.Spec.RuntimeID))
		if resumeErr != nil {
			return resumeErr
		}
		return nil
	}
	if reconciler.driverKind == domain.DriverRemoteDocker {
		if err := reconciler.repository.RequestRemoteRuntimeIdleStop(ctx, item.Spec, now); err != nil {
			_, _ = reconciler.runtimes.ResumeRuntime(ctx, now, item.Spec.TenantID, string(item.Spec.RuntimeID))
			return err
		}
		return nil
	}
	observation, err := reconciler.driver.Stop(ctx, item.Spec.Identity())
	if err != nil {
		_, _ = reconciler.runtimes.ResumeRuntime(ctx, now, item.Spec.TenantID, string(item.Spec.RuntimeID))
		return err
	}
	if item.Spec.Accepts(observation) != nil || observation.State != domain.StateStopped {
		_, _ = reconciler.runtimes.ResumeRuntime(ctx, now, item.Spec.TenantID, string(item.Spec.RuntimeID))
		return domain.ErrObservationDrift
	}
	if err := reconciler.repository.RecordObservation(ctx, observation); err != nil {
		return err
	}
	return nil
}

func idleThresholdReached(activity protocol.WorkspaceActivity, timeout time.Duration, now time.Time) bool {
	lastActivityAt := time.UnixMilli(int64(activity.LastActivityAt)).UTC()
	return activity.ActiveRuns == 0 && timeout > 0 && int64(activity.LastActivityAt) > 0 &&
		!lastActivityAt.After(now.UTC()) && !lastActivityAt.Add(timeout).After(now.UTC())
}
