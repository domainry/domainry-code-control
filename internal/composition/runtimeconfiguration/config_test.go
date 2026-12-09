package runtimeconfiguration

import (
	"strings"
	"testing"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v8"
)

func TestLocalDockerDriverRequiresDevelopmentMode(t *testing.T) {
	idle := uint32(900)
	base := Config{
		Driver:       domain.DriverLocalDocker,
		RuntimeImage: protocol.OCIImage{Reference: "registry.example/praxis-code", Digest: "sha256:" + strings.Repeat("a", 64)},
		RuntimeProfiles: []protocol.RuntimeProfile{{
			ExecutionProfile:   "standard",
			Resources:          protocol.RuntimeResources{CPUMillis: 2000, MemoryBytes: 2 << 30, VolumeBytes: 20 << 30, PIDsLimit: 512},
			IdleTimeoutSeconds: &idle,
		}},
		CodingAgents:            []CodingAgentPolicy{{Provider: "codex", Modes: []protocol.CodingAgentMode{protocol.CodingAgentApprove}}},
		SecurityProfileRevision: "runtime-security-v1",
		NetworkPolicyRevision:   "runtime-network-v1",
		GitBrokerOrigin:         "https://git.example.test",
	}
	production := base
	if production.initialize() == nil {
		t.Fatal("Local Docker Driver was accepted outside development mode")
	}
	development := base
	development.development = true
	if err := development.initialize(); err != nil {
		t.Fatalf("development Local Docker Driver was rejected: %v", err)
	}
}
