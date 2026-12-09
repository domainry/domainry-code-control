package runtimeidentityclient

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	identity "github.com/domainry/praxis-identity/serviceidentity"
)

const applicationKey = "praxis-control"

type Config struct {
	Endpoint        string
	KeyID           string
	PrivateKeyFile  string
	Development     bool
	DevelopmentHost string
}

func ConfigFromEnvironment() (Config, error) {
	development := false
	if raw := strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_DEVELOPMENT")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, errors.New("PRAXIS_CONTROL_DEVELOPMENT is invalid")
		}
		development = parsed
	}
	config := Config{
		Endpoint:        strings.TrimSpace(os.Getenv("IDENTITY_ENDPOINT")),
		KeyID:           strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_WORKLOAD_KEY_ID")),
		PrivateKeyFile:  strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_WORKLOAD_PRIVATE_KEY_FILE")),
		Development:     development,
		DevelopmentHost: strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_DEVELOPMENT_IDENTITY_HOST")),
	}
	if config.Endpoint == "" || config.KeyID == "" || config.PrivateKeyFile == "" {
		return Config{}, errors.New("Control workload identity configuration is required")
	}
	return config, nil
}

type Client struct {
	identity *identity.Client
}

type RelayTicketRequest struct {
	TenantID           string
	RuntimeAccessToken string
	RouteID            string
	Purpose            string
	ProofKeyThumbprint string
	TTL                time.Duration
}

func (value RelayTicketRequest) String() string {
	return "runtimeidentityclient.RelayTicketRequest{runtime_access_token:[redacted]}"
}

func (value RelayTicketRequest) GoString() string { return value.String() }

type RelayTicket struct {
	AccessToken           string
	ExpiresAt             time.Time
	TenantID              string
	UserID                string
	RuntimeID             string
	ExecutionProfile      string
	NodeID                string
	RouteID               string
	Purpose               string
	AuthorizationRevision string
	ProofKeyThumbprint    string
}

func (value RelayTicket) String() string {
	return "runtimeidentityclient.RelayTicket{access_token:[redacted]}"
}

func (value RelayTicket) GoString() string { return value.String() }

func Open(config Config) (*Client, error) {
	client, err := identity.NewClient(identity.ClientConfig{
		Endpoint: config.Endpoint, ApplicationKey: applicationKey, KeyID: config.KeyID,
		PrivateKeyFile: config.PrivateKeyFile, Development: config.Development,
		DevelopmentHost: config.DevelopmentHost,
	})
	if err != nil {
		return nil, err
	}
	return &Client{identity: client}, nil
}

func (client *Client) ExpectedFencingRevision(spec domain.RuntimeSpec) (string, error) {
	if client == nil || client.identity == nil || spec.Validate() != nil {
		return "", domain.ErrInvalid
	}
	token, err := identity.RuntimeFencingToken(string(spec.RuntimeID), string(spec.OwnerKey), spec.FencingRevision)
	if err != nil {
		return "", err
	}
	return identity.RuntimeFencingRevision(token)
}

func (client *Client) IssueRuntimeBootstrap(
	ctx context.Context,
	owner domain.Owner,
	spec domain.RuntimeSpec,
	now time.Time,
) (domain.RuntimeIdentityBootstrap, error) {
	if client == nil || client.identity == nil || ctx == nil || owner.Validate() != nil || spec.Validate() != nil ||
		owner.TenantID != spec.TenantID || spec.Driver != domain.DriverRemoteDocker || now.IsZero() {
		return domain.RuntimeIdentityBootstrap{}, domain.ErrInvalid
	}
	fencingToken, err := identity.RuntimeFencingToken(string(spec.RuntimeID), string(spec.OwnerKey), spec.FencingRevision)
	if err != nil {
		return domain.RuntimeIdentityBootstrap{}, err
	}
	credential, err := client.identity.IssueRuntimeBootstrap(ctx, identity.RuntimeBootstrapRequest{
		TenantID: owner.TenantID, UserID: owner.UserID, RuntimeID: string(spec.RuntimeID), ExecutionProfile: owner.ExecutionProfile,
		NodeID: string(spec.NodeID), ImageDigest: spec.Image.Digest, FencingToken: fencingToken,
		Audience: domain.RuntimePrincipalAudience, Capabilities: []string{"code.runtime.execute"}, TTL: 5 * time.Minute,
	})
	if err != nil {
		return domain.RuntimeIdentityBootstrap{}, err
	}
	result := domain.RuntimeIdentityBootstrap{
		IdentityEndpoint: credential.IdentityEndpoint, BootstrapID: credential.BootstrapID, BootstrapSecret: credential.BootstrapSecret,
		Audience: credential.Audience, ExecutionProfile: credential.ExecutionProfile, ExpiresAt: credential.ExpiresAt,
	}
	if result.Validate(now) != nil {
		return domain.RuntimeIdentityBootstrap{}, domain.ErrInvalid
	}
	return result, nil
}

func (client *Client) IntrospectRuntimePrincipal(
	ctx context.Context,
	tenantID string,
	accessToken string,
	audience string,
) (domain.RuntimePrincipal, error) {
	if client == nil || client.identity == nil || ctx == nil {
		return domain.RuntimePrincipal{}, domain.ErrInvalid
	}
	result, err := client.identity.IntrospectRuntimePrincipal(ctx, tenantID, accessToken, audience)
	if err != nil {
		return domain.RuntimePrincipal{}, err
	}
	if !result.Active {
		return domain.RuntimePrincipal{}, errors.New("runtime principal is inactive")
	}
	principal := domain.RuntimePrincipal{
		TenantID: result.TenantID, UserID: result.UserID, RuntimeID: domain.RuntimeID(result.RuntimeID),
		ExecutionProfile: result.ExecutionProfile, NodeID: domain.NodeID(result.NodeID), ImageDigest: result.ImageDigest,
		Audience: result.Audience, FencingRevision: result.FencingRevision, AuthorizationRevision: result.AuthorizationRevision,
		PublicKeyThumbprint: result.PublicKeyThumbprint, ExpiresAt: result.ExpiresAt,
	}
	return principal, nil
}

func (client *Client) IssueRelayTicket(ctx context.Context, input RelayTicketRequest) (RelayTicket, error) {
	if client == nil || client.identity == nil || ctx == nil {
		return RelayTicket{}, domain.ErrInvalid
	}
	credential, err := client.identity.IssueConnectionTicket(ctx, identity.ConnectionTicketRequest{
		TenantID: input.TenantID, RuntimeAccessToken: input.RuntimeAccessToken,
		RuntimeAudience: domain.RuntimePrincipalAudience, Audience: "praxis-relay", RouteID: input.RouteID,
		Purpose: input.Purpose, ProofKeyThumbprint: input.ProofKeyThumbprint, TTL: input.TTL,
	})
	if err != nil {
		return RelayTicket{}, err
	}
	return RelayTicket{
		AccessToken: credential.AccessToken, ExpiresAt: credential.ExpiresAt,
		TenantID: credential.TenantID, UserID: credential.UserID, RuntimeID: credential.RuntimeID,
		ExecutionProfile: credential.ExecutionProfile, NodeID: credential.NodeID,
		RouteID: credential.RouteID, Purpose: credential.Purpose,
		AuthorizationRevision: credential.AuthorizationRevision, ProofKeyThumbprint: credential.ProofKeyThumbprint,
	}, nil
}
