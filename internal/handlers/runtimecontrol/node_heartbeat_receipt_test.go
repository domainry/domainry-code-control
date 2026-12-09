package runtimecontrol

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v5"
)

func TestRuntimeLaunchReceiptIsBoundToApprovedAssignment(t *testing.T) {
	now := time.UnixMilli(1_800_000_000_000).UTC()
	ownerKey := domain.OwnerKey("owner-a")
	spec := domain.RuntimeSpec{
		TenantID: "tenant-a", RuntimeID: "runtime-a", OwnerKey: ownerKey, Driver: domain.DriverRemoteDocker, NodeID: "node-a",
		Image: domain.Image{Reference: "registry.example/runtime", Digest: "sha256:" + strings.Repeat("a", 64)},
		Resources: domain.ResourceProfile{
			CPUCount: 2, MemoryBytes: 4 << 30, VolumeBytes: 20 << 30, PIDLimit: 256, IdleTimeout: time.Hour, ReadOnlyRootFS: true,
		},
		SecurityProfileRevision: "runtime-security-v1", NetworkPolicyRevision: "runtime-network-v1", FencingRevision: 7,
	}
	observation := protocol.RuntimeObservation{Runtime: protocol.Runtime{
		RuntimeID: "runtime-a", RuntimeOwnerKey: "owner-a", NodeID: "node-a", CreatedAt: protocol.UnixMillis(now.Add(-time.Minute).UnixMilli()),
	}}
	valid := protocol.RuntimeLaunchReceipt{
		RuntimeID: "runtime-a", NodeID: "node-a", Driver: protocol.RuntimeDriverDocker, ImageDigest: spec.Image.Digest,
		SecurityProfileRevision: spec.SecurityProfileRevision, NetworkPolicyRevision: spec.NetworkPolicyRevision, FencingToken: 7,
		WorkloadID: strings.Repeat("b", 64), VolumeID: fmt.Sprintf("praxis-owner-%x-data", sha256.Sum256([]byte(ownerKey))),
		NetworkID: strings.Repeat("c", 64), LaunchedAt: protocol.UnixMillis(now.Add(-time.Second).UnixMilli()),
	}
	receipt, err := validateRuntimeLaunchReceipt(valid, observation, spec, now)
	if err != nil {
		t.Fatal(err)
	}
	if receipt.TenantID != spec.TenantID || receipt.OwnerKey != spec.OwnerKey {
		t.Fatal("receipt ownership was not derived from the approved assignment")
	}
	body, err := json.Marshal(valid)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"tenant", "user", "token", "endpoint", "prompt", "source"} {
		if strings.Contains(strings.ToLower(string(body)), forbidden) {
			t.Fatalf("Launch Receipt exposes forbidden field %q: %s", forbidden, body)
		}
	}

	mutations := []func(*protocol.RuntimeLaunchReceipt){
		func(value *protocol.RuntimeLaunchReceipt) { value.RuntimeID = "runtime-other" },
		func(value *protocol.RuntimeLaunchReceipt) { value.NodeID = "node-other" },
		func(value *protocol.RuntimeLaunchReceipt) { value.ImageDigest = "sha256:" + strings.Repeat("d", 64) },
		func(value *protocol.RuntimeLaunchReceipt) { value.SecurityProfileRevision = "runtime-security-other" },
		func(value *protocol.RuntimeLaunchReceipt) { value.NetworkPolicyRevision = "runtime-network-other" },
		func(value *protocol.RuntimeLaunchReceipt) { value.FencingToken++ },
		func(value *protocol.RuntimeLaunchReceipt) { value.VolumeID = "praxis-owner-other-data" },
		func(value *protocol.RuntimeLaunchReceipt) { value.WorkloadID = "not-a-docker-id" },
		func(value *protocol.RuntimeLaunchReceipt) { value.NetworkID = "not-a-docker-id" },
		func(value *protocol.RuntimeLaunchReceipt) {
			value.LaunchedAt = protocol.UnixMillis(now.Add(time.Second).UnixMilli())
		},
	}
	for _, mutate := range mutations {
		changed := valid
		mutate(&changed)
		if _, err := validateRuntimeLaunchReceipt(changed, observation, spec, now); err == nil {
			t.Fatal("drifted Launch Receipt was accepted")
		}
	}
}
