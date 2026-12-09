package identityclient

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	identitysdk "github.com/domainry/domainry-identity-sdk"
	identityprincipal "github.com/domainry/domainry-identity-sdk/authorization/principal"
	identitybrowser "github.com/domainry/domainry-identity-sdk/browsergateway"
	identityremote "github.com/domainry/domainry-identity-sdk/remote"
)

const (
	Audience                            = "praxis-control"
	developmentBrowserApplicationSecret = "praxis-control-local-browser-credential-2026"
)

var carrierGradeNAT = netip.MustParsePrefix("100.64.0.0/10")

type Config struct {
	Endpoint                string
	Issuer                  string
	Audience                string
	BrowserCredential       string
	BrowserCredentialFile   string
	Development             bool
	DevelopmentIdentityHost string
}

func ConfigFromEnvironment() (Config, error) {
	development, err := parseBooleanEnvironment("PRAXIS_CONTROL_DEVELOPMENT")
	if err != nil {
		return Config{}, err
	}
	if strings.TrimSpace(os.Getenv("IDENTITY_SERVICE_ACCESS_TOKEN")) != "" ||
		strings.TrimSpace(os.Getenv("IDENTITY_APPLICATION_SERVICE_VERIFIER_ACCESS_TOKEN")) != "" {
		return Config{}, errors.New("praxis-control rejects long-lived Identity credentials")
	}
	if strings.TrimSpace(os.Getenv("IDENTITY_TENANT_ID")) != "" {
		return Config{}, errors.New("praxis-control requires a global Identity application binding")
	}
	browserCredential := strings.TrimSpace(os.Getenv("IDENTITY_BROWSER_APPLICATION_CREDENTIAL"))
	browserCredentialFile := strings.TrimSpace(os.Getenv("IDENTITY_BROWSER_APPLICATION_CREDENTIAL_FILE"))
	if browserCredential == "" && browserCredentialFile == "" && development {
		browserCredential = developmentBrowserApplicationSecret
	}
	config := Config{
		Endpoint: strings.TrimSpace(os.Getenv("IDENTITY_ENDPOINT")), Issuer: strings.TrimSpace(os.Getenv("IDENTITY_ISSUER")),
		Audience: strings.TrimSpace(os.Getenv("IDENTITY_AUDIENCE")), BrowserCredential: browserCredential, BrowserCredentialFile: browserCredentialFile, Development: development,
		DevelopmentIdentityHost: strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_DEVELOPMENT_IDENTITY_HOST")),
	}
	if err := config.Validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func (config Config) Validate() error {
	directCredential := strings.TrimSpace(config.BrowserCredential)
	fileCredential := strings.TrimSpace(config.BrowserCredentialFile)
	if strings.TrimSpace(config.Endpoint) == "" || strings.TrimSpace(config.Issuer) == "" || strings.TrimSpace(config.Audience) != Audience || directCredential == "" && fileCredential == "" {
		return errors.New("Identity endpoint, issuer, and exact Control audience are required")
	}
	if directCredential != "" && fileCredential != "" {
		return errors.New("Control browser Identity credential must have exactly one source")
	}
	developmentHost, err := normalizedDevelopmentHost(config.DevelopmentIdentityHost)
	if err != nil {
		return err
	}
	if !config.Development && developmentHost != "" {
		return errors.New("development Identity host requires development mode")
	}
	_, err = validatedEndpoint(config.Endpoint, config.Development, developmentHost)
	return err
}

type Client struct {
	binding       identitysdk.Binding
	authenticator identitysdk.PrincipalAuthenticator
	authorization identitysdk.Authorization
	permissions   identitysdk.PermissionRegistry
}

func Open(ctx context.Context, config Config) (*Client, error) {
	if ctx == nil || config.Validate() != nil {
		return nil, errors.New("Identity client configuration is invalid")
	}
	developmentHost, err := normalizedDevelopmentHost(config.DevelopmentIdentityHost)
	if err != nil {
		return nil, err
	}
	endpoint, err := validatedEndpoint(config.Endpoint, config.Development, developmentHost)
	if err != nil {
		return nil, err
	}
	httpClient, err := hardenedHTTPClient(endpoint, config.Development, developmentHost)
	if err != nil {
		return nil, err
	}
	factory := identityremote.NewFactory(identityremote.Config{
		Endpoint: endpoint.String(), Issuer: strings.TrimSpace(config.Issuer), Audience: Audience,
		BrowserApplicationCredential:     strings.TrimSpace(config.BrowserCredential),
		BrowserApplicationCredentialFile: strings.TrimSpace(config.BrowserCredentialFile),
		HTTPClient:                       httpClient, UserAgent: "praxis-control", RequestTimeout: 10 * time.Second,
	})
	binding, err := factory.Open(ctx, identitysdk.ApplicationRef{ApplicationKey: identitysdk.ApplicationKey(Audience)})
	if err != nil {
		return nil, err
	}
	closeOnError := func() { _ = binding.Close(context.Background()) }
	global, ok := binding.(identitysdk.GlobalApplicationBinding)
	if !ok || !global.IsGlobalApplication() {
		closeOnError()
		return nil, errors.New("Identity binding is not global")
	}
	authenticator, err := identityprincipal.NewAuthenticator(binding, identityprincipal.Options{MaxCacheTTL: time.Minute})
	if err != nil {
		closeOnError()
		return nil, err
	}
	permissions := binding.Permissions()
	if permissions == nil {
		closeOnError()
		return nil, errors.New("Identity permission registry is unavailable")
	}
	return &Client{binding: binding, authenticator: authenticator, authorization: binding.Authorization(), permissions: permissions}, nil
}

func (client *Client) Authenticator() identitysdk.PrincipalAuthenticator {
	if client == nil {
		return nil
	}
	return client.authenticator
}

func (client *Client) Authorization() identitysdk.Authorization {
	if client == nil {
		return nil
	}
	return client.authorization
}

func (client *Client) BrowserGateway(config identitybrowser.Config) (*identitybrowser.Gateway, error) {
	if client == nil || client.binding == nil || config.ApplicationKey != identitysdk.ApplicationKey(Audience) {
		return nil, errors.New("Control browser Identity gateway is invalid")
	}
	return identitybrowser.New(client.binding, config)
}

func (client *Client) ReconcilePermissions(ctx context.Context, sourceOwner string, definitions []identitysdk.PermissionDefinition) error {
	if client == nil || client.permissions == nil || ctx == nil {
		return errors.New("Identity permission registry is unavailable")
	}
	reader, ok := client.permissions.(identitysdk.PermissionSnapshotReader)
	if !ok {
		return errors.New("Identity permission snapshot reader is unavailable")
	}
	snapshotRequest := identitysdk.PermissionSourceSnapshotRequest{SourceOwner: sourceOwner}
	snapshot, err := reader.CurrentSourceSnapshot(ctx, snapshotRequest)
	if err != nil || snapshot.ValidateFor(snapshotRequest) != nil {
		return errors.New("Identity permission snapshot is unavailable")
	}
	request, err := identitysdk.NewPermissionReconcileRequest(sourceOwner, snapshot.SnapshotHash, definitions)
	if err != nil {
		return err
	}
	receipt, err := client.permissions.Reconcile(ctx, request)
	if err != nil {
		return err
	}
	return receipt.ValidateFor(request)
}

func (client *Client) Close(ctx context.Context) error {
	if client == nil || client.binding == nil {
		return nil
	}
	return client.binding.Close(ctx)
}

func validatedEndpoint(raw string, development bool, developmentHTTPHost string) (*url.URL, error) {
	endpoint, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || endpoint.Host == "" || endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" || endpoint.RawPath != "" || endpoint.Path != "" && endpoint.Path != "/" {
		return nil, errors.New("Identity endpoint is invalid")
	}
	host := strings.ToLower(strings.TrimSuffix(endpoint.Hostname(), "."))
	if host == "" {
		return nil, errors.New("Identity endpoint host is invalid")
	}
	scheme := strings.ToLower(endpoint.Scheme)
	loopback := host == "localhost" || host == "127.0.0.1" || host == "::1"
	developmentHTTP := development && scheme == "http" && (loopback || developmentHTTPHost != "" && host == developmentHTTPHost)
	if scheme != "https" && !developmentHTTP {
		return nil, errors.New("Identity endpoint must use HTTPS")
	}
	if loopback && !development {
		return nil, errors.New("loopback Identity endpoint requires development mode")
	}
	port := endpoint.Port()
	if port == "" {
		if scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	parsedPort, err := strconv.ParseUint(port, 10, 16)
	if err != nil || parsedPort == 0 {
		return nil, errors.New("Identity endpoint port is invalid")
	}
	endpoint.Scheme = scheme
	endpoint.Host = net.JoinHostPort(host, port)
	endpoint.Path = ""
	return endpoint, nil
}

func hardenedHTTPClient(endpoint *url.URL, development bool, developmentHTTPHost string) (*http.Client, error) {
	if endpoint == nil {
		return nil, errors.New("Identity endpoint is required")
	}
	host, port := endpoint.Hostname(), endpoint.Port()
	resolver := net.DefaultResolver
	dialer := &net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
	dialContext := func(ctx context.Context, network, address string) (net.Conn, error) {
		if network != "tcp" && network != "tcp4" && network != "tcp6" {
			return nil, errors.New("Identity transport network is forbidden")
		}
		addressHost, addressPort, err := net.SplitHostPort(address)
		if err != nil || !strings.EqualFold(strings.TrimSuffix(addressHost, "."), host) || addressPort != port {
			return nil, errors.New("Identity transport destination changed")
		}
		addresses, err := resolveAddresses(ctx, resolver, host)
		if err != nil {
			return nil, errors.New("resolve Identity endpoint")
		}
		for _, resolved := range addresses {
			if !allowedIdentityAddress(resolved, development, host, developmentHTTPHost) {
				continue
			}
			connection, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(resolved.String(), port))
			if dialErr == nil {
				return connection, nil
			}
		}
		return nil, errors.New("Identity endpoint has no allowed address")
	}
	transport := &http.Transport{
		Proxy: nil, DialContext: dialContext, ForceAttemptHTTP2: true,
		MaxIdleConns: 20, MaxIdleConnsPerHost: 10, MaxConnsPerHost: 20, IdleConnTimeout: time.Minute,
		TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 10 * time.Second, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}
	return &http.Client{
		Transport: transport, Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, nil
}

func resolveAddresses(ctx context.Context, resolver *net.Resolver, host string) ([]netip.Addr, error) {
	if address, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{address.Unmap()}, nil
	}
	addresses, err := resolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	result := make([]netip.Addr, 0, len(addresses))
	for _, address := range addresses {
		result = append(result, address.Unmap())
	}
	return result, nil
}

func allowedIdentityAddress(address netip.Addr, development bool, configuredHost string, developmentHTTPHost string) bool {
	if !address.IsValid() || address.IsUnspecified() || address.IsMulticast() || address.IsLinkLocalMulticast() || address.IsLinkLocalUnicast() || carrierGradeNAT.Contains(address) {
		return false
	}
	loopbackHost := configuredHost == "localhost" || configuredHost == "127.0.0.1" || configuredHost == "::1"
	if development && loopbackHost {
		return address.IsLoopback()
	}
	if development && developmentHTTPHost != "" && configuredHost == developmentHTTPHost {
		return !address.IsLoopback()
	}
	return !address.IsLoopback()
}

func normalizedDevelopmentHost(value string) (string, error) {
	value = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(value), "."))
	if value == "" {
		return "", nil
	}
	if len(value) > 253 || net.ParseIP(value) != nil {
		return "", errors.New("development Identity host must be a DNS name")
	}
	for _, label := range strings.Split(value, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", errors.New("development Identity host must be a DNS name")
		}
		for _, character := range label {
			if character < 'a' || character > 'z' {
				if character < '0' || character > '9' {
					if character != '-' {
						return "", errors.New("development Identity host must be a DNS name")
					}
				}
			}
		}
	}
	return value, nil
}

func parseBooleanEnvironment(name string) (bool, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" || value == "false" {
		return false, nil
	}
	if value == "true" {
		return true, nil
	}
	return false, errors.New(name + " must be true or false")
}
