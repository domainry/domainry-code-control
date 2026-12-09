package runtimecontrol

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

func TestRuntimeAccessSecretsAreScopedAndRedacted(t *testing.T) {
	secrets := openTestRuntimeAccessSecrets(t)
	spec := accessTestSpec()
	first, err := secrets.Derive(spec)
	if err != nil {
		t.Fatal(err)
	}
	second, err := secrets.Derive(spec)
	if err != nil || first != second {
		t.Fatal("Runtime access derivation is not stable")
	}
	otherTenant := spec
	otherTenant.TenantID = "tenant-b"
	third, err := secrets.Derive(otherTenant)
	if err != nil || first == third {
		t.Fatal("Runtime access derivation is not tenant scoped")
	}
	formatted := fmt.Sprintf("%v %#v", secrets, secrets)
	if strings.Contains(formatted, first) || !strings.Contains(formatted, "[redacted]") {
		t.Fatalf("Runtime access secret leaked through formatting: %s", formatted)
	}
	secrets.Close()
	if _, err := secrets.Derive(spec); err == nil {
		t.Fatal("closed Runtime access key remained usable")
	}
}

func TestBootstrapIssuerProducesOneOwnedTenantScopedEnvelope(t *testing.T) {
	secrets := openTestRuntimeAccessSecrets(t)
	defer secrets.Close()
	now := time.Date(2026, 12, 9, 13, 0, 0, 0, time.UTC)
	identity := &fakeRuntimeIdentityAuthority{bootstrap: domain.RuntimeIdentityBootstrap{
		IdentityEndpoint: "https://identity.example.com/praxis/public/runtime-principals/exchange",
		BootstrapID:      "bootstrap-a", BootstrapSecret: "identity-secret", Audience: domain.RuntimePrincipalAudience,
		ExecutionProfile: "standard", ExpiresAt: now.Add(time.Minute),
	}}
	issuer, err := NewBootstrapIssuer(identity, secrets)
	if err != nil {
		t.Fatal(err)
	}
	issuer.now = func() time.Time { return now }
	owner := domain.Owner{TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard"}
	bootstrap, err := issuer.IssueBootstrap(t.Context(), owner, accessTestSpec())
	if err != nil {
		t.Fatal(err)
	}
	var envelope protocol.RuntimeBootstrap
	if err := bootstrap.Deliver(t.Context(), func(payload []byte) error {
		return json.Unmarshal(payload, &envelope)
	}); err != nil {
		t.Fatal(err)
	}
	if envelope.AccessSecret == "" || envelope.RuntimeID != "runtime-a" || envelope.Identity.BootstrapSecret != "identity-secret" ||
		envelope.Identity.IdentityEndpoint != identity.bootstrap.IdentityEndpoint || identity.calls != 1 {
		t.Fatalf("Runtime bootstrap envelope is invalid: runtime=%q endpoint=%q calls=%d", envelope.RuntimeID, envelope.Identity.IdentityEndpoint, identity.calls)
	}
	if err := bootstrap.Deliver(context.Background(), func([]byte) error { return nil }); err == nil {
		t.Fatal("Runtime bootstrap was delivered more than once")
	}
}

type fakeRuntimeIdentityAuthority struct {
	bootstrap domain.RuntimeIdentityBootstrap
	calls     int
}

func (authority *fakeRuntimeIdentityAuthority) IssueRuntimeBootstrap(_ context.Context, owner domain.Owner, spec domain.RuntimeSpec, _ time.Time) (domain.RuntimeIdentityBootstrap, error) {
	authority.calls++
	if owner.TenantID != spec.TenantID {
		return domain.RuntimeIdentityBootstrap{}, domain.ErrInvalid
	}
	return authority.bootstrap, nil
}

func openTestRuntimeAccessSecrets(t *testing.T) *RuntimeAccessSecrets {
	t.Helper()
	key := make([]byte, runtimeAccessKeyBytes)
	for index := range key {
		key[index] = byte(index + 1)
	}
	path := filepath.Join(t.TempDir(), "runtime-access.key")
	if err := os.WriteFile(path, []byte(base64.RawURLEncoding.EncodeToString(key)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PRAXIS_CONTROL_RUNTIME_ACCESS_KEY_FILE", path)
	secrets, err := OpenRuntimeAccessSecretsFromEnvironment()
	if err != nil {
		t.Fatal(err)
	}
	return secrets
}

func accessTestSpec() domain.RuntimeSpec {
	return domain.RuntimeSpec{
		TenantID: "tenant-a", RuntimeID: "runtime-a", OwnerKey: "owner-a", Driver: domain.DriverKubernetes,
		Image:                   domain.Image{Reference: "registry.example.com/praxis/runtime", Digest: "sha256:" + strings.Repeat("a", 64)},
		Resources:               domain.ResourceProfile{CPUCount: 2, MemoryBytes: 4 << 30, VolumeBytes: 20 << 30, PIDLimit: 512, IdleTimeout: 30 * time.Minute, ReadOnlyRootFS: true},
		SecurityProfileRevision: "restricted-v1", NetworkPolicyRevision: "egress-v1", FencingRevision: 1,
	}
}
