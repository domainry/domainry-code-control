package runtimecontrol

import (
	"context"
	"errors"
	"testing"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

func TestEnsureRuntimeReusesMatchingRuntimeAndDoesNotProvision(t *testing.T) {
	spec := handlerSpec()
	observation := handlerObservation(spec)
	capabilities := &fakeEnsureCapabilities{reserved: spec}
	driver := &fakeDriver{inspection: observation}

	result, err := EnsureRuntime(t.Context(), capabilities, capabilities, driver, EnsureRuntimeInput{
		Owner: domain.Owner{TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard"}, Desired: spec,
	})
	if err != nil || result != observation {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if driver.provisionCalls != 0 || driver.inspectCalls != 1 || capabilities.bootstrapCalls != 0 || capabilities.observations != 1 {
		t.Fatalf("inspect=%d provision=%d bootstrap=%d observations=%d", driver.inspectCalls, driver.provisionCalls, capabilities.bootstrapCalls, capabilities.observations)
	}
}

func TestEnsureRuntimeProvisionsOnlyWhenInspectReportsNotFound(t *testing.T) {
	spec := handlerSpec()
	capabilities := &fakeEnsureCapabilities{reserved: spec}
	driver := &fakeDriver{inspectError: ErrRuntimeNotFound, provisioned: handlerObservation(spec)}

	if _, err := EnsureRuntime(t.Context(), capabilities, capabilities, driver, EnsureRuntimeInput{
		Owner: domain.Owner{TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard"}, Desired: spec,
	}); err != nil {
		t.Fatal(err)
	}
	if driver.inspectCalls != 1 || driver.provisionCalls != 1 || capabilities.bootstrapCalls != 1 || driver.bootstrapDeliveries != 1 || capabilities.failures != 0 {
		t.Fatalf("inspect=%d provision=%d bootstrap=%d deliveries=%d failures=%d", driver.inspectCalls, driver.provisionCalls, capabilities.bootstrapCalls, driver.bootstrapDeliveries, capabilities.failures)
	}
}

func TestEnsureRuntimeDoesNotProvisionWhenBootstrapIssuanceFails(t *testing.T) {
	spec := handlerSpec()
	capabilities := &fakeEnsureCapabilities{reserved: spec, bootstrapError: errors.New("identity unavailable")}
	driver := &fakeDriver{inspectError: ErrRuntimeNotFound}

	_, err := EnsureRuntime(t.Context(), capabilities, capabilities, driver, EnsureRuntimeInput{
		Owner: domain.Owner{TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard"}, Desired: spec,
	})
	if err == nil || driver.provisionCalls != 0 || capabilities.bootstrapCalls != 1 || capabilities.failures != 1 {
		t.Fatalf("err=%v provision=%d bootstrap=%d failures=%d", err, driver.provisionCalls, capabilities.bootstrapCalls, capabilities.failures)
	}
}

func TestEnsureRuntimeReplacesFailedRuntimeBeforeIssuingNewBootstrap(t *testing.T) {
	spec := handlerSpec()
	failed := handlerObservation(spec)
	failed.State = domain.StateFailed
	failed.Endpoint = ""
	capabilities := &fakeEnsureCapabilities{reserved: spec}
	driver := &fakeDriver{inspection: failed, provisioned: handlerObservation(spec)}

	if _, err := EnsureRuntime(t.Context(), capabilities, capabilities, driver, EnsureRuntimeInput{
		Owner: domain.Owner{TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard"}, Desired: spec,
	}); err != nil {
		t.Fatal(err)
	}
	if driver.removeCalls != 1 || driver.provisionCalls != 1 || capabilities.bootstrapCalls != 1 || driver.bootstrapDeliveries != 1 {
		t.Fatalf("remove=%d provision=%d bootstrap=%d deliveries=%d", driver.removeCalls, driver.provisionCalls, capabilities.bootstrapCalls, driver.bootstrapDeliveries)
	}
}

func TestEnsureRuntimeFailsClosedOnDriverDrift(t *testing.T) {
	spec := handlerSpec()
	drifted := handlerObservation(spec)
	drifted.TenantID = "tenant-b"
	capabilities := &fakeEnsureCapabilities{reserved: spec}
	driver := &fakeDriver{inspection: drifted}

	_, err := EnsureRuntime(t.Context(), capabilities, capabilities, driver, EnsureRuntimeInput{
		Owner: domain.Owner{TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard"}, Desired: spec,
	})
	if !errors.Is(err, domain.ErrObservationDrift) || capabilities.failures != 1 || capabilities.observations != 0 {
		t.Fatalf("err=%v failures=%d observations=%d", err, capabilities.failures, capabilities.observations)
	}
}

type fakeEnsureCapabilities struct {
	reserved       domain.RuntimeSpec
	observations   int
	failures       int
	bootstrapCalls int
	bootstrapError error
}

func (value *fakeEnsureCapabilities) Reserve(context.Context, domain.Owner, domain.RuntimeSpec) (domain.RuntimeSpec, error) {
	return value.reserved, nil
}

func (value *fakeEnsureCapabilities) IssueBootstrap(context.Context, domain.Owner, domain.RuntimeSpec) (RuntimeBootstrap, error) {
	value.bootstrapCalls++
	if value.bootstrapError != nil {
		return nil, value.bootstrapError
	}
	return fakeBootstrap{}, nil
}

func (value *fakeEnsureCapabilities) RecordObservation(context.Context, domain.Observation) error {
	value.observations++
	return nil
}

func (value *fakeEnsureCapabilities) RecordProvisionFailure(context.Context, domain.Identity) error {
	value.failures++
	return nil
}

type fakeDriver struct {
	inspection          domain.Observation
	inspectError        error
	provisioned         domain.Observation
	inspectCalls        int
	provisionCalls      int
	bootstrapDeliveries int
	removeCalls         int
}

func (value *fakeDriver) Provision(ctx context.Context, request ProvisionRequest) (domain.Observation, error) {
	value.provisionCalls++
	if request.Bootstrap == nil {
		return domain.Observation{}, domain.ErrInvalid
	}
	if err := request.Bootstrap.Deliver(ctx, func(payload []byte) error {
		value.bootstrapDeliveries++
		if string(payload) != "bootstrap" {
			return domain.ErrInvalid
		}
		return nil
	}); err != nil {
		return domain.Observation{}, err
	}
	return value.provisioned, nil
}

func (value *fakeDriver) Stop(context.Context, domain.Identity) (domain.Observation, error) {
	return domain.Observation{}, nil
}

func (value *fakeDriver) Remove(context.Context, domain.Identity) error {
	value.removeCalls++
	return nil
}

func (value *fakeDriver) Inspect(context.Context, domain.RuntimeSpec) (domain.Observation, error) {
	value.inspectCalls++
	return value.inspection, value.inspectError
}

type fakeBootstrap struct{}

func (fakeBootstrap) Deliver(_ context.Context, consume func([]byte) error) error {
	return consume([]byte("bootstrap"))
}

func handlerSpec() domain.RuntimeSpec {
	return domain.RuntimeSpec{
		TenantID: "tenant-a", RuntimeID: "runtime-a", OwnerKey: "owner-a", Driver: domain.DriverKubernetes,
		Image:                   domain.Image{Reference: "registry.example.com/praxis/code-runtime:3.0.0", Digest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		Resources:               domain.ResourceProfile{CPUCount: 4, MemoryBytes: 8 << 30, VolumeBytes: 100 << 30, PIDLimit: 2048, IdleTimeout: time.Hour, ReadOnlyRootFS: true},
		SecurityProfileRevision: "security-v1", NetworkPolicyRevision: "network-v1", FencingRevision: 1,
	}
}

func handlerObservation(spec domain.RuntimeSpec) domain.Observation {
	observedAt := time.Now().UTC()
	value := domain.Observation{
		TenantID: spec.TenantID, RuntimeID: spec.RuntimeID, OwnerKey: spec.OwnerKey, Driver: spec.Driver,
		ImageDigest: spec.Image.Digest, SecurityProfileRevision: spec.SecurityProfileRevision,
		NetworkPolicyRevision: spec.NetworkPolicyRevision, FencingRevision: spec.FencingRevision,
		State: domain.StateReady, Endpoint: "https://runtime.internal", ObservedAt: observedAt,
	}
	value.KubernetesLaunchReceipt = &domain.KubernetesLaunchReceipt{
		TenantID: spec.TenantID, RuntimeID: spec.RuntimeID, OwnerKey: spec.OwnerKey, ImageDigest: spec.Image.Digest,
		SecurityProfileRevision: spec.SecurityProfileRevision, NetworkPolicyRevision: spec.NetworkPolicyRevision, FencingRevision: spec.FencingRevision,
		PodUID: "pod-uid", PersistentVolumeClaimUID: "pvc-uid", ServiceUID: "service-uid", NetworkPolicyUID: "network-policy-uid",
		LaunchedAt: observedAt.Add(-time.Second), ObservedAt: observedAt,
	}
	return value
}
