package identityclient

import (
	"net/http"
	"net/netip"
	"testing"
)

func TestConfigRequiresExactAudienceAndSecureEndpoint(t *testing.T) {
	valid := Config{Endpoint: "https://identity.internal", Issuer: "https://identity.internal", Audience: Audience, BrowserCredential: "browser-credential"}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []Config{
		{Endpoint: "http://identity.internal", Issuer: valid.Issuer, Audience: Audience, BrowserCredential: valid.BrowserCredential},
		{Endpoint: valid.Endpoint + "/identity", Issuer: valid.Issuer, Audience: Audience, BrowserCredential: valid.BrowserCredential},
		{Endpoint: valid.Endpoint, Issuer: valid.Issuer, Audience: "praxis-secret", BrowserCredential: valid.BrowserCredential},
		{Endpoint: "https://127.0.0.1", Issuer: valid.Issuer, Audience: Audience, BrowserCredential: valid.BrowserCredential},
		{Endpoint: valid.Endpoint, Issuer: valid.Issuer, Audience: Audience},
		{Endpoint: valid.Endpoint, Issuer: valid.Issuer, Audience: Audience, BrowserCredential: valid.BrowserCredential, BrowserCredentialFile: "/run/secrets/control-browser-credential"},
	} {
		if err := invalid.Validate(); err == nil {
			t.Fatalf("accepted invalid config: %+v", invalid)
		}
	}
	development := Config{Endpoint: "http://127.0.0.1:8081", Issuer: "http://127.0.0.1:8081", Audience: Audience, BrowserCredential: developmentBrowserApplicationSecret, Development: true}
	if err := development.Validate(); err != nil {
		t.Fatal(err)
	}
	containerDevelopment := Config{
		Endpoint: "http://identity:31810", Issuer: "http://localhost:31810", Audience: Audience, BrowserCredential: developmentBrowserApplicationSecret,
		Development: true, DevelopmentIdentityHost: "identity",
	}
	if err := containerDevelopment.Validate(); err != nil {
		t.Fatal(err)
	}
	containerDevelopment.DevelopmentIdentityHost = ""
	if err := containerDevelopment.Validate(); err == nil {
		t.Fatal("development container HTTP endpoint accepted without an exact host allowlist")
	}
	containerDevelopment.DevelopmentIdentityHost = "identity"
	containerDevelopment.Development = false
	if err := containerDevelopment.Validate(); err == nil {
		t.Fatal("development host allowlist accepted outside development mode")
	}
}

func TestConfigAcceptsPrivateBrowserCredentialFile(t *testing.T) {
	config := Config{Endpoint: "https://identity.internal", Issuer: "https://identity.internal", Audience: Audience, BrowserCredentialFile: "/run/secrets/control-browser-credential"}
	if err := config.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestEnvironmentRejectsLongLivedIdentityCredentials(t *testing.T) {
	t.Setenv("IDENTITY_ENDPOINT", "http://127.0.0.1:8081")
	t.Setenv("IDENTITY_ISSUER", "http://127.0.0.1:8081")
	t.Setenv("IDENTITY_AUDIENCE", Audience)
	t.Setenv("PRAXIS_CONTROL_DEVELOPMENT", "true")
	t.Setenv("IDENTITY_SERVICE_ACCESS_TOKEN", "long-lived-secret")
	if _, err := ConfigFromEnvironment(); err == nil {
		t.Fatal("long-lived Identity credential was accepted")
	}
}

func TestHardenedHTTPClientDisablesProxyAndRedirects(t *testing.T) {
	endpoint, err := validatedEndpoint("https://identity.internal", false, "")
	if err != nil {
		t.Fatal(err)
	}
	client, err := hardenedHTTPClient(endpoint, false, "")
	if err != nil {
		t.Fatal(err)
	}
	transport, ok := client.Transport.(*http.Transport)
	if !ok || transport.Proxy != nil || transport.DialContext == nil || client.CheckRedirect == nil {
		t.Fatalf("Identity transport is not hardened: %#v", client.Transport)
	}
	request, _ := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err := client.CheckRedirect(request, []*http.Request{request}); err != http.ErrUseLastResponse {
		t.Fatalf("redirect policy returned %v", err)
	}
}

func TestIdentityAddressPolicyRejectsMetadataAndLoopbackInProduction(t *testing.T) {
	for _, value := range []string{"0.0.0.0", "127.0.0.1", "169.254.169.254", "100.64.0.1", "ff02::1"} {
		if allowedIdentityAddress(netip.MustParseAddr(value), false, "identity.internal", "") {
			t.Fatalf("allowed forbidden Identity address %s", value)
		}
	}
	if !allowedIdentityAddress(netip.MustParseAddr("127.0.0.1"), true, "127.0.0.1", "") {
		t.Fatal("development loopback Identity endpoint was rejected")
	}
	if !allowedIdentityAddress(netip.MustParseAddr("172.20.0.2"), true, "identity", "identity") {
		t.Fatal("explicit development container Identity endpoint was rejected")
	}
	for _, value := range []string{"127.0.0.1", "169.254.169.254", "100.64.0.1", "ff02::1"} {
		if allowedIdentityAddress(netip.MustParseAddr(value), true, "identity", "identity") {
			t.Fatalf("development container host allowed forbidden address %s", value)
		}
	}
}
