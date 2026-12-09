package relayconnections

import (
	"bytes"
	"context"
	"encoding/base64"
	"testing"
	"time"

	"github.com/domainry/praxis-control/internal/composition/runtimeconnections"
	"github.com/domainry/praxis-control/internal/composition/runtimeidentityclient"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

type runtimeStub struct{ connection runtimeconnections.Connection }

func (stub runtimeStub) ResolveVerified(context.Context, time.Time, string, string) (runtimeconnections.Connection, error) {
	return stub.connection, nil
}

type nodeStub struct{ registration domain.NodeRegistration }

func (stub nodeStub) LoadNodeRegistration(context.Context, domain.NodeID) (domain.NodeRegistration, error) {
	return stub.registration, nil
}

type ticketStub struct {
	now      time.Time
	requests []runtimeidentityclient.RelayTicketRequest
	owner    runtimeconnections.Connection
}

func (stub *ticketStub) IssueRelayTicket(_ context.Context, request runtimeidentityclient.RelayTicketRequest) (runtimeidentityclient.RelayTicket, error) {
	stub.requests = append(stub.requests, request)
	return runtimeidentityclient.RelayTicket{
		AccessToken: "ticket-" + request.Purpose, ExpiresAt: stub.now.Add(request.TTL),
		TenantID: stub.owner.TenantID, UserID: stub.owner.UserID, RuntimeID: stub.owner.RuntimeID,
		ExecutionProfile: stub.owner.ExecutionProfile, NodeID: stub.owner.NodeID, RouteID: request.RouteID,
		Purpose: request.Purpose, AuthorizationRevision: stub.owner.AuthorizationRevision,
		ProofKeyThumbprint: request.ProofKeyThumbprint,
	}, nil
}

func TestCoordinatorBindsNodeAndClientTicketsToDifferentHolderKeys(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	connection := runtimeconnections.Connection{
		Driver: domain.DriverRemoteDocker, TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard", RuntimeID: "runtime-a", NodeID: "node-a",
		Endpoint: "http://127.0.0.1:3000", AccessToken: "runtime-api-access", AccessExpiresAt: now.Add(time.Minute),
		PrincipalAccessToken: "runtime-principal", PrincipalExpiresAt: now.Add(5 * time.Minute),
		ControlToken: "control-access", ControlExpiresAt: now.Add(time.Minute), FencingRevision: 7, AuthorizationRevision: "revision-a",
		SupportsEncryptedRelay: true,
	}
	publicKey := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32))
	issuer := &ticketStub{now: now, owner: connection}
	coordinator, err := Open(
		Config{PublicOrigin: "https://relay.example.test"}, runtimeStub{connection: connection},
		nodeStub{registration: domain.NodeRegistration{NodeID: "node-a", PublicKey: publicKey, RegistrationIssuedAt: now}}, issuer,
	)
	if err != nil {
		t.Fatal(err)
	}
	clientThumbprint := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32))
	result, err := coordinator.IssueWorkspaceConnection(t.Context(), now, "tenant-a", "user-a", "workspace-a", "runtime-a", clientThumbprint)
	if err != nil || result.Relay == nil || len(issuer.requests) != 2 {
		t.Fatalf("result=%v requests=%v err=%v", result, issuer.requests, err)
	}
	if issuer.requests[0].Purpose != nodeTunnelPurpose || issuer.requests[0].ProofKeyThumbprint == clientThumbprint ||
		issuer.requests[1].Purpose != clientPurpose || issuer.requests[1].ProofKeyThumbprint != clientThumbprint {
		t.Fatalf("Holder key binding mismatch: %+v", issuer.requests)
	}
	commands, err := coordinator.RelayCommands("node-a", now)
	if err != nil || len(commands) != 1 {
		t.Fatalf("commands=%v err=%v", commands, err)
	}
}

func TestCoordinatorRejectsWorkspaceOwnerMismatch(t *testing.T) {
	now := time.Now().UTC()
	connection := runtimeconnections.Connection{TenantID: "tenant-a", UserID: "user-a", RuntimeID: "runtime-a"}
	issuer := &ticketStub{now: now, owner: connection}
	coordinator, err := Open(
		Config{PublicOrigin: "https://relay.example.test"}, runtimeStub{connection: connection},
		nodeStub{}, issuer,
	)
	if err != nil {
		t.Fatal(err)
	}
	thumbprint := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32))
	if _, err := coordinator.IssueWorkspaceConnection(t.Context(), now, "tenant-a", "user-b", "workspace-a", "runtime-a", thumbprint); err == nil {
		t.Fatal("cross-user Runtime connection was accepted")
	}
}

func TestCoordinatorUsesRestrictedGatewayForKubernetesRuntime(t *testing.T) {
	now := time.Date(2026, 12, 9, 13, 0, 0, 0, time.UTC)
	connection := runtimeconnections.Connection{
		Driver: domain.DriverKubernetes, TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard", RuntimeID: "runtime-a",
		Endpoint:    "http://prx-runtime-0123456789abcdef0123456789abcdef.praxis-runtimes.svc:3000",
		AccessToken: "runtime-api-access", AccessExpiresAt: now.Add(time.Minute),
	}
	issuer := &ticketStub{now: now, owner: connection}
	coordinator, err := Open(
		Config{PublicOrigin: "https://relay.example.test", RuntimeGatewayPublicOrigin: "https://console.example.test/api/runtime"},
		runtimeStub{connection: connection}, nodeStub{}, issuer,
	)
	if err != nil {
		t.Fatal(err)
	}
	thumbprint := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32))
	result, err := coordinator.IssueWorkspaceConnection(t.Context(), now, "tenant-a", "user-a", "workspace-a", "runtime-a", thumbprint)
	if err != nil {
		t.Fatal(err)
	}
	if result.Endpoint != "https://console.example.test/api/runtime/v1/runtimes/0123456789abcdef0123456789abcdef" ||
		result.NodeID != "" || result.Relay != nil || result.Access.Token != connection.AccessToken || len(issuer.requests) != 0 {
		t.Fatalf("Kubernetes Runtime Gateway connection is invalid: %+v", result)
	}
}
