package runtimeconnections

import (
	"context"
	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"

	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v5"
)

const (
	runtimeIdentityPath         = "/praxis/v1/runtime/identity"
	maximumIdentityResponseSize = 4 << 10
)

var ErrRuntimeConnectionUnavailable = handlers.ErrWorkspaceRuntimeUnavailable

func (registry *Registry) ResolveVerified(
	ctx context.Context,
	now time.Time,
	tenantID string,
	runtimeID string,
) (Connection, error) {
	if ctx == nil || registry == nil || registry.policy == nil {
		return Connection{}, ErrRuntimeConnectionUnavailable
	}
	connection, found := registry.resolve(now, tenantID, runtimeID)
	if !found {
		return Connection{}, ErrRuntimeConnectionUnavailable
	}
	endpoint, err := registry.policy.ValidateEndpoint(connection.NodeID, connection.Endpoint)
	if err != nil {
		registry.invalidate(connection)
		return Connection{}, ErrRuntimeConnectionUnavailable
	}
	endpoint.Path = runtimeIdentityPath
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return Connection{}, ErrRuntimeConnectionUnavailable
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("X-Secret-Key", connection.AccessToken)
	response, err := runtimeHTTPClient().Do(request)
	if err != nil {
		return Connection{}, ErrRuntimeConnectionUnavailable
	}
	defer response.Body.Close()
	mediaType, parameters, mediaErr := mime.ParseMediaType(strings.TrimSpace(response.Header.Get("Content-Type")))
	if response.StatusCode != http.StatusOK || response.Header.Get("Content-Encoding") != "" || mediaErr != nil ||
		mediaType != "application/json" || len(parameters) != 0 || response.ContentLength > maximumIdentityResponseSize {
		_, _ = io.CopyN(io.Discard, response.Body, maximumIdentityResponseSize)
		return Connection{}, ErrRuntimeConnectionUnavailable
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maximumIdentityResponseSize+1))
	defer clear(body)
	if err != nil || len(body) == 0 || len(body) > maximumIdentityResponseSize {
		return Connection{}, ErrRuntimeConnectionUnavailable
	}
	var identity protocol.RuntimeInstanceIdentity
	if protocol.DecodeStrict(body, &identity) != nil || string(identity.RuntimeID) != connection.RuntimeID {
		registry.invalidate(connection)
		return Connection{}, ErrRuntimeConnectionUnavailable
	}
	return connection, nil
}

func runtimeHTTPClient() *http.Client {
	transport := &http.Transport{
		Proxy:               nil,
		DialContext:         (&net.Dialer{Timeout: 2 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		DisableCompression:  true,
		MaxIdleConns:        32,
		MaxIdleConnsPerHost: 4,
		IdleConnTimeout:     30 * time.Second,
	}
	return &http.Client{
		Transport: transport,
		Timeout:   5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func (registry *Registry) invalidate(expected Connection) {
	key := connectionKey(expected.TenantID, expected.RuntimeID)
	registry.mutex.Lock()
	if current, found := registry.connections[key]; found && current.AccessToken == expected.AccessToken && current.FencingRevision == expected.FencingRevision {
		delete(registry.connections, key)
	}
	registry.mutex.Unlock()
}
