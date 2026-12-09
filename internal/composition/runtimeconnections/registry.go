package runtimeconnections

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
)

type Connection = handlers.RuntimeConnection

func validateConnection(value Connection, now time.Time, policy *Policy) error {
	if value.Driver != domain.DriverRemoteDocker || !validIdentifier(value.TenantID) || !validIdentifier(value.UserID) || !validIdentifier(value.ExecutionProfile) || !validIdentifier(value.RuntimeID) ||
		!validIdentifier(value.NodeID) || value.AccessToken == "" || len(value.AccessToken) > 16<<10 ||
		value.AccessToken != strings.TrimSpace(value.AccessToken) || strings.ContainsAny(value.AccessToken, " \t\r\n") ||
		value.PrincipalAccessToken == "" || len(value.PrincipalAccessToken) > 16<<10 || value.PrincipalAccessToken != strings.TrimSpace(value.PrincipalAccessToken) ||
		strings.ContainsAny(value.PrincipalAccessToken, " \t\r\n") ||
		value.ControlToken == "" || len(value.ControlToken) > 16<<10 || value.ControlToken != strings.TrimSpace(value.ControlToken) ||
		strings.ContainsAny(value.ControlToken, " \t\r\n") || value.AccessExpiresAt.IsZero() || value.ControlExpiresAt.IsZero() ||
		value.PrincipalExpiresAt.IsZero() || !value.AccessExpiresAt.UTC().After(now.UTC()) || !value.PrincipalExpiresAt.UTC().After(now.UTC()) ||
		!value.ControlExpiresAt.UTC().After(now.UTC()) || value.FencingRevision == 0 ||
		!validIdentifier(value.AuthorizationRevision) {
		return errors.New("Runtime connection is invalid")
	}
	if value.AccessExpiresAt.UTC().After(now.UTC().Add(2*time.Minute)) || value.ControlExpiresAt.UTC().After(now.UTC().Add(2*time.Minute)) ||
		value.PrincipalExpiresAt.UTC().After(now.UTC().Add(10*time.Minute)) {
		return errors.New("Runtime connection lifetime is invalid")
	}
	if _, err := policy.ValidateEndpoint(value.NodeID, value.Endpoint); err != nil {
		return err
	}
	return nil
}

type Registry struct {
	mutex       sync.RWMutex
	connections map[string]Connection
	policy      *Policy
}

func NewRegistry(policy *Policy) (*Registry, error) {
	if policy == nil {
		return nil, errors.New("Runtime connection policy is required")
	}
	return &Registry{connections: make(map[string]Connection), policy: policy}, nil
}

func (registry *Registry) ValidateNodeConnections(nodeID domain.NodeID, values []handlers.RuntimeConnection, now time.Time) error {
	if registry == nil || registry.policy == nil || !validIdentifier(string(nodeID)) || now.IsZero() || len(values) > 4096 {
		return errors.New("Runtime connection publication is invalid")
	}
	validated := make(map[string]Connection, len(values))
	for _, value := range values {
		value.AccessExpiresAt = value.AccessExpiresAt.UTC()
		value.ControlExpiresAt = value.ControlExpiresAt.UTC()
		if value.NodeID != string(nodeID) || validateConnection(value, now, registry.policy) != nil {
			return errors.New("Runtime connection publication is invalid")
		}
		key := connectionKey(value.TenantID, value.RuntimeID)
		if _, duplicate := validated[key]; duplicate {
			return errors.New("Runtime connection publication is invalid")
		}
		validated[key] = value
	}
	return nil
}

func (registry *Registry) ReplaceNodeConnections(nodeID domain.NodeID, values []handlers.RuntimeConnection) {
	if registry == nil {
		return
	}
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	for key, value := range registry.connections {
		if value.NodeID == string(nodeID) {
			delete(registry.connections, key)
		}
	}
	for _, value := range values {
		registry.connections[connectionKey(value.TenantID, value.RuntimeID)] = value
	}
}

func (registry *Registry) RegisterDirectRuntime(
	owner domain.Owner,
	spec domain.RuntimeSpec,
	observation domain.Observation,
	accessSecret []byte,
	now time.Time,
) error {
	if registry == nil || registry.policy == nil || owner.Validate() != nil || spec.Validate() != nil || observation.Validate() != nil ||
		(spec.Driver != domain.DriverKubernetes && spec.Driver != domain.DriverLocalDocker) || spec.NodeID != "" || owner.TenantID != spec.TenantID || spec.Accepts(observation) != nil ||
		observation.State != domain.StateReady || now.IsZero() {
		return errors.New("direct Runtime connection is invalid")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(string(accessSecret))
	if err != nil || len(decoded) != sha256.Size || base64.RawURLEncoding.EncodeToString(decoded) != string(accessSecret) {
		clear(decoded)
		return errors.New("direct Runtime connection is invalid")
	}
	clear(decoded)
	if _, err := registry.policy.ValidateDirectEndpoint(spec.Driver, observation.Endpoint); err != nil {
		return err
	}
	expiresAt := now.UTC().Add(time.Minute)
	accessToken, err := issueRuntimeAccessToken(accessSecret, expiresAt)
	if err != nil {
		return err
	}
	connection := Connection{
		Driver:   spec.Driver,
		TenantID: owner.TenantID, UserID: owner.UserID, ExecutionProfile: owner.ExecutionProfile,
		RuntimeID: string(spec.RuntimeID), Endpoint: observation.Endpoint, AccessToken: accessToken,
		AccessExpiresAt: expiresAt, FencingRevision: spec.FencingRevision,
	}
	registry.mutex.Lock()
	registry.connections[connectionKey(connection.TenantID, connection.RuntimeID)] = connection
	registry.mutex.Unlock()
	return nil
}

func (registry *Registry) validateEndpoint(connection Connection) (*url.URL, error) {
	if connection.Driver == domain.DriverRemoteDocker {
		return registry.policy.ValidateEndpoint(connection.NodeID, connection.Endpoint)
	}
	return registry.policy.ValidateDirectEndpoint(connection.Driver, connection.Endpoint)
}

func issueRuntimeAccessToken(secret []byte, expiresAt time.Time) (string, error) {
	if len(secret) == 0 || expiresAt.IsZero() {
		return "", errors.New("Runtime access capability is invalid")
	}
	expires := strconv.FormatInt(expiresAt.UTC().UnixMilli(), 10)
	message := "praxis-runtime-access-v1:v1:" + expires
	mac := hmac.New(sha256.New, secret)
	if _, err := mac.Write([]byte(message)); err != nil {
		return "", errors.New("Runtime access capability is unavailable")
	}
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return "v1." + expires + "." + signature, nil
}

func (registry *Registry) resolve(now time.Time, tenantID, runtimeID string) (Connection, bool) {
	if registry == nil || now.IsZero() || !validIdentifier(tenantID) || !validIdentifier(runtimeID) {
		return Connection{}, false
	}
	key := connectionKey(tenantID, runtimeID)
	registry.mutex.RLock()
	value, found := registry.connections[key]
	registry.mutex.RUnlock()
	if !found || !value.AccessExpiresAt.After(now.UTC()) {
		if found {
			registry.mutex.Lock()
			if current, exists := registry.connections[key]; exists && !current.AccessExpiresAt.After(now.UTC()) {
				delete(registry.connections, key)
			}
			registry.mutex.Unlock()
		}
		return Connection{}, false
	}
	return value, true
}

func connectionKey(tenantID, runtimeID string) string {
	return tenantID + "\x00" + runtimeID
}
