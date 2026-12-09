package runtimecontrol

import (
	"testing"

	protocol "github.com/domainry/praxis-protocol/go/v9"
)

func TestControlRejectsNodeWithoutSignedRuntimeAdmission(t *testing.T) {
	capabilities := protocol.NodeCapabilities{
		OperatingSystem:   protocol.OperatingSystemLinux,
		Architecture:      protocol.CPUArchitectureX8664,
		RuntimeDrivers:    []protocol.RuntimeDriverKind{protocol.RuntimeDriverDocker},
		MaxActiveRuntimes: 4,
		Resources: protocol.NodeResources{
			CPUTotalMillis: 4000, CPUAvailableMillis: 4000,
			MemoryTotalBytes: 8 << 30, MemoryAvailableBytes: 8 << 30,
			DiskTotalBytes: 100 << 30, DiskAvailableBytes: 90 << 30,
		},
		Labels: map[string]string{
			runtimeMessageAdmissionLabel: signedArtifactAdmissionV1,
		},
	}
	if !validNodeCapabilities(capabilities) {
		t.Fatal("expected signed Runtime Admission capability to be accepted")
	}

	delete(capabilities.Labels, runtimeMessageAdmissionLabel)
	if validNodeCapabilities(capabilities) {
		t.Fatal("expected Node without signed Runtime Admission to be rejected")
	}
}
