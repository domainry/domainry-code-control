package localdockerdriver

import (
	"strings"
	"testing"
)

func validTestConfig() Config {
	return Config{
		DataDirectory:                 "/var/lib/praxis-control/local-docker",
		EgressBrokerImage:             "registry.example/praxis-node@sha256:" + strings.Repeat("a", 64),
		EgressDestinations:            []string{"api.openai.com"},
		VolumeDriver:                  "local",
		VolumeQuotaOptionTemplate:     "size={bytes}",
		VolumeOptions:                 []string{"type=tmpfs"},
		AdmissionTrustBundleFile:      "/run/praxis/admission.json",
		DevelopmentIdentityContainer:  "praxis-identity-development",
		DevelopmentGatewayContainer:   "praxis-model-development",
		DevelopmentGitBrokerContainer: "praxis-git-broker-development",
		SecurityProfileRevision:       "runtime-security-v1",
		NetworkPolicyRevision:         "runtime-network-v1",
	}
}

func TestConfigRejectsMutableImagesAndAmbiguousDestinations(t *testing.T) {
	valid := validTestConfig()
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid configuration rejected: %v", err)
	}
	mutable := valid
	mutable.EgressBrokerImage = "registry.example/praxis-node:latest"
	if mutable.Validate() == nil {
		t.Fatal("mutable Egress Broker image accepted")
	}
	duplicate := valid
	duplicate.EgressDestinations = []string{"api.openai.com", "api.openai.com"}
	if duplicate.Validate() == nil {
		t.Fatal("duplicate Egress destination accepted")
	}
	metadata := valid
	metadata.EgressDestinations = []string{"169.254.169.254"}
	if metadata.Validate() == nil {
		t.Fatal("IP Egress destination accepted")
	}
}

func TestResourceNamesDoNotExposeTenantOrOwnerIdentifiers(t *testing.T) {
	identity := testIdentity()
	names, err := namesFor(identity)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{names.container, names.network, names.ownerVolume} {
		if strings.Contains(value, identity.TenantID) || strings.Contains(value, string(identity.OwnerKey)) || strings.Contains(value, string(identity.RuntimeID)) {
			t.Fatalf("resource name exposes an identity: %s", value)
		}
	}
}
