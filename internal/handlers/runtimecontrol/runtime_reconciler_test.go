package runtimecontrol

import (
	"context"
	"testing"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

func TestRuntimeReconcilerRefreshesReadyDirectConnection(t *testing.T) {
	spec := handlerSpec()
	owner := domain.Owner{TenantID: spec.TenantID, UserID: "user-a", ExecutionProfile: "standard"}
	capabilities := &fakeEnsureCapabilities{reserved: spec}
	driver := &fakeDriver{inspection: handlerObservation(spec)}
	connections := &fakeRuntimeConnectionBinding{}
	reconciler, err := NewRuntimeReconciler(
		fakeRuntimeReconciliationList{items: []RuntimeReconciliation{{Owner: owner, Spec: spec, State: domain.StateReady}}},
		capabilities, capabilities, driver, connections, domain.DriverKubernetes,
	)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 9, 13, 0, 0, 0, time.UTC)
	if err := reconciler.Reconcile(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	if connections.calls != 1 || connections.owner != owner || connections.spec.RuntimeID != spec.RuntimeID || !connections.now.Equal(now) {
		t.Fatalf("Runtime direct connection was not refreshed: %+v", connections)
	}
}

type fakeRuntimeReconciliationList struct {
	items []RuntimeReconciliation
}

func (list fakeRuntimeReconciliationList) ListRuntimeReconciliation(_ context.Context, driver domain.DriverKind, limit uint16) ([]RuntimeReconciliation, error) {
	if driver != domain.DriverKubernetes || limit != runtimeReconciliationBatchSize {
		return nil, domain.ErrInvalid
	}
	return list.items, nil
}

type fakeRuntimeConnectionBinding struct {
	calls int
	owner domain.Owner
	spec  domain.RuntimeSpec
	now   time.Time
}

func (binding *fakeRuntimeConnectionBinding) BindRuntimeConnection(_ context.Context, owner domain.Owner, spec domain.RuntimeSpec, observation domain.Observation, now time.Time) error {
	if spec.Accepts(observation) != nil {
		return domain.ErrObservationDrift
	}
	binding.calls++
	binding.owner = owner
	binding.spec = spec
	binding.now = now
	return nil
}
