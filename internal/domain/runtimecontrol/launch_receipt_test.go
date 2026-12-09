package runtimecontrol

import (
	"strings"
	"testing"
	"time"
)

func TestHeartbeatCommitRejectsDuplicateLaunchResources(t *testing.T) {
	now := time.UnixMilli(1_800_000_000_000).UTC()
	receipt := RuntimeLaunchReceipt{
		TenantID: "tenant-a", RuntimeID: "runtime-a", OwnerKey: "owner-a", NodeID: "node-a", Driver: DriverRemoteDocker,
		ImageDigest: "sha256:" + strings.Repeat("a", 64), SecurityProfileRevision: "runtime-security-v1",
		NetworkPolicyRevision: "runtime-network-v1", FencingRevision: 1, WorkloadID: strings.Repeat("b", 64),
		VolumeID: "praxis-owner-a-data", NetworkID: strings.Repeat("c", 64), LaunchedAt: now.Add(-time.Second), ObservedAt: now,
	}
	commit := NodeHeartbeatCommit{
		NodeID: "node-a", Sequence: 1, Status: "online", CapabilitiesJSON: []byte("{}"), LaunchReceipts: []RuntimeLaunchReceipt{receipt}, ObservedAt: now,
	}
	if commit.Validate() != nil {
		t.Fatal("valid Launch Receipt commit was rejected")
	}
	duplicate := receipt
	duplicate.RuntimeID = "runtime-b"
	duplicate.OwnerKey = "owner-b"
	commit.LaunchReceipts = append(commit.LaunchReceipts, duplicate)
	if commit.Validate() == nil {
		t.Fatal("duplicate workload, volume, and network resources were accepted")
	}
}
