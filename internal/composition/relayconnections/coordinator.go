package relayconnections

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/domainry/praxis-control/internal/composition/runtimeconnections"
	"github.com/domainry/praxis-control/internal/composition/runtimeidentityclient"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v8"
)

const (
	relayAudience     = "praxis-relay"
	nodeTunnelPurpose = "relay_node_tunnel"
	clientPurpose     = "relay_client_proxy"
	ticketLifetime    = 60 * time.Second
	minimumLifetime   = 5 * time.Second
	maximumRoutes     = 4096
)

var ErrUnavailable = errors.New("Relay connection is unavailable")

type runtimeResolver interface {
	ResolveVerified(context.Context, time.Time, string, string) (runtimeconnections.Connection, error)
}

type nodeResolver interface {
	LoadNodeRegistration(context.Context, domain.NodeID) (domain.NodeRegistration, error)
}

type ticketIssuer interface {
	IssueRelayTicket(context.Context, runtimeidentityclient.RelayTicketRequest) (runtimeidentityclient.RelayTicket, error)
}

type activeRoute struct {
	key                   string
	nodeID                domain.NodeID
	runtimeID             string
	authorizationRevision string
	expiresAt             time.Time
	command               protocol.NodeCommand
	scope                 protocol.RelayRouteScope
}

type Coordinator struct {
	mutex                sync.Mutex
	routes               map[string]activeRoute
	origin               *url.URL
	runtimeGatewayOrigin *url.URL
	runtimes             runtimeResolver
	nodes                nodeResolver
	tickets              ticketIssuer
}

func Open(config Config, runtimes runtimeResolver, nodes nodeResolver, tickets ticketIssuer) (*Coordinator, error) {
	origin, err := normalizeOrigin(config.PublicOrigin, config.Development)
	if err != nil || runtimes == nil || nodes == nil || tickets == nil {
		return nil, errors.New("Relay connection coordinator configuration is invalid")
	}
	var runtimeGatewayOrigin *url.URL
	if config.RuntimeGatewayPublicOrigin != "" {
		runtimeGatewayOrigin, err = normalizeRuntimeGatewayOrigin(config.RuntimeGatewayPublicOrigin, config.Development)
		if err != nil {
			return nil, errors.New("Relay connection coordinator configuration is invalid")
		}
	}
	return &Coordinator{
		routes: make(map[string]activeRoute), origin: origin, runtimeGatewayOrigin: runtimeGatewayOrigin,
		runtimes: runtimes, nodes: nodes, tickets: tickets,
	}, nil
}

func (coordinator *Coordinator) IssueWorkspaceConnection(
	ctx context.Context,
	now time.Time,
	tenantID string,
	userID string,
	workspaceID domain.WorkspaceID,
	runtimeID domain.RuntimeID,
	clientProofKeyThumbprint string,
) (protocol.WorkspaceConnection, error) {
	now = now.UTC()
	if ctx == nil || coordinator == nil || coordinator.origin == nil || !validIdentifier(tenantID) || !validIdentifier(userID) ||
		workspaceID.Validate() != nil || runtimeID.Validate() != nil || !validThumbprint(clientProofKeyThumbprint) || now.IsZero() {
		return protocol.WorkspaceConnection{}, domain.ErrInvalid
	}
	connection, err := coordinator.runtimes.ResolveVerified(ctx, now, tenantID, string(runtimeID))
	if err != nil || connection.TenantID != tenantID || connection.UserID != userID || connection.RuntimeID != string(runtimeID) {
		return protocol.WorkspaceConnection{}, ErrUnavailable
	}
	if connection.NodeID == "" && !connection.SupportsEncryptedRelay {
		return coordinator.issueRuntimeGatewayConnection(workspaceID, runtimeID, connection)
	}
	if !connection.SupportsEncryptedRelay {
		return protocol.WorkspaceConnection{}, ErrUnavailable
	}
	registration, err := coordinator.nodes.LoadNodeRegistration(ctx, domain.NodeID(connection.NodeID))
	if err != nil || registration.Validate() != nil || string(registration.NodeID) != connection.NodeID {
		return protocol.WorkspaceConnection{}, ErrUnavailable
	}
	nodeThumbprint, err := nodeProofKeyThumbprint(registration.PublicKey)
	if err != nil {
		return protocol.WorkspaceConnection{}, ErrUnavailable
	}
	key := routeKey(tenantID, string(runtimeID))
	route, found := coordinator.active(key, connection, now)
	if !found {
		candidate, err := coordinator.createRoute(ctx, key, connection, nodeThumbprint, now)
		if err != nil {
			return protocol.WorkspaceConnection{}, ErrUnavailable
		}
		route = coordinator.install(candidate, connection, now)
	}
	ttl, ok := boundedTTL(now, connection.PrincipalExpiresAt, route.expiresAt)
	if !ok {
		return protocol.WorkspaceConnection{}, ErrUnavailable
	}
	clientTicket, err := coordinator.tickets.IssueRelayTicket(ctx, runtimeidentityclient.RelayTicketRequest{
		TenantID: tenantID, RuntimeAccessToken: connection.PrincipalAccessToken, RouteID: route.scope.RouteID,
		Purpose: clientPurpose, ProofKeyThumbprint: clientProofKeyThumbprint, TTL: ttl,
	})
	if err != nil || !ticketMatches(clientTicket, connection, route.scope.RouteID, clientPurpose, clientProofKeyThumbprint, now) ||
		clientTicket.AuthorizationRevision != route.authorizationRevision || clientTicket.ExpiresAt.After(route.expiresAt) {
		return protocol.WorkspaceConnection{}, ErrUnavailable
	}
	clientScope := route.scope
	return protocol.WorkspaceConnection{
		WorkspaceID: protocol.WorkspaceID(workspaceID), RuntimeID: protocol.RuntimeID(runtimeID), NodeID: protocol.NodeID(connection.NodeID),
		Endpoint: connection.Endpoint,
		Access:   protocol.RuntimeAccess{Token: connection.AccessToken, ExpiresAt: protocol.UnixMillis(connection.AccessExpiresAt.UnixMilli())},
		Relay: &protocol.RelayClientProxyAccess{
			Endpoint: coordinator.clientEndpoint(clientScope), ConnectionTicket: clientTicket.AccessToken,
			ExpiresAt: protocol.UnixMillis(clientTicket.ExpiresAt.UnixMilli()), Scope: clientScope,
		},
	}, nil
}

func (coordinator *Coordinator) issueRuntimeGatewayConnection(
	workspaceID domain.WorkspaceID,
	runtimeID domain.RuntimeID,
	connection runtimeconnections.Connection,
) (protocol.WorkspaceConnection, error) {
	if coordinator.runtimeGatewayOrigin == nil || connection.NodeID != "" || connection.SupportsEncryptedRelay {
		return protocol.WorkspaceConnection{}, ErrUnavailable
	}
	internal, err := url.Parse(connection.Endpoint)
	if err != nil || internal.Scheme != "http" || internal.Port() != "3000" || internal.Path != "" || internal.RawQuery != "" || internal.Fragment != "" {
		return protocol.WorkspaceConnection{}, ErrUnavailable
	}
	host := strings.ToLower(strings.TrimSuffix(internal.Hostname(), "."))
	const prefix = "prx-runtime-"
	if !strings.HasPrefix(host, prefix) {
		return protocol.WorkspaceConnection{}, ErrUnavailable
	}
	runtimeScope, _, found := strings.Cut(strings.TrimPrefix(host, prefix), ".")
	if !found || len(runtimeScope) != 32 || !lowerHex(runtimeScope) {
		return protocol.WorkspaceConnection{}, ErrUnavailable
	}
	endpoint := *coordinator.runtimeGatewayOrigin
	endpoint.Path = strings.TrimSuffix(endpoint.Path, "/") + "/v1/runtimes/" + runtimeScope
	return protocol.WorkspaceConnection{
		WorkspaceID: protocol.WorkspaceID(workspaceID), RuntimeID: protocol.RuntimeID(runtimeID), NodeID: "",
		Endpoint: endpoint.String(),
		Access:   protocol.RuntimeAccess{Token: connection.AccessToken, ExpiresAt: protocol.UnixMillis(connection.AccessExpiresAt.UnixMilli())},
	}, nil
}

func lowerHex(value string) bool {
	for _, character := range value {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return value != ""
}

func (coordinator *Coordinator) RelayCommands(nodeID domain.NodeID, now time.Time) ([]protocol.NodeCommand, error) {
	if coordinator == nil || nodeID.Validate() != nil || nodeID == "" || now.IsZero() {
		return nil, domain.ErrInvalid
	}
	coordinator.mutex.Lock()
	defer coordinator.mutex.Unlock()
	coordinator.removeExpired(now.UTC())
	commands := make([]protocol.NodeCommand, 0, 32)
	for _, route := range coordinator.routes {
		if route.nodeID == nodeID {
			commands = append(commands, route.command)
			if len(commands) == 32 {
				break
			}
		}
	}
	return commands, nil
}

func (coordinator *Coordinator) active(key string, connection runtimeconnections.Connection, now time.Time) (activeRoute, bool) {
	coordinator.mutex.Lock()
	defer coordinator.mutex.Unlock()
	coordinator.removeExpired(now)
	route, found := coordinator.routes[key]
	return route, found && route.nodeID == domain.NodeID(connection.NodeID) && route.runtimeID == connection.RuntimeID &&
		route.authorizationRevision == connection.AuthorizationRevision && route.expiresAt.After(now.Add(minimumLifetime))
}

func (coordinator *Coordinator) createRoute(
	ctx context.Context,
	key string,
	connection runtimeconnections.Connection,
	nodeThumbprint string,
	now time.Time,
) (activeRoute, error) {
	routeID, err := randomIdentifier("route")
	if err != nil {
		return activeRoute{}, err
	}
	commandID, err := randomIdentifier("relay")
	if err != nil {
		return activeRoute{}, err
	}
	ttl, ok := boundedTTL(now, connection.PrincipalExpiresAt, now.Add(ticketLifetime))
	if !ok {
		return activeRoute{}, ErrUnavailable
	}
	ticket, err := coordinator.tickets.IssueRelayTicket(ctx, runtimeidentityclient.RelayTicketRequest{
		TenantID: connection.TenantID, RuntimeAccessToken: connection.PrincipalAccessToken, RouteID: routeID,
		Purpose: nodeTunnelPurpose, ProofKeyThumbprint: nodeThumbprint, TTL: ttl,
	})
	if err != nil || !ticketMatches(ticket, connection, routeID, nodeTunnelPurpose, nodeThumbprint, now) {
		return activeRoute{}, ErrUnavailable
	}
	scope := protocol.RelayRouteScope{
		TenantID: connection.TenantID, UserID: connection.UserID, RuntimeID: protocol.RuntimeID(connection.RuntimeID),
		NodeID: protocol.NodeID(connection.NodeID), RouteID: routeID, AuthorizationRevision: ticket.AuthorizationRevision,
	}
	access := protocol.RelayNodeTunnelAccess{
		Endpoint: coordinator.nodeEndpoint(scope), ConnectionTicket: ticket.AccessToken,
		ExpiresAt: protocol.UnixMillis(ticket.ExpiresAt.UnixMilli()), Scope: scope,
	}
	return activeRoute{
		key: key, nodeID: domain.NodeID(connection.NodeID), runtimeID: connection.RuntimeID,
		authorizationRevision: ticket.AuthorizationRevision, expiresAt: ticket.ExpiresAt, scope: scope,
		command: protocol.NewConnectRelayNodeCommand(protocol.ConnectRelayCommand{CommandID: protocol.CommandID(commandID), Access: access}),
	}, nil
}

func (coordinator *Coordinator) install(candidate activeRoute, connection runtimeconnections.Connection, now time.Time) activeRoute {
	coordinator.mutex.Lock()
	defer coordinator.mutex.Unlock()
	coordinator.removeExpired(now)
	if existing, found := coordinator.routes[candidate.key]; found && existing.nodeID == domain.NodeID(connection.NodeID) &&
		existing.runtimeID == connection.RuntimeID && existing.authorizationRevision == connection.AuthorizationRevision &&
		existing.expiresAt.After(now.Add(minimumLifetime)) {
		return existing
	}
	if len(coordinator.routes) >= maximumRoutes {
		oldestKey := ""
		var oldest time.Time
		for key, route := range coordinator.routes {
			if oldestKey == "" || route.expiresAt.Before(oldest) {
				oldestKey, oldest = key, route.expiresAt
			}
		}
		delete(coordinator.routes, oldestKey)
	}
	coordinator.routes[candidate.key] = candidate
	return candidate
}

func (coordinator *Coordinator) removeExpired(now time.Time) {
	for key, route := range coordinator.routes {
		if !route.expiresAt.After(now) {
			delete(coordinator.routes, key)
		}
	}
}

func (coordinator *Coordinator) nodeEndpoint(scope protocol.RelayRouteScope) string {
	value := *coordinator.origin
	if value.Scheme == "https" {
		value.Scheme = "wss"
	} else {
		value.Scheme = "ws"
	}
	value.Path = "/v1/nodes/" + url.PathEscape(string(scope.NodeID)) + "/runtimes/" + url.PathEscape(string(scope.RuntimeID)) +
		"/routes/" + url.PathEscape(scope.RouteID) + "/tunnel"
	return value.String()
}

func (coordinator *Coordinator) clientEndpoint(scope protocol.RelayRouteScope) string {
	value := *coordinator.origin
	value.Path = "/v1/routes/" + url.PathEscape(scope.RouteID) + "/nodes/" + url.PathEscape(string(scope.NodeID)) +
		"/runtimes/" + url.PathEscape(string(scope.RuntimeID))
	return value.String()
}

func ticketMatches(ticket runtimeidentityclient.RelayTicket, connection runtimeconnections.Connection, routeID, purpose, thumbprint string, now time.Time) bool {
	return ticket.AccessToken != "" && ticket.ExpiresAt.After(now) && ticket.TenantID == connection.TenantID &&
		ticket.UserID == connection.UserID && ticket.ExecutionProfile == connection.ExecutionProfile && ticket.RuntimeID == connection.RuntimeID &&
		ticket.NodeID == connection.NodeID && ticket.RouteID == routeID && ticket.Purpose == purpose &&
		ticket.AuthorizationRevision == connection.AuthorizationRevision && ticket.ProofKeyThumbprint == thumbprint
}

func boundedTTL(now time.Time, limits ...time.Time) (time.Duration, bool) {
	expiresAt := now.Add(ticketLifetime)
	for _, limit := range limits {
		if limit.Before(expiresAt) {
			expiresAt = limit
		}
	}
	ttl := expiresAt.Sub(now).Truncate(time.Second)
	return ttl, ttl >= minimumLifetime
}

func nodeProofKeyThumbprint(publicKey string) (string, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(publicKey)
	if err != nil || len(decoded) != 32 || base64.RawURLEncoding.EncodeToString(decoded) != publicKey {
		return "", ErrUnavailable
	}
	canonical := `{"crv":"Ed25519","kty":"OKP","x":"` + publicKey + `"}`
	digest := sha256.Sum256([]byte(canonical))
	return base64.RawURLEncoding.EncodeToString(digest[:]), nil
}

func validThumbprint(value string) bool {
	decoded, err := base64.RawURLEncoding.DecodeString(value)
	return err == nil && len(decoded) == sha256.Size && base64.RawURLEncoding.EncodeToString(decoded) == value
}

func randomIdentifier(prefix string) (string, error) {
	bytes := make([]byte, 18)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return prefix + "_" + base64.RawURLEncoding.EncodeToString(bytes), nil
}

func routeKey(tenantID, runtimeID string) string { return tenantID + "\x00" + runtimeID }

func validIdentifier(value string) bool {
	if value == "" || len(value) > 191 || value != strings.TrimSpace(value) {
		return false
	}
	for _, character := range value {
		if character != '-' && character != '_' && character != '.' && character != ':' &&
			(character < 'a' || character > 'z') && (character < 'A' || character > 'Z') && (character < '0' || character > '9') {
			return false
		}
	}
	return true
}
