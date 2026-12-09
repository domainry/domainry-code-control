package runtimecontrol

import (
	"context"
	"testing"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v8"
)

type idleRepositoryStub struct {
	items        []RuntimeReconciliation
	remoteStops  int
	observations []domain.Observation
}

func (stub *idleRepositoryStub) ListIdleRuntimeCandidates(_ context.Context, _ domain.DriverKind, limit uint16) ([]RuntimeReconciliation, error) {
	if limit != idleRuntimeBatchSize {
		return nil, domain.ErrInvalid
	}
	return stub.items, nil
}

func (stub *idleRepositoryStub) RequestRemoteRuntimeIdleStop(context.Context, domain.RuntimeSpec, time.Time) error {
	stub.remoteStops++
	return nil
}

func (stub *idleRepositoryStub) RecordObservation(_ context.Context, observation domain.Observation) error {
	stub.observations = append(stub.observations, observation)
	return nil
}

type idleActivityStub struct {
	activity      protocol.WorkspaceActivity
	quiesced      protocol.WorkspaceActivity
	activityCalls int
	quiesceCalls  int
	resumeCalls   int
}

func (stub *idleActivityStub) RuntimeActivity(context.Context, time.Time, string, string) (protocol.WorkspaceActivity, error) {
	stub.activityCalls++
	return stub.activity, nil
}

func (stub *idleActivityStub) QuiesceRuntime(context.Context, time.Time, string, string) (protocol.WorkspaceActivity, error) {
	stub.quiesceCalls++
	return stub.quiesced, nil
}

func (stub *idleActivityStub) ResumeRuntime(context.Context, time.Time, string, string) (protocol.WorkspaceActivity, error) {
	stub.resumeCalls++
	return stub.quiesced, nil
}

type idleDriverStub struct {
	observation domain.Observation
	stopCalls   int
}

func (stub *idleDriverStub) Provision(context.Context, ProvisionRequest) (domain.Observation, error) {
	return domain.Observation{}, domain.ErrInvalid
}

func (stub *idleDriverStub) Stop(context.Context, domain.Identity) (domain.Observation, error) {
	stub.stopCalls++
	return stub.observation, nil
}

func (stub *idleDriverStub) Remove(context.Context, domain.Identity) error { return domain.ErrInvalid }

func (stub *idleDriverStub) Inspect(context.Context, domain.RuntimeSpec) (domain.Observation, error) {
	return domain.Observation{}, domain.ErrInvalid
}

func TestIdleReconcilerQuiescesBeforeStoppingDirectRuntime(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	spec := handlerSpec()
	stopped := handlerObservation(spec)
	stopped.State, stopped.Endpoint, stopped.ObservedAt = domain.StateStopped, "", now
	stopped.KubernetesLaunchReceipt = nil
	repository := &idleRepositoryStub{items: []RuntimeReconciliation{{
		Owner: domain.Owner{TenantID: spec.TenantID, UserID: "user-a", ExecutionProfile: "standard"}, Spec: spec, State: domain.StateReady,
	}}}
	checkpoint := &protocol.SafeCheckpoint{CheckpointID: "checkpoint-a", CreatedAt: protocol.UnixMillis(now.Add(-time.Minute).UnixMilli())}
	activity := protocol.WorkspaceActivity{ActiveRuns: 0, LastActivityAt: protocol.UnixMillis(now.Add(-2 * time.Hour).UnixMilli())}
	runtimes := &idleActivityStub{activity: activity, quiesced: protocol.WorkspaceActivity{
		ActiveRuns: 0, LastActivityAt: activity.LastActivityAt, SafeCheckpoint: checkpoint,
	}}
	driver := &idleDriverStub{observation: stopped}
	reconciler, err := NewRuntimeIdleReconciler(repository, runtimes, driver, domain.DriverKubernetes)
	if err != nil {
		t.Fatal(err)
	}
	if err := reconciler.Reconcile(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	if runtimes.quiesceCalls != 1 || runtimes.resumeCalls != 0 || driver.stopCalls != 1 || len(repository.observations) != 1 {
		t.Fatalf("quiesce=%d resume=%d stop=%d observations=%d", runtimes.quiesceCalls, runtimes.resumeCalls, driver.stopCalls, len(repository.observations))
	}
}

func TestIdleReconcilerResumesWhenActivityChangesDuringQuiesce(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	spec := handlerSpec()
	repository := &idleRepositoryStub{items: []RuntimeReconciliation{{
		Owner: domain.Owner{TenantID: spec.TenantID, UserID: "user-a", ExecutionProfile: "standard"}, Spec: spec, State: domain.StateReady,
	}}}
	runtimes := &idleActivityStub{
		activity: protocol.WorkspaceActivity{LastActivityAt: protocol.UnixMillis(now.Add(-2 * time.Hour).UnixMilli())},
		quiesced: protocol.WorkspaceActivity{LastActivityAt: protocol.UnixMillis(now.UnixMilli())},
	}
	driver := &idleDriverStub{}
	reconciler, _ := NewRuntimeIdleReconciler(repository, runtimes, driver, domain.DriverKubernetes)
	if err := reconciler.Reconcile(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	if runtimes.resumeCalls != 1 || driver.stopCalls != 0 || len(repository.observations) != 0 {
		t.Fatalf("resume=%d stop=%d observations=%d", runtimes.resumeCalls, driver.stopCalls, len(repository.observations))
	}
}
