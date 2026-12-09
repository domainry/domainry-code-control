package runtimeconnections

import (
	"fmt"
	"strings"
	"testing"
	"time"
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
		TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard", RuntimeID: "runtime-a", NodeID: "node-a",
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
