package localdockerdriver

import (
	"strings"
	"testing"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

func testIdentity() domain.Identity {
	return domain.Identity{TenantID: "tenant-a", RuntimeID: "runtime-a", OwnerKey: "owner-a", FencingRevision: 1}
}

func testSpec() domain.RuntimeSpec {
	return domain.RuntimeSpec{
		TenantID: "tenant-a", RuntimeID: "runtime-a", OwnerKey: "owner-a", Driver: domain.DriverLocalDocker,
		Image:                   domain.Image{Reference: "registry.example/praxis-code", Digest: "sha256:" + strings.Repeat("b", 64)},
		Resources:               domain.ResourceProfile{CPUCount: 2, MemoryBytes: 2 << 30, VolumeBytes: 10 << 30, PIDLimit: 512, IdleTimeout: 30 * time.Minute, ReadOnlyRootFS: true},
		SecurityProfileRevision: "runtime-security-v1", NetworkPolicyRevision: "runtime-network-v1", FencingRevision: 1,
	}
}

func TestRuntimeCreatePlanHasNoHostOrCredentialEscape(t *testing.T) {
	config := validTestConfig()
	driver := &Driver{config: config}
	names, err := namesFor(testIdentity())
	if err != nil {
		t.Fatal(err)
	}
	arguments, err := driver.runtimeCreateArguments(testSpec(), names)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(arguments, "\n")
	for _, required := range []string{"--read-only", "--cap-drop\nALL", "no-new-privileges=true", "seccomp=builtin", "127.0.0.1::3000", "HTTPS_PROXY=" + egressProxyURL} {
		if !strings.Contains(joined, required) {
			t.Fatalf("missing Runtime isolation argument %q", required)
		}
	}
	for _, forbidden := range []string{"/var/run/docker.sock", "host.docker.internal", "host-gateway", "--privileged", "--network\nhost"} {
		if strings.Contains(joined, forbidden) {
			t.Fatalf("forbidden Runtime argument %q", forbidden)
		}
	}
}

func TestForbiddenEnvironmentRecognizesCredentialFamilies(t *testing.T) {
	for _, name := range []string{"AWS_SECRET_ACCESS_KEY", "GITHUB_TOKEN", "DATABASE_DSN", "KUBECONFIG", "SERVICE_PRIVATE_KEY"} {
		if !forbiddenEnvironment(name) {
			t.Fatalf("credential environment %s was accepted", name)
		}
	}
	for _, name := range []string{"PATH", "HOME", "HTTPS_PROXY", "NO_PROXY", "PRAXIS_ADMISSION_TRUST_BUNDLE_FILE"} {
		if forbiddenEnvironment(name) {
			t.Fatalf("safe Runtime environment %s was rejected", name)
		}
	}
}
