package runtimecontrol

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	identitysdk "github.com/domainry/domainry-identity-sdk"
	identityhttp "github.com/domainry/domainry-identity-sdk/httpmiddleware"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

const (
	ManagementBasePath                   = "/api/control-management/v1"
	PermissionControlResourceRead        = "code.control_resources.read"
	PermissionRepositoryConnectionManage = "code.repository_connections.manage"
	PermissionRepositoryBindingManage    = "code.repository_bindings.manage"
	PermissionRuntimeSnapshotManage      = "code.runtime_snapshots.manage"
	managementAudience                   = "praxis-control"
	managementMinimumACR                 = "identity.authenticated"
	readRequestsPerMinute                = int64(120)
	writeRequestsPerMinute               = int64(30)
	maximumManagementBodyBytes           = int64(16 << 10)
)

type ManagementEndpointPolicy struct {
	protocol.ManagementEndpointSecurityPolicy
	AllowedQuery map[string]struct{}
}

var managementPolicyTemplates = []ManagementEndpointPolicy{
	readManagementPolicy(
		"control.runtime.list", ManagementBasePath+"/runtimes", PermissionControlResourceRead, "control.runtime.list.v1", "control.runtime.listed",
		stringSet("page", "page_size", "sort", "direction", "state", "driver", "user_id", "execution_profile"),
	),
	readManagementPolicy(
		"control.workspace.list", ManagementBasePath+"/workspaces", PermissionControlResourceRead, "control.workspace.list.v1", "control.workspace.listed",
		stringSet("page", "page_size", "sort", "direction", "state", "runtime_id", "user_id", "execution_profile"),
	),
	mutationManagementPolicy(
		"control.git_connection.create", protocol.ManagementEndpointWrite, ManagementBasePath+"/git-connections", PermissionRepositoryConnectionManage,
		"control.git_connection.create.v1", "control.git_connection.created", []protocol.ManagementFieldPolicy{
			managementField("/connection_id", protocol.ManagementContentOpaqueID, 1, 191),
			managementEnumField("/provider", "github", "gitlab", "gitea", "public"),
			managementURLField("/upstream_origin", "https"),
			managementField("/credential_secret_id", protocol.ManagementContentOpaqueID, 0, 191),
			managementField("/credential_grant_id", protocol.ManagementContentOpaqueID, 0, 191),
		},
	),
	mutationManagementPolicy(
		"control.repository_binding.create", protocol.ManagementEndpointWrite, ManagementBasePath+"/repository-bindings", PermissionRepositoryBindingManage,
		"control.repository_binding.create.v1", "control.repository_binding.created", []protocol.ManagementFieldPolicy{
			managementField("/repository_binding_id", protocol.ManagementContentOpaqueID, 1, 191),
			managementField("/connection_id", protocol.ManagementContentOpaqueID, 1, 191),
			managementField("/repository_path", protocol.ManagementContentPlainText, 1, 512),
			managementField("/default_branch", protocol.ManagementContentPlainText, 0, 255),
			managementEnumField("/access", "read_only", "read_write"),
		},
	),
	mutationManagementPolicy(
		"control.runtime_snapshot.create", protocol.ManagementEndpointAction, ManagementBasePath+"/runtime-snapshots", PermissionRuntimeSnapshotManage,
		"control.runtime_snapshot.create.v1", "control.runtime_snapshot.requested", []protocol.ManagementFieldPolicy{
			managementField("/command_id", protocol.ManagementContentOpaqueID, 1, 191),
			managementField("/runtime_id", protocol.ManagementContentOpaqueID, 1, 191),
			managementField("/snapshot_id", protocol.ManagementContentOpaqueID, 1, 191),
		},
	),
}

func readManagementPolicy(id, path, permission, dtoPolicyID, successEvent string, allowedQuery map[string]struct{}) ManagementEndpointPolicy {
	resource, action := splitManagementPermission(permission)
	return ManagementEndpointPolicy{
		ManagementEndpointSecurityPolicy: protocol.ManagementEndpointSecurityPolicy{
			ContractVersion: protocol.ManagementEndpointSecurityContractVersion, ID: id, Kind: protocol.ManagementEndpointRead,
			Method: protocol.ManagementMethodGet, PathPattern: path, Audience: managementAudience,
			ExactPermission: protocol.ManagementPermission{Resource: resource, Action: action},
			Assurance:       protocol.ManagementAssurancePolicy{MinimumACR: managementMinimumACR},
			CredentialMode:  protocol.ManagementCredentialBearerOnly,
			CORS:            protocol.ManagementCORSPolicy{Mode: protocol.ManagementCORSExactOrigins},
			CSRF:            protocol.ManagementCSRFNotApplicableBearerOnly,
			Body:            protocol.ManagementBodyPolicy{DTOPolicyID: dtoPolicyID},
			Idempotency:     protocol.ManagementIdempotencyNotApplicable,
			RateLimit:       protocol.ManagementRateLimitPolicy{MaximumRequests: uint64(readRequestsPerMinute), WindowSeconds: 60},
			Audit:           protocol.ManagementAuditPolicy{SuccessEvent: successEvent, RejectionEvent: "control.management.rejected"},
		},
		AllowedQuery: allowedQuery,
	}
}

func mutationManagementPolicy(
	id string,
	kind protocol.ManagementEndpointKind,
	path string,
	permission string,
	dtoPolicyID string,
	successEvent string,
	fields []protocol.ManagementFieldPolicy,
) ManagementEndpointPolicy {
	resource, action := splitManagementPermission(permission)
	contentType := "application/json"
	return ManagementEndpointPolicy{
		ManagementEndpointSecurityPolicy: protocol.ManagementEndpointSecurityPolicy{
			ContractVersion: protocol.ManagementEndpointSecurityContractVersion, ID: id, Kind: kind,
			Method: protocol.ManagementMethodPost, PathPattern: path, Audience: managementAudience,
			ExactPermission: protocol.ManagementPermission{Resource: resource, Action: action},
			Assurance:       protocol.ManagementAssurancePolicy{MinimumACR: managementMinimumACR, ReauthorizationRequired: true},
			CredentialMode:  protocol.ManagementCredentialBearerOnly,
			CORS:            protocol.ManagementCORSPolicy{Mode: protocol.ManagementCORSExactOrigins},
			CSRF:            protocol.ManagementCSRFNotApplicableBearerOnly,
			Body: protocol.ManagementBodyPolicy{
				MaximumBytes: uint64(maximumManagementBodyBytes), ContentType: &contentType, StrictJSON: true, DTOPolicyID: dtoPolicyID, Fields: fields,
			},
			Idempotency: protocol.ManagementIdempotencyRequired,
			RateLimit:   protocol.ManagementRateLimitPolicy{MaximumRequests: uint64(writeRequestsPerMinute), WindowSeconds: 60},
			Audit:       protocol.ManagementAuditPolicy{SuccessEvent: successEvent, RejectionEvent: "control.management.rejected"},
		},
		AllowedQuery: stringSet(),
	}
}

func managementField(pointer string, kind protocol.ManagementContentKind, minimum, maximum uint64) protocol.ManagementFieldPolicy {
	return protocol.ManagementFieldPolicy{JSONPointer: pointer, Kind: kind, MinimumBytes: minimum, MaximumBytes: maximum}
}

func managementEnumField(pointer string, values ...string) protocol.ManagementFieldPolicy {
	return protocol.ManagementFieldPolicy{JSONPointer: pointer, Kind: protocol.ManagementContentEnum, MinimumBytes: 1, MaximumBytes: 191, AllowedValues: values}
}

func managementURLField(pointer string, schemes ...string) protocol.ManagementFieldPolicy {
	return protocol.ManagementFieldPolicy{JSONPointer: pointer, Kind: protocol.ManagementContentURL, MinimumBytes: 1, MaximumBytes: 512, AllowedSchemes: schemes}
}

func splitManagementPermission(permission string) (string, string) {
	separator := strings.LastIndexByte(permission, '.')
	if separator <= 0 || separator == len(permission)-1 {
		return "", ""
	}
	return permission[:separator], permission[separator+1:]
}

func managementPermission(policy ManagementEndpointPolicy) string {
	return policy.ExactPermission.Resource + "." + policy.ExactPermission.Action
}

type ManagementRateLimitRequest = handlers.ManagementRateLimitRequest
type ManagementRateLimitDecision = handlers.ManagementRateLimitDecision
type ManagementRateLimiter = handlers.ManagementRateLimiter
type SecurityEvent = handlers.ManagementSecurityEvent
type SecurityEventRecorder = handlers.ManagementSecurityEventRecorder

type Clock interface{ Now() time.Time }

type Config struct {
	AllowedOrigins []string
	Development    bool
	Clock          Clock
	Snapshots      interface {
		Request(context.Context, string, protocol.CreateRuntimeSnapshotRequest, time.Time) (protocol.SnapshotCommandAccepted, error)
	}
}

type managementHandler struct {
	mux            *http.ServeMux
	authentication *identityhttp.Middleware
	queries        interface {
		handlers.ListRuntimeManagementCapabilities
		handlers.ListWorkspaceManagementCapabilities
		handlers.CreateGitConnectionCapabilities
		handlers.CreateRepositoryBindingCapabilities
	}
	rateLimiter    ManagementRateLimiter
	securityEvents SecurityEventRecorder
	development    bool
	clock          Clock
	snapshots      interface {
		Request(context.Context, string, protocol.CreateRuntimeSnapshotRequest, time.Time) (protocol.SnapshotCommandAccepted, error)
	}
	policiesByPath map[string]ManagementEndpointPolicy
	policies       []ManagementEndpointPolicy
}

func NewManagementHandler(
	config Config,
	authenticator identitysdk.PrincipalAuthenticator,
	authorization identitysdk.Authorization,
	queries interface {
		handlers.ListRuntimeManagementCapabilities
		handlers.ListWorkspaceManagementCapabilities
		handlers.CreateGitConnectionCapabilities
		handlers.CreateRepositoryBindingCapabilities
	},
	rateLimiter ManagementRateLimiter,
	securityEvents SecurityEventRecorder,
) (http.Handler, error) {
	if authenticator == nil || authorization == nil || queries == nil || rateLimiter == nil || securityEvents == nil {
		return nil, errors.New("control management dependencies are required")
	}
	origins, err := parseAllowedOrigins(config.AllowedOrigins, config.Development)
	if err != nil {
		return nil, err
	}
	policies, err := buildManagementEndpointPolicies(sortedStringSet(origins))
	if err != nil {
		return nil, err
	}
	clock := config.Clock
	if clock == nil {
		clock = systemClock{}
	}
	handler := &managementHandler{
		mux: http.NewServeMux(), queries: queries, rateLimiter: rateLimiter, securityEvents: securityEvents,
		development: config.Development, clock: clock, snapshots: config.Snapshots,
		policiesByPath: map[string]ManagementEndpointPolicy{}, policies: policies,
	}
	handler.authentication, err = identityhttp.New(
		authenticator,
		identityhttp.WithAuthorization(authorization),
		identityhttp.WithErrorWriter(handler.identityError),
	)
	if err != nil {
		return nil, err
	}
	if err := handler.register(); err != nil {
		return nil, err
	}
	return handler, nil
}

func buildManagementEndpointPolicies(origins []string) ([]ManagementEndpointPolicy, error) {
	policies := make([]ManagementEndpointPolicy, len(managementPolicyTemplates))
	securityPolicies := make([]protocol.ManagementEndpointSecurityPolicy, len(managementPolicyTemplates))
	for index, template := range managementPolicyTemplates {
		policy := template
		policy.CORS.AllowedOrigins = append([]string(nil), origins...)
		policy.AllowedQuery = cloneStringSet(template.AllowedQuery)
		for query := range policy.AllowedQuery {
			if query == "" || strings.Trim(query, "abcdefghijklmnopqrstuvwxyz0123456789_") != "" {
				return nil, errors.New("control management query policy is invalid")
			}
		}
		policies[index] = policy
		securityPolicies[index] = policy.ManagementEndpointSecurityPolicy
	}
	if err := (protocol.ManagementSecurityAPISchema{Policies: securityPolicies}).Validate(); err != nil {
		return nil, errors.New("control management endpoint policy is invalid")
	}
	return policies, nil
}

func (handler *managementHandler) register() error {
	if len(handler.policies) != 5 {
		return errors.New("control management endpoint policy registry is incomplete")
	}
	for _, policy := range handler.policies {
		if !strings.HasPrefix(policy.PathPattern, ManagementBasePath+"/") || policy.Audience != managementAudience {
			return errors.New("control management endpoint ownership is invalid")
		}
		if _, exists := handler.policiesByPath[policy.PathPattern]; exists {
			return errors.New("control management endpoint policy is duplicated")
		}
		handler.policiesByPath[policy.PathPattern] = policy
	}
	handler.registerEndpoint(handler.policies[0], http.HandlerFunc(handler.listRuntimes))
	handler.registerEndpoint(handler.policies[1], http.HandlerFunc(handler.listWorkspaces))
	handler.registerEndpoint(handler.policies[2], http.HandlerFunc(handler.createGitConnection))
	handler.registerEndpoint(handler.policies[3], http.HandlerFunc(handler.createRepositoryBinding))
	handler.registerEndpoint(handler.policies[4], http.HandlerFunc(handler.createRuntimeSnapshot))
	handler.mux.HandleFunc("/", func(response http.ResponseWriter, request *http.Request) {
		handler.reject(response, request, unknownManagementPolicy(), http.StatusNotFound, "not_found", "route_not_found")
	})
	return nil
}

func unknownManagementPolicy() ManagementEndpointPolicy {
	return ManagementEndpointPolicy{ManagementEndpointSecurityPolicy: protocol.ManagementEndpointSecurityPolicy{ID: "control.unknown"}}
}

type createRuntimeSnapshotRequest struct {
	CommandID  string `json:"command_id"`
	RuntimeID  string `json:"runtime_id"`
	SnapshotID string `json:"snapshot_id"`
}

type createRuntimeSnapshotResponse struct {
	CommandID      protocol.CommandID      `json:"command_id"`
	RuntimeID      protocol.RuntimeID      `json:"runtime_id"`
	SnapshotID     protocol.SnapshotID     `json:"snapshot_id"`
	ObservedStatus protocol.SnapshotStatus `json:"observed_status"`
}

func (handler *managementHandler) createRuntimeSnapshot(response http.ResponseWriter, request *http.Request) {
	principal, ok := identitysdk.PrincipalFromContext(request.Context())
	policy := handler.policies[4]
	if !ok {
		handler.reject(response, request, policy, http.StatusUnauthorized, "unauthorized", "principal_missing")
		return
	}
	if !handler.allowRate(response, request, policy, principal) {
		return
	}
	var input createRuntimeSnapshotRequest
	if decodeManagementJSON(response, request, int64(policy.Body.MaximumBytes), &input) != nil ||
		strings.TrimSpace(request.Header.Get("Idempotency-Key")) != input.CommandID || handler.snapshots == nil {
		handler.reject(response, request, policy, http.StatusBadRequest, "invalid_request", "request_body_invalid")
		return
	}
	accepted, err := handler.snapshots.Request(request.Context(), principal.TenantID, protocol.CreateRuntimeSnapshotRequest{
		CommandID: protocol.CommandID(input.CommandID), RuntimeID: protocol.RuntimeID(input.RuntimeID), SnapshotID: protocol.SnapshotID(input.SnapshotID),
	}, handler.clock.Now().UTC())
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalid):
			handler.reject(response, request, policy, http.StatusBadRequest, "invalid_request", "snapshot_invalid")
		case errors.Is(err, domain.ErrNotFound):
			handler.reject(response, request, policy, http.StatusNotFound, "not_found", "runtime_not_found")
		case errors.Is(err, domain.ErrConflict):
			handler.reject(response, request, policy, http.StatusConflict, "conflict", "snapshot_conflict")
		default:
			writeError(response, http.StatusServiceUnavailable, "control_unavailable")
		}
		return
	}
	writeJSON(response, http.StatusAccepted, createRuntimeSnapshotResponse{
		CommandID: accepted.CommandID, RuntimeID: accepted.RuntimeID, SnapshotID: accepted.SnapshotID,
		ObservedStatus: accepted.ObservedStatus,
	})
}

func (handler *managementHandler) registerEndpoint(policy ManagementEndpointPolicy, endpoint http.Handler) {
	endpoint = handler.requireTenantWidePermission(policy, endpoint)
	if policy.Assurance.ReauthorizationRequired {
		endpoint = handler.authentication.RequireReauthorization(identitysdk.AccessRequest{
			ObjectKey: policy.ExactPermission.Resource,
			Action:    policy.ExactPermission.Action,
		}, nil, endpoint)
	}
	endpoint = handler.authentication.RequirePasswordChanged(endpoint)
	endpoint = handler.authentication.Authenticate(endpoint)
	endpoint = handler.enforceRequestShape(policy, endpoint)
	handler.mux.Handle(string(policy.Method)+" "+policy.PathPattern, endpoint)
}

func (handler *managementHandler) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	setSecurityHeaders(response.Header())
	if request.Method == http.MethodOptions {
		handler.preflight(response, request)
		return
	}
	policy, known := handler.policiesByPath[request.URL.Path]
	if known {
		origin, ok := handler.allowOrigin(response, request, policy)
		if !ok {
			return
		}
		_ = origin
	}
	handler.mux.ServeHTTP(response, request)
}

func (handler *managementHandler) listRuntimes(response http.ResponseWriter, request *http.Request) {
	principal, ok := identitysdk.PrincipalFromContext(request.Context())
	if !ok {
		handler.reject(response, request, handler.policies[0], http.StatusUnauthorized, "unauthorized", "principal_missing")
		return
	}
	query, err := parseRuntimeQuery(request.URL.Query(), principal.TenantID)
	if err != nil {
		handler.reject(response, request, handler.policies[0], http.StatusBadRequest, "invalid_request", "query_invalid")
		return
	}
	if !handler.allowRate(response, request, handler.policies[0], principal) {
		return
	}
	page, err := handlers.ListRuntimeManagement(request.Context(), handler.queries, query)
	if err != nil {
		writeError(response, http.StatusServiceUnavailable, "control_unavailable")
		return
	}
	items := make([]runtimeResponse, len(page.Items))
	for index, item := range page.Items {
		items[index] = runtimeResponseFrom(item)
	}
	writeJSON(response, http.StatusOK, pageResponse[runtimeResponse]{Items: items, Page: page.Page.Number, PageSize: page.Page.Size, Total: page.Total})
}

func (handler *managementHandler) listWorkspaces(response http.ResponseWriter, request *http.Request) {
	principal, ok := identitysdk.PrincipalFromContext(request.Context())
	if !ok {
		handler.reject(response, request, handler.policies[1], http.StatusUnauthorized, "unauthorized", "principal_missing")
		return
	}
	query, err := parseWorkspaceQuery(request.URL.Query(), principal.TenantID)
	if err != nil {
		handler.reject(response, request, handler.policies[1], http.StatusBadRequest, "invalid_request", "query_invalid")
		return
	}
	if !handler.allowRate(response, request, handler.policies[1], principal) {
		return
	}
	page, err := handlers.ListWorkspaceManagement(request.Context(), handler.queries, query)
	if err != nil {
		writeError(response, http.StatusServiceUnavailable, "control_unavailable")
		return
	}
	items := make([]workspaceResponse, len(page.Items))
	for index, item := range page.Items {
		items[index] = workspaceResponseFrom(item)
	}
	writeJSON(response, http.StatusOK, pageResponse[workspaceResponse]{Items: items, Page: page.Page.Number, PageSize: page.Page.Size, Total: page.Total})
}

type createGitConnectionRequest struct {
	ConnectionID       string `json:"connection_id"`
	Provider           string `json:"provider"`
	UpstreamOrigin     string `json:"upstream_origin"`
	CredentialSecretID string `json:"credential_secret_id"`
	CredentialGrantID  string `json:"credential_grant_id"`
	Active             bool   `json:"active"`
}

type gitConnectionResponse struct {
	ConnectionID         string `json:"connection_id"`
	Provider             string `json:"provider"`
	UpstreamOrigin       string `json:"upstream_origin"`
	CredentialConfigured bool   `json:"credential_configured"`
	Revision             string `json:"revision"`
	Active               bool   `json:"active"`
}

func (handler *managementHandler) createGitConnection(response http.ResponseWriter, request *http.Request) {
	principal, ok := identitysdk.PrincipalFromContext(request.Context())
	if !ok {
		handler.reject(response, request, handler.policies[2], http.StatusUnauthorized, "unauthorized", "principal_missing")
		return
	}
	if !handler.allowRate(response, request, handler.policies[2], principal) {
		return
	}
	var input createGitConnectionRequest
	if decodeManagementJSON(response, request, int64(handler.policies[2].Body.MaximumBytes), &input) != nil {
		handler.reject(response, request, handler.policies[2], http.StatusBadRequest, "invalid_request", "request_body_invalid")
		return
	}
	eventID, ok := randomManagementEventID()
	if !ok {
		writeError(response, http.StatusServiceUnavailable, "control_unavailable")
		return
	}
	value, replayed, err := handlers.CreateGitConnection(request.Context(), handler.queries, handlers.CreateGitConnectionRequest{
		Principal: handlers.RepositoryManagementPrincipal{
			TenantID: principal.TenantID, UserID: principal.UserID, AuthorizationRevision: principal.AuthorizationRevision,
		},
		ConnectionID: input.ConnectionID, Provider: domain.GitProvider(input.Provider), UpstreamOrigin: input.UpstreamOrigin,
		CredentialSecretID: input.CredentialSecretID, CredentialGrantID: input.CredentialGrantID, Active: input.Active,
		IdempotencyKey: strings.TrimSpace(request.Header.Get("Idempotency-Key")), EventID: eventID, OccurredAt: handler.clock.Now().UTC(),
	})
	if err != nil {
		handler.writeRepositoryMutationError(response, request, handler.policies[2], err)
		return
	}
	if replayed {
		response.Header().Set("Idempotency-Replayed", "true")
	}
	status := http.StatusCreated
	if replayed {
		status = http.StatusOK
	}
	writeJSON(response, status, gitConnectionResponse{
		ConnectionID: value.ConnectionID, Provider: string(value.Provider), UpstreamOrigin: value.UpstreamOrigin,
		CredentialConfigured: value.CredentialSecretID != "", Revision: value.Revision, Active: value.Active,
	})
}

type createRepositoryBindingRequest struct {
	RepositoryBindingID string `json:"repository_binding_id"`
	ConnectionID        string `json:"connection_id"`
	RepositoryPath      string `json:"repository_path"`
	DefaultBranch       string `json:"default_branch"`
	Access              string `json:"access"`
	Active              bool   `json:"active"`
}

type repositoryBindingResponse struct {
	RepositoryBindingID string `json:"repository_binding_id"`
	ConnectionID        string `json:"connection_id"`
	RepositoryPath      string `json:"repository_path"`
	DefaultBranch       string `json:"default_branch"`
	Access              string `json:"access"`
	Revision            string `json:"revision"`
	Active              bool   `json:"active"`
}

func (handler *managementHandler) createRepositoryBinding(response http.ResponseWriter, request *http.Request) {
	principal, ok := identitysdk.PrincipalFromContext(request.Context())
	if !ok {
		handler.reject(response, request, handler.policies[3], http.StatusUnauthorized, "unauthorized", "principal_missing")
		return
	}
	if !handler.allowRate(response, request, handler.policies[3], principal) {
		return
	}
	var input createRepositoryBindingRequest
	if decodeManagementJSON(response, request, int64(handler.policies[3].Body.MaximumBytes), &input) != nil {
		handler.reject(response, request, handler.policies[3], http.StatusBadRequest, "invalid_request", "request_body_invalid")
		return
	}
	eventID, ok := randomManagementEventID()
	if !ok {
		writeError(response, http.StatusServiceUnavailable, "control_unavailable")
		return
	}
	value, replayed, err := handlers.CreateRepositoryBindingResource(request.Context(), handler.queries, handlers.CreateRepositoryBindingRequest{
		Principal: handlers.RepositoryManagementPrincipal{
			TenantID: principal.TenantID, UserID: principal.UserID, AuthorizationRevision: principal.AuthorizationRevision,
		},
		RepositoryBindingID: input.RepositoryBindingID, ConnectionID: input.ConnectionID, RepositoryPath: input.RepositoryPath,
		DefaultBranch: input.DefaultBranch, Access: domain.RepositoryAccess(input.Access), Active: input.Active,
		IdempotencyKey: strings.TrimSpace(request.Header.Get("Idempotency-Key")), EventID: eventID, OccurredAt: handler.clock.Now().UTC(),
	})
	if err != nil {
		handler.writeRepositoryMutationError(response, request, handler.policies[3], err)
		return
	}
	if replayed {
		response.Header().Set("Idempotency-Replayed", "true")
	}
	status := http.StatusCreated
	if replayed {
		status = http.StatusOK
	}
	writeJSON(response, status, repositoryBindingResponse{
		RepositoryBindingID: value.RepositoryBindingID, ConnectionID: value.ConnectionID, RepositoryPath: value.RepositoryPath,
		DefaultBranch: value.DefaultBranch, Access: string(value.Access), Revision: value.Revision, Active: value.Active,
	})
}

func (handler *managementHandler) writeRepositoryMutationError(
	response http.ResponseWriter,
	request *http.Request,
	policy ManagementEndpointPolicy,
	err error,
) {
	switch {
	case errors.Is(err, domain.ErrInvalid):
		handler.reject(response, request, policy, http.StatusBadRequest, "invalid_request", "resource_invalid")
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrIdempotencyConflict):
		handler.reject(response, request, policy, http.StatusConflict, "conflict", "resource_conflict")
	default:
		writeError(response, http.StatusServiceUnavailable, "control_unavailable")
	}
}

func randomManagementEventID() (string, bool) {
	value := make([]byte, sha256.Size)
	if _, err := rand.Read(value); err != nil {
		return "", false
	}
	return hex.EncodeToString(value), true
}

func (handler *managementHandler) enforceRequestShape(policy ManagementEndpointPolicy, next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		method := string(policy.Method)
		if request.Method != method || len(request.TransferEncoding) != 0 || len(request.Header.Values("Content-Encoding")) != 0 {
			handler.reject(response, request, policy, http.StatusBadRequest, "invalid_request", "request_shape_invalid")
			return
		}
		if policy.Method == protocol.ManagementMethodGet {
			if request.ContentLength > 0 || len(request.Header.Values("Content-Type")) != 0 || len(request.Header.Values("Idempotency-Key")) != 0 {
				handler.reject(response, request, policy, http.StatusBadRequest, "invalid_request", "request_shape_invalid")
				return
			}
		} else {
			contentTypes := request.Header.Values("Content-Type")
			idempotencyKeys := request.Header.Values("Idempotency-Key")
			if request.ContentLength <= 0 || request.ContentLength > int64(policy.Body.MaximumBytes) || len(contentTypes) != 1 || policy.Body.ContentType == nil ||
				strings.ToLower(strings.TrimSpace(contentTypes[0])) != *policy.Body.ContentType || len(idempotencyKeys) != 1 ||
				!handlers.ValidScopeIdentifier(strings.TrimSpace(idempotencyKeys[0])) || len(request.URL.Query()) != 0 {
				handler.reject(response, request, policy, http.StatusBadRequest, "invalid_request", "request_shape_invalid")
				return
			}
		}
		if !uniqueBearer(request) {
			handler.reject(response, request, policy, http.StatusUnauthorized, "unauthorized", "authorization_header_invalid")
			return
		}
		if len(request.Header.Values("Cookie")) != 0 {
			handler.reject(response, request, policy, http.StatusBadRequest, "invalid_request", "cookie_forbidden")
			return
		}
		for _, header := range []string{"X-Tenant-ID", "X-Domainry-Tenant-ID", "X-Praxis-Tenant-ID", "X-User-ID", "X-Domainry-User-ID", "X-Principal-ID", "DPoP"} {
			if len(request.Header.Values(header)) != 0 {
				handler.reject(response, request, policy, http.StatusBadRequest, "invalid_request", "identity_header_forbidden")
				return
			}
		}
		for key, values := range request.URL.Query() {
			if _, allowed := policy.AllowedQuery[key]; !allowed || len(values) != 1 {
				handler.reject(response, request, policy, http.StatusBadRequest, "invalid_request", "query_invalid")
				return
			}
		}
		next.ServeHTTP(response, request)
	})
}

func decodeManagementJSON(response http.ResponseWriter, request *http.Request, maximum int64, target any) error {
	request.Body = http.MaxBytesReader(response, request.Body, maximum)
	content, err := io.ReadAll(request.Body)
	if err != nil || len(content) == 0 || int64(len(content)) != request.ContentLength || rejectManagementDuplicateJSONNames(content) != nil {
		return errors.New("invalid management request")
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("trailing management request data")
	}
	return nil
}

func rejectManagementDuplicateJSONNames(value []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(value))
	var walk func() error
	walk = func() error {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		delimiter, compound := token.(json.Delim)
		if !compound {
			return nil
		}
		switch delimiter {
		case '{':
			seen := map[string]struct{}{}
			for decoder.More() {
				nameToken, err := decoder.Token()
				if err != nil {
					return err
				}
				name, ok := nameToken.(string)
				if !ok {
					return errors.New("invalid JSON name")
				}
				if _, duplicate := seen[name]; duplicate {
					return errors.New("duplicate JSON name")
				}
				seen[name] = struct{}{}
				if err := walk(); err != nil {
					return err
				}
			}
		case '[':
			for decoder.More() {
				if err := walk(); err != nil {
					return err
				}
			}
		default:
			return errors.New("invalid JSON delimiter")
		}
		_, err = decoder.Token()
		return err
	}
	if err := walk(); err != nil {
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("trailing JSON data")
	}
	return nil
}

func (handler *managementHandler) requireTenantWidePermission(policy ManagementEndpointPolicy, next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		permission := managementPermission(policy)
		principal, ok := identitysdk.PrincipalFromContext(request.Context())
		if !ok || principal.AccessBundle == nil || principal.AccessBundle.Validate(handler.clock.Now().UTC()) != nil || !principal.HasPermission(permission) ||
			!hasTenantWideDataScope(*principal.AccessBundle, permission) {
			handler.reject(response, request, policy, http.StatusForbidden, "forbidden", "tenant_wide_scope_required")
			return
		}
		next.ServeHTTP(response, request)
	})
}

func hasTenantWideDataScope(bundle identitysdk.AccessBundle, permission string) bool {
	separator := strings.LastIndexByte(permission, '.')
	if separator <= 0 || separator == len(permission)-1 {
		return false
	}
	resource, action := permission[:separator], permission[separator+1:]
	allowed := false
	for _, policy := range bundle.DataPolicies {
		if string(policy.Resource) != resource || string(policy.Action) != action {
			continue
		}
		if policy.Effect == identitysdk.EffectDeny {
			return false
		}
		if policy.Effect != identitysdk.EffectAllow {
			continue
		}
		for _, scope := range policy.DataScopes {
			if scope == identitysdk.DataScopeAll {
				allowed = true
			}
		}
	}
	return allowed
}

func (handler *managementHandler) allowRate(response http.ResponseWriter, request *http.Request, policy ManagementEndpointPolicy, principal identitysdk.Principal) bool {
	decision, err := handler.rateLimiter.AllowManagementRequest(request.Context(), ManagementRateLimitRequest{
		TenantID: principal.TenantID, UserID: principal.UserID, PolicyID: policy.ID,
		Limit: int64(policy.RateLimit.MaximumRequests), Window: time.Duration(policy.RateLimit.WindowSeconds) * time.Second, Now: handler.clock.Now().UTC(),
	})
	if err != nil {
		handler.reject(response, request, policy, http.StatusServiceUnavailable, "rate_limit_unavailable", "rate_limit_unavailable")
		return false
	}
	if !decision.Allowed {
		seconds := int64((decision.RetryAfter + time.Second - 1) / time.Second)
		if seconds < 1 {
			seconds = 1
		}
		response.Header().Set("Retry-After", strconv.FormatInt(seconds, 10))
		handler.reject(response, request, policy, http.StatusTooManyRequests, "rate_limited", "rate_limited")
		return false
	}
	return true
}

func (handler *managementHandler) identityError(response http.ResponseWriter, request *http.Request, status int, _ string) {
	if status >= http.StatusInternalServerError {
		status = http.StatusServiceUnavailable
	}
	code := "unauthorized"
	if status == http.StatusForbidden {
		code = "forbidden"
	} else if status == http.StatusServiceUnavailable {
		code = "identity_unavailable"
	}
	policy := handler.policiesByPath[request.URL.Path]
	handler.reject(response, request, policy, status, code, "authentication_failed")
}

func (handler *managementHandler) reject(response http.ResponseWriter, request *http.Request, policy ManagementEndpointPolicy, status int, code, reason string) {
	if status == http.StatusUnauthorized {
		response.Header().Set("WWW-Authenticate", "Bearer")
	}
	handler.recordSecurityEvent(request, policy, reason)
	writeError(response, status, code)
}

func (handler *managementHandler) recordSecurityEvent(request *http.Request, policy ManagementEndpointPolicy, reason string) {
	now := handler.clock.Now().UTC()
	random := make([]byte, sha256.Size)
	if _, err := rand.Read(random); err != nil {
		return
	}
	event := SecurityEvent{EventID: hex.EncodeToString(random), PolicyID: policy.ID, Method: request.Method, Reason: reason, OccurredAt: now}
	if origin := request.Header.Get("Origin"); origin != "" {
		digest := sha256.Sum256([]byte(origin))
		event.OriginDigest = hex.EncodeToString(digest[:])
	}
	if principal, ok := identitysdk.PrincipalFromContext(request.Context()); ok {
		event.TenantID, event.UserID, event.AuthorizationRevision = principal.TenantID, principal.UserID, principal.AuthorizationRevision
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(request.Context()), 500*time.Millisecond)
	defer cancel()
	_ = handler.securityEvents.RecordManagementSecurityEvent(ctx, event)
}

func (handler *managementHandler) allowOrigin(response http.ResponseWriter, request *http.Request, policy ManagementEndpointPolicy) (string, bool) {
	values := request.Header.Values("Origin")
	if len(values) == 0 {
		return "", true
	}
	if len(values) != 1 {
		handler.reject(response, request, policy, http.StatusForbidden, "forbidden", "origin_invalid")
		return "", false
	}
	origin, err := canonicalOrigin(values[0], handler.development)
	if err != nil {
		handler.reject(response, request, policy, http.StatusForbidden, "forbidden", "origin_invalid")
		return "", false
	}
	if !managementOriginAllowed(policy, origin) {
		handler.reject(response, request, policy, http.StatusForbidden, "forbidden", "origin_forbidden")
		return "", false
	}
	response.Header().Set("Access-Control-Allow-Origin", origin)
	appendVary(response.Header(), "Origin")
	return origin, true
}

func (handler *managementHandler) preflight(response http.ResponseWriter, request *http.Request) {
	policy, known := handler.policiesByPath[request.URL.Path]
	if !known {
		policy = unknownManagementPolicy()
	}
	if !known || len(request.Header.Values("Origin")) != 1 || len(request.Header.Values("Access-Control-Request-Method")) != 1 ||
		strings.ToUpper(strings.TrimSpace(request.Header.Get("Access-Control-Request-Method"))) != string(policy.Method) {
		handler.reject(response, request, policy, http.StatusForbidden, "forbidden", "preflight_invalid")
		return
	}
	origin, ok := handler.allowOrigin(response, request, policy)
	if !ok {
		return
	}
	headers, ok := preflightHeaders(request.Header.Values("Access-Control-Request-Headers"), string(policy.Method))
	if !ok {
		handler.reject(response, request, policy, http.StatusForbidden, "forbidden", "preflight_headers_invalid")
		return
	}
	response.Header().Set("Access-Control-Allow-Origin", origin)
	response.Header().Set("Access-Control-Allow-Methods", string(policy.Method))
	if len(headers) != 0 {
		response.Header().Set("Access-Control-Allow-Headers", strings.Join(headers, ", "))
	}
	response.Header().Set("Access-Control-Max-Age", "600")
	appendVary(response.Header(), "Access-Control-Request-Method")
	appendVary(response.Header(), "Access-Control-Request-Headers")
	response.WriteHeader(http.StatusNoContent)
}

func preflightHeaders(values []string, method string) ([]string, bool) {
	allowed := map[string]string{"authorization": "Authorization"}
	if method == http.MethodPost {
		allowed["content-type"] = "Content-Type"
		allowed["idempotency-key"] = "Idempotency-Key"
	}
	seen := map[string]struct{}{}
	result := []string{}
	for _, value := range values {
		for _, entry := range strings.Split(value, ",") {
			entry = strings.ToLower(strings.TrimSpace(entry))
			canonical, ok := allowed[entry]
			if !ok || entry == "" {
				return nil, false
			}
			if _, duplicate := seen[entry]; !duplicate {
				seen[entry] = struct{}{}
				result = append(result, canonical)
			}
		}
	}
	sort.Strings(result)
	return result, true
}

func parseRuntimeQuery(values url.Values, tenantID string) (handlers.RuntimeManagementQuery, error) {
	page, sortValue, err := parsePageAndSort(values, "updated_at")
	if err != nil {
		return handlers.RuntimeManagementQuery{}, err
	}
	query := handlers.RuntimeManagementQuery{
		TenantID: tenantID, Page: page, Sort: sortValue, State: domain.RuntimeState(values.Get("state")),
		Driver: domain.DriverKind(values.Get("driver")), UserID: values.Get("user_id"), ExecutionProfile: values.Get("execution_profile"),
	}
	return query, query.Validate()
}

func parseWorkspaceQuery(values url.Values, tenantID string) (handlers.WorkspaceManagementQuery, error) {
	page, sortValue, err := parsePageAndSort(values, "updated_at")
	if err != nil {
		return handlers.WorkspaceManagementQuery{}, err
	}
	query := handlers.WorkspaceManagementQuery{
		TenantID: tenantID, Page: page, Sort: sortValue, State: domain.WorkspaceState(values.Get("state")),
		RuntimeID: domain.RuntimeID(values.Get("runtime_id")), UserID: values.Get("user_id"), ExecutionProfile: values.Get("execution_profile"),
	}
	return query, query.Validate()
}

func parsePageAndSort(values url.Values, defaultSort string) (handlers.ManagementPage, handlers.ManagementSort, error) {
	page, size := 1, handlers.DefaultManagementPageSize
	var err error
	if raw := values.Get("page"); raw != "" {
		page, err = strconv.Atoi(raw)
		if err != nil {
			return handlers.ManagementPage{}, handlers.ManagementSort{}, err
		}
	}
	if raw := values.Get("page_size"); raw != "" {
		size, err = strconv.Atoi(raw)
		if err != nil {
			return handlers.ManagementPage{}, handlers.ManagementSort{}, err
		}
	}
	field, direction := values.Get("sort"), values.Get("direction")
	if field == "" {
		field = defaultSort
	}
	if direction == "" {
		direction = "desc"
	}
	return handlers.ManagementPage{Number: page, Size: size}, handlers.ManagementSort{Field: field, Direction: direction}, nil
}

type pageResponse[T any] struct {
	Items    []T   `json:"items"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

type runtimeResponse struct {
	RuntimeID               string `json:"runtime_id"`
	UserID                  string `json:"user_id"`
	ExecutionProfile        string `json:"execution_profile"`
	Driver                  string `json:"driver"`
	NodeID                  string `json:"node_id,omitempty"`
	ImageReference          string `json:"image_reference"`
	ImageDigest             string `json:"image_digest"`
	CPUCount                uint16 `json:"cpu_count"`
	MemoryBytes             int64  `json:"memory_bytes"`
	VolumeBytes             int64  `json:"volume_bytes"`
	PIDLimit                uint32 `json:"pid_limit"`
	IdleTimeoutMilliseconds int64  `json:"idle_timeout_ms"`
	ReadOnlyRootFS          bool   `json:"read_only_root_fs"`
	SecurityProfileRevision string `json:"security_profile_revision"`
	NetworkPolicyRevision   string `json:"network_policy_revision"`
	FencingRevision         uint64 `json:"fencing_revision"`
	State                   string `json:"state"`
	ObservedAtMilliseconds  int64  `json:"observed_at_ms,omitempty"`
	CreatedAtMilliseconds   int64  `json:"created_at_ms"`
	UpdatedAtMilliseconds   int64  `json:"updated_at_ms"`
}

func runtimeResponseFrom(item handlers.RuntimeManagementItem) runtimeResponse {
	observedAt := int64(0)
	if !item.ObservedAt.IsZero() {
		observedAt = item.ObservedAt.UnixMilli()
	}
	return runtimeResponse{
		RuntimeID: string(item.RuntimeID), UserID: item.UserID, ExecutionProfile: item.ExecutionProfile, Driver: string(item.Driver), NodeID: string(item.NodeID),
		ImageReference: item.ImageReference, ImageDigest: item.ImageDigest, CPUCount: item.CPUCount, MemoryBytes: item.MemoryBytes,
		VolumeBytes: item.VolumeBytes, PIDLimit: item.PIDLimit, IdleTimeoutMilliseconds: item.IdleTimeout.Milliseconds(), ReadOnlyRootFS: item.ReadOnlyRootFS,
		SecurityProfileRevision: item.SecurityProfileRevision, NetworkPolicyRevision: item.NetworkPolicyRevision, FencingRevision: item.FencingRevision,
		State: string(item.State), ObservedAtMilliseconds: observedAt, CreatedAtMilliseconds: item.CreatedAt.UnixMilli(), UpdatedAtMilliseconds: item.UpdatedAt.UnixMilli(),
	}
}

type workspaceResponse struct {
	WorkspaceID           string `json:"workspace_id"`
	RuntimeID             string `json:"runtime_id"`
	UserID                string `json:"user_id"`
	ExecutionProfile      string `json:"execution_profile"`
	RelativePath          string `json:"relative_path"`
	State                 string `json:"state"`
	CreatedAtMilliseconds int64  `json:"created_at_ms"`
	UpdatedAtMilliseconds int64  `json:"updated_at_ms"`
}

func workspaceResponseFrom(item handlers.WorkspaceManagementItem) workspaceResponse {
	return workspaceResponse{
		WorkspaceID: string(item.WorkspaceID), RuntimeID: string(item.RuntimeID), UserID: item.UserID, ExecutionProfile: item.ExecutionProfile,
		RelativePath: item.RelativePath, State: string(item.State), CreatedAtMilliseconds: item.CreatedAt.UnixMilli(), UpdatedAtMilliseconds: item.UpdatedAt.UnixMilli(),
	}
}

func parseAllowedOrigins(values []string, development bool) (map[string]struct{}, error) {
	result := map[string]struct{}{}
	for _, value := range values {
		origin, err := canonicalOrigin(value, development)
		if err != nil {
			return nil, err
		}
		result[origin] = struct{}{}
	}
	if len(result) == 0 {
		return nil, errors.New("at least one control management origin is required")
	}
	return result, nil
}

func sortedStringSet(source map[string]struct{}) []string {
	result := make([]string, 0, len(source))
	for value := range source {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func managementOriginAllowed(policy ManagementEndpointPolicy, origin string) bool {
	for _, allowed := range policy.CORS.AllowedOrigins {
		if origin == allowed {
			return true
		}
	}
	return false
}

func canonicalOrigin(raw string, development bool) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.User != nil || parsed.Host == "" || parsed.Path != "" || parsed.RawPath != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("control management origin is invalid")
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	scheme := strings.ToLower(parsed.Scheme)
	loopback := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if host == "" || scheme != "https" && (!development || scheme != "http" || !loopback) {
		return "", errors.New("control management origin must use HTTPS")
	}
	port := parsed.Port()
	if port == "" {
		if scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return "", errors.New("control management origin port is invalid")
	}
	hostPort := host
	if strings.Contains(host, ":") {
		hostPort = "[" + host + "]"
	}
	if !(scheme == "https" && port == "443" || scheme == "http" && port == "80") {
		hostPort = net.JoinHostPort(host, port)
	}
	return scheme + "://" + hostPort, nil
}

func uniqueBearer(request *http.Request) bool {
	values := request.Header.Values("Authorization")
	if len(values) != 1 || strings.Contains(values[0], ",") {
		return false
	}
	_, ok := identityhttp.BearerToken(request)
	return ok
}

func stringSet(values ...string) map[string]struct{} {
	result := make(map[string]struct{}, len(values))
	for _, value := range values {
		result[value] = struct{}{}
	}
	return result
}

func cloneStringSet(source map[string]struct{}) map[string]struct{} {
	result := make(map[string]struct{}, len(source))
	for value := range source {
		result[value] = struct{}{}
	}
	return result
}

func setSecurityHeaders(header http.Header) {
	header.Set("Cache-Control", "no-store")
	header.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	header.Set("Cross-Origin-Resource-Policy", "same-site")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("X-Frame-Options", "DENY")
}

func appendVary(header http.Header, value string) {
	for _, current := range header.Values("Vary") {
		for _, entry := range strings.Split(current, ",") {
			if strings.EqualFold(strings.TrimSpace(entry), value) {
				return
			}
		}
	}
	header.Add("Vary", value)
}

func writeError(response http.ResponseWriter, status int, code string) {
	writeJSON(response, status, map[string]string{"error": code})
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }
