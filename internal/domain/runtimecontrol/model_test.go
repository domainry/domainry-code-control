package runtimecontrol

import (
	"errors"
	"testing"
	"time"
)

func TestRuntimeSpecAllowsOnlyDeclarativeBoundedConfiguration(t *testing.T) {
	spec := validSpec()
	if err := spec.Validate(); err != nil {
		t.Fatalf("valid spec rejected: %v", err)
	}
	first, err := spec.Digest()
	if err != nil {
		t.Fatal(err)
	}
	second, _ := spec.Digest()
	if first != second || len(first) != len("sha256:")+64 {
		t.Fatalf("unstable digest %q %q", first, second)
	}

	cases := []RuntimeSpec{
		func() RuntimeSpec { value := spec; value.TenantID = "tenant b"; return value }(),
		func() RuntimeSpec { value := spec; value.Image.Reference = "image@mutable"; return value }(),
		func() RuntimeSpec { value := spec; value.Image.Digest = "sha256:ABC"; return value }(),
		func() RuntimeSpec { value := spec; value.Resources.ReadOnlyRootFS = false; return value }(),
		func() RuntimeSpec { value := spec; value.Resources.MemoryBytes = MaxMemoryBytes + 1; return value }(),
		func() RuntimeSpec { value := spec; value.FencingRevision = 0; return value }(),
		func() RuntimeSpec { value := spec; value.Driver = DriverRemoteDocker; return value }(),
		func() RuntimeSpec { value := spec; value.NodeID = "node-a"; return value }(),
	}
	for index, candidate := range cases {
		if candidate.Validate() == nil {
			t.Fatalf("invalid case %d accepted", index)
		}
	}
}

func TestRuntimeSpecRejectsDriftedDriverObservation(t *testing.T) {
	spec := validSpec()
	observation := validObservation(spec)
	if err := spec.Accepts(observation); err != nil {
		t.Fatalf("matching observation rejected: %v", err)
	}

	mutations := []func(*Observation){
		func(value *Observation) { value.TenantID = "tenant-b" },
		func(value *Observation) { value.RuntimeID = "runtime-b" },
		func(value *Observation) { value.OwnerKey = "owner-b" },
		func(value *Observation) { value.ImageDigest = "sha256:" + string(make([]byte, 64)) },
		func(value *Observation) { value.SecurityProfileRevision = "security-b" },
		func(value *Observation) { value.NetworkPolicyRevision = "network-b" },
		func(value *Observation) { value.FencingRevision++ },
	}
	for index, mutate := range mutations {
		candidate := observation
		mutate(&candidate)
		if err := spec.Accepts(candidate); !errors.Is(err, ErrObservationDrift) {
			t.Fatalf("drift case %d returned %v", index, err)
		}
	}
}

func TestKubernetesReadyObservationRequiresExactLaunchReceipt(t *testing.T) {
	valid := validObservation(validSpec())
	if valid.Validate() != nil {
		t.Fatal("valid Kubernetes Launch Receipt was rejected")
	}
	missing := valid
	missing.KubernetesLaunchReceipt = nil
	if missing.Validate() == nil {
		t.Fatal("ready Kubernetes observation without a Launch Receipt was accepted")
	}
	drifted := valid
	receipt := *valid.KubernetesLaunchReceipt
	receipt.PersistentVolumeClaimUID = "pvc-other"
	drifted.KubernetesLaunchReceipt = &receipt
	if drifted.Validate() != nil {
		t.Fatal("opaque API Server resource identifiers should remain valid when internally consistent")
	}
	receipt.ImageDigest = "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	if drifted.Validate() == nil {
		t.Fatal("Launch Receipt detached from its Runtime observation was accepted")
	}
}

func validSpec() RuntimeSpec {
	return RuntimeSpec{
		TenantID: "tenant-a", RuntimeID: "runtime-a", OwnerKey: "owner-a", Driver: DriverKubernetes,
		Image:                   Image{Reference: "registry.example.com/praxis/code-runtime:3.0.0", Digest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		Resources:               ResourceProfile{CPUCount: 4, MemoryBytes: 8 << 30, VolumeBytes: 100 << 30, PIDLimit: 2048, IdleTimeout: time.Hour, ReadOnlyRootFS: true},
		SecurityProfileRevision: "security-v1", NetworkPolicyRevision: "network-v1", FencingRevision: 1,
	}
}

func validObservation(spec RuntimeSpec) Observation {
	observedAt := time.Now().UTC()
	value := Observation{
		TenantID: spec.TenantID, RuntimeID: spec.RuntimeID, OwnerKey: spec.OwnerKey, Driver: spec.Driver,
		NodeID: spec.NodeID, ImageDigest: spec.Image.Digest, SecurityProfileRevision: spec.SecurityProfileRevision,
		NetworkPolicyRevision: spec.NetworkPolicyRevision, FencingRevision: spec.FencingRevision,
		State: StateReady, Endpoint: "https://runtime.internal", ObservedAt: observedAt,
	}
	value.KubernetesLaunchReceipt = &KubernetesLaunchReceipt{
		TenantID: spec.TenantID, RuntimeID: spec.RuntimeID, OwnerKey: spec.OwnerKey, ImageDigest: spec.Image.Digest,
		SecurityProfileRevision: spec.SecurityProfileRevision, NetworkPolicyRevision: spec.NetworkPolicyRevision, FencingRevision: spec.FencingRevision,
		PodUID: "pod-uid", PersistentVolumeClaimUID: "pvc-uid", ServiceUID: "service-uid", NetworkPolicyUID: "network-policy-uid",
		LaunchedAt: observedAt.Add(-time.Second), ObservedAt: observedAt,
	}
	return value
}
