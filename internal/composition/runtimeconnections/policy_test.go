package runtimeconnections

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

func TestPolicyRejectsSSRFAndUnregisteredNodeEndpoints(t *testing.T) {
	policy, err := ParsePolicy([]byte(`{"nodes":[{"node_id":"node-a","scheme":"http","host":"10.20.30.40","port_min":30000,"port_max":30100}]}`), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := policy.ValidateEndpoint("node-a", "http://10.20.30.40:30042"); err != nil {
		t.Fatal(err)
	}
	for _, endpoint := range []string{
		"http://169.254.169.254:30042", "http://127.0.0.1:30042", "http://10.20.30.40:80",
		"http://10.20.30.40:30042/metadata", "http://user:password@10.20.30.40:30042", "https://10.20.30.40:30042",
	} {
		if _, err := policy.ValidateEndpoint("node-a", endpoint); err == nil {
			t.Fatalf("unsafe endpoint accepted: %s", endpoint)
		}
	}
	if _, err := policy.ValidateEndpoint("node-b", "http://10.20.30.40:30042"); err == nil {
		t.Fatal("unregistered Node endpoint accepted")
	}
}

func TestKubernetesRegistryPublishesExpiringCapabilityNotRootSecret(t *testing.T) {
	policy, err := ParsePolicy([]byte(`{"nodes":[{"node_id":"node-a","scheme":"http","host":"10.20.30.40","port_min":30000,"port_max":30100}]}`), false)
	if err != nil {
		t.Fatal(err)
	}
	policy.kubernetesNamespace = "praxis-runtimes"
	registry, err := NewRegistry(policy)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 9, 13, 0, 0, 0, time.UTC)
	secret := []byte(base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef")))
	spec := domain.RuntimeSpec{
		TenantID: "tenant-a", RuntimeID: "runtime-a", OwnerKey: "owner-a", Driver: domain.DriverKubernetes,
		Image:                   domain.Image{Reference: "registry.example.com/praxis/runtime", Digest: "sha256:" + strings.Repeat("a", 64)},
		Resources:               domain.ResourceProfile{CPUCount: 2, MemoryBytes: 4 << 30, VolumeBytes: 20 << 30, PIDLimit: 512, IdleTimeout: 30 * time.Minute, ReadOnlyRootFS: true},
		SecurityProfileRevision: "restricted-v1", NetworkPolicyRevision: "egress-v1", FencingRevision: 1,
	}
	observation := domain.Observation{
		TenantID: spec.TenantID, RuntimeID: spec.RuntimeID, OwnerKey: spec.OwnerKey, Driver: spec.Driver,
		ImageDigest: spec.Image.Digest, SecurityProfileRevision: spec.SecurityProfileRevision,
		NetworkPolicyRevision: spec.NetworkPolicyRevision, FencingRevision: spec.FencingRevision,
		State: domain.StateReady, Endpoint: "http://prx-runtime-0123456789abcdef0123456789abcdef.praxis-runtimes.svc:3000", ObservedAt: now,
	}
	observation.KubernetesLaunchReceipt = &domain.KubernetesLaunchReceipt{
		TenantID: spec.TenantID, RuntimeID: spec.RuntimeID, OwnerKey: spec.OwnerKey, ImageDigest: spec.Image.Digest,
		SecurityProfileRevision: spec.SecurityProfileRevision, NetworkPolicyRevision: spec.NetworkPolicyRevision, FencingRevision: spec.FencingRevision,
		PodUID: "pod-uid", PersistentVolumeClaimUID: "pvc-uid", ServiceUID: "service-uid", NetworkPolicyUID: "network-policy-uid",
		LaunchedAt: now.Add(-time.Second), ObservedAt: now,
	}
	owner := domain.Owner{TenantID: spec.TenantID, UserID: "user-a", ExecutionProfile: "standard"}
	if err := registry.RegisterDirectRuntime(owner, spec, observation, secret, now); err != nil {
		t.Fatal(err)
	}
	connection, found := registry.resolve(now, spec.TenantID, string(spec.RuntimeID))
	if !found || connection.AccessToken == string(secret) || connection.AccessExpiresAt != now.Add(time.Minute) {
		t.Fatalf("Runtime access capability was not bounded: %+v", connection)
	}
	expires := strconv.FormatInt(connection.AccessExpiresAt.UnixMilli(), 10)
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte("praxis-runtime-access-v1:v1:" + expires))
	expected := "v1." + expires + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(connection.AccessToken), []byte(expected)) {
		t.Fatal("Runtime access capability signature does not match the Runtime verifier contract")
	}
}

func TestPolicyRejectsDuplicateAndUnknownFields(t *testing.T) {
	for _, content := range []string{
		`{"nodes":[{"node_id":"node-a","node_id":"node-b","scheme":"http","host":"10.20.30.40","port_min":30000,"port_max":30100}]}`,
		`{"nodes":[{"node_id":"node-a","scheme":"http","host":"10.20.30.40","host":"10.20.30.41","port_min":30000,"port_max":30100}]}`,
		`{"nodes":[{"node_id":"node-a","scheme":"http","host":"10.20.30.40","port_min":30000,"port_max":30100,"allow_metadata":true}]}`,
	} {
		if _, err := ParsePolicy([]byte(content), false); err == nil {
			t.Fatalf("unsafe policy accepted: %s", content)
		}
	}
}

func TestRegistryIsTenantScopedExpiresAndRedactsAccess(t *testing.T) {
	policy, err := ParsePolicy([]byte(`{"nodes":[{"node_id":"node-a","scheme":"http","host":"10.20.30.40","port_min":30000,"port_max":30100}]}`), false)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	connection := Connection{
		Driver: domain.DriverRemoteDocker, TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard", RuntimeID: "runtime-a", NodeID: "node-a",
		Endpoint: "http://10.20.30.40:30042", AccessToken: "secret-runtime-access", AccessExpiresAt: now.Add(time.Minute),
		PrincipalAccessToken: "secret-principal-access", PrincipalExpiresAt: now.Add(5 * time.Minute),
		ControlToken: "secret-control-access", ControlExpiresAt: now.Add(time.Minute), FencingRevision: 4, AuthorizationRevision: "revision-a",
	}
	registry, err := NewRegistry(policy)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.ValidateNodeConnections("node-a", []Connection{connection}, now); err != nil {
		t.Fatal(err)
	}
	registry.ReplaceNodeConnections("node-a", []Connection{connection})
	if _, found := registry.resolve(now, "tenant-b", "runtime-a"); found {
		t.Fatal("cross-tenant Runtime connection resolved")
	}
	if _, found := registry.resolve(now.Add(2*time.Minute), "tenant-a", "runtime-a"); found {
		t.Fatal("expired Runtime connection resolved")
	}
	formatted := fmt.Sprintf("%v %#v", connection, connection)
	if strings.Contains(formatted, connection.AccessToken) || strings.Contains(formatted, connection.PrincipalAccessToken) || strings.Contains(formatted, connection.ControlToken) || !strings.Contains(formatted, "[redacted]") {
		t.Fatalf("Runtime access token leaked: %s", formatted)
	}
}

func TestLocalDockerEndpointIsDevelopmentLoopbackOnly(t *testing.T) {
	policy := &Policy{development: true}
	if _, err := policy.ValidateDirectEndpoint(domain.DriverLocalDocker, "http://127.0.0.1:49152"); err != nil {
		t.Fatalf("development loopback endpoint rejected: %v", err)
	}
	for _, endpoint := range []string{"http://localhost:49152", "http://0.0.0.0:49152", "http://127.0.0.1:0", "https://127.0.0.1:49152", "http://127.0.0.1:49152/path"} {
		if _, err := policy.ValidateDirectEndpoint(domain.DriverLocalDocker, endpoint); err == nil {
			t.Fatalf("unsafe Local Docker endpoint accepted: %s", endpoint)
		}
	}
	policy.development = false
	if _, err := policy.ValidateDirectEndpoint(domain.DriverLocalDocker, "http://127.0.0.1:49152"); err == nil {
		t.Fatal("Local Docker endpoint accepted outside development mode")
	}
}
