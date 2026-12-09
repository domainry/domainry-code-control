package runtimecontrol

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	identitysdk "github.com/domainry/domainry-identity-sdk"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

var managementTestNow = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

func TestManagementPoliciesUsePublishedSecurityContract(t *testing.T) {
	policies, err := buildManagementEndpointPolicies([]string{"https://console.example.com"})
	if err != nil || len(policies) != 5 {
		t.Fatalf("policies=%d error=%v", len(policies), err)
	}
	securityPolicies := make([]protocol.ManagementEndpointSecurityPolicy, len(policies))
	for index, policy := range policies {
		securityPolicies[index] = policy.ManagementEndpointSecurityPolicy
		if policy.ContractVersion != protocol.ManagementEndpointSecurityContractVersion || policy.Audience != managementAudience ||
			len(policy.CORS.AllowedOrigins) != 1 || policy.CORS.AllowedOrigins[0] != "https://console.example.com" {
			t.Fatalf("policy[%d]=%+v", index, policy)
		}
	}
	if err := (protocol.ManagementSecurityAPISchema{Policies: securityPolicies}).Validate(); err != nil {
		t.Fatal(err)
	}
	for _, policy := range policies[2:] {
		if !policy.Assurance.ReauthorizationRequired || policy.Idempotency != protocol.ManagementIdempotencyRequired || !policy.CORS.RequireOrigin {
			t.Fatalf("mutation policy is incomplete: %+v", policy)
		}
	}
}

func TestManagementMutationRequiresOnlineReauthorization(t *testing.T) {
	authenticator := &authenticatorStub{principal: managementPrincipalFor(PermissionRepositoryConnectionManage)}
	authorization := &authorizationStub{}
	queries := &managementQueriesStub{}
	handler, err := NewManagementHandler(Config{
		AllowedOrigins: []string{"https://console.example.com"}, Clock: fixedClock{},
	}, authenticator, authorization, queries, &rateLimiterStub{decision: ManagementRateLimitDecision{Allowed: true}}, &securityRecorderStub{})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, ManagementBasePath+"/git-connections", strings.NewReader(
		`{"connection_id":"connection-a","provider":"public","upstream_origin":"https://github.com","credential_secret_id":"","credential_grant_id":"","active":true}`,
	))
	request.Header.Set("Authorization", "Bearer human-access-token")
	request.Header.Set("Origin", "https://console.example.com")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "connection-create-a")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden || authorization.calls != 1 || queries.connectionCalls != 0 {
		t.Fatalf("status=%d authorization=%d mutations=%d", response.Code, authorization.calls, queries.connectionCalls)
	}
}

func TestManagementRuntimeListDerivesTenantAndOmitsInternalEndpoint(t *testing.T) {
	application := newManagementTestApplication(t, identitysdk.DataScopeAll)
	response := performManagementRequest(application.handler, ManagementBasePath+"/runtimes?page=1&page_size=25")
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	if application.queries.runtimeQuery.TenantID != "tenant-a" || application.queries.runtimeQuery.Page.Size != 25 {
		t.Fatalf("query was not derived from principal: %+v", application.queries.runtimeQuery)
	}
	body := response.Body.String()
	for _, forbidden := range []string{"tenant-a", "owner-key", "runtime.internal", "access-token", "authorization_revision"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("response contains %q: %s", forbidden, body)
		}
	}
	if response.Header().Get("Cache-Control") != "no-store" || response.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Fatalf("unsafe response headers: %#v", response.Header())
	}
}

func TestManagementRejectsSelfReportedTenantBeforeAuthentication(t *testing.T) {
	application := newManagementTestApplication(t, identitysdk.DataScopeAll)
	response := performManagementRequest(application.handler, ManagementBasePath+"/runtimes?tenant_id=tenant-b")
	if response.Code != http.StatusBadRequest || application.authenticator.calls != 0 || application.queries.runtimeCalls != 0 {
		t.Fatalf("status=%d auth=%d queries=%d body=%s", response.Code, application.authenticator.calls, application.queries.runtimeCalls, response.Body.String())
	}
}

func TestManagementWorkspaceRuntimeFilterRemainsPrincipalTenantBound(t *testing.T) {
	application := newManagementTestApplication(t, identitysdk.DataScopeAll)
	response := performManagementRequest(application.handler, ManagementBasePath+"/workspaces?runtime_id=runtime-a")
	if response.Code != http.StatusOK || application.queries.workspaceQuery.TenantID != "tenant-a" || application.queries.workspaceQuery.RuntimeID != "runtime-a" {
		t.Fatalf("status=%d query=%+v body=%s", response.Code, application.queries.workspaceQuery, response.Body.String())
	}
	response = performManagementRequest(application.handler, ManagementBasePath+"/workspaces?runtime_id=../../tenant-b")
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid runtime filter status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestManagementRequiresTenantWideDataScope(t *testing.T) {
	application := newManagementTestApplication(t, identitysdk.DataScopeOwner)
	response := performManagementRequest(application.handler, ManagementBasePath+"/runtimes")
	if response.Code != http.StatusForbidden || application.queries.runtimeCalls != 0 {
		t.Fatalf("status=%d queries=%d body=%s", response.Code, application.queries.runtimeCalls, response.Body.String())
	}
}

func TestManagementRejectsDuplicateBearerCookieAndUntrustedOrigin(t *testing.T) {
	application := newManagementTestApplication(t, identitysdk.DataScopeAll)
	request := httptest.NewRequest(http.MethodGet, ManagementBasePath+"/workspaces", nil)
	request.Header.Add("Authorization", "Bearer first")
	request.Header.Add("Authorization", "Bearer second")
	response := httptest.NewRecorder()
	application.handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized || application.authenticator.calls != 0 {
		t.Fatalf("duplicate bearer status=%d auth=%d", response.Code, application.authenticator.calls)
	}

	request = httptest.NewRequest(http.MethodGet, ManagementBasePath+"/workspaces", nil)
	request.Header.Set("Authorization", "Bearer human-access-token")
	request.Header.Set("Cookie", "session=ambient")
	response = httptest.NewRecorder()
	application.handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("cookie status=%d", response.Code)
	}

	request = httptest.NewRequest(http.MethodGet, ManagementBasePath+"/workspaces", nil)
	request.Header.Set("Authorization", "Bearer human-access-token")
	request.Header.Set("Origin", "https://evil.example")
	response = httptest.NewRecorder()
	application.handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden || response.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("origin status=%d headers=%#v", response.Code, response.Header())
	}
}

func TestManagementPreflightAllowsOnlyAuthorization(t *testing.T) {
	application := newManagementTestApplication(t, identitysdk.DataScopeAll)
	request := httptest.NewRequest(http.MethodOptions, ManagementBasePath+"/runtimes", nil)
	request.Header.Set("Origin", "https://console.example.com")
	request.Header.Set("Access-Control-Request-Method", http.MethodGet)
	request.Header.Set("Access-Control-Request-Headers", "Authorization")
	response := httptest.NewRecorder()
	application.handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || response.Header().Get("Access-Control-Allow-Origin") != "https://console.example.com" ||
		response.Header().Get("Access-Control-Allow-Credentials") != "" || application.authenticator.calls != 0 {
		t.Fatalf("status=%d headers=%#v auth=%d", response.Code, response.Header(), application.authenticator.calls)
	}

	request = httptest.NewRequest(http.MethodOptions, ManagementBasePath+"/runtimes", nil)
	request.Header.Set("Origin", "https://console.example.com")
	request.Header.Set("Access-Control-Request-Method", http.MethodGet)
	request.Header.Set("Access-Control-Request-Headers", "Authorization, X-Tenant-ID")
	response = httptest.NewRecorder()
	application.handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("unsafe preflight status=%d", response.Code)
	}
}

func TestManagementCreatesTenantConnectionWithoutReturningCredentialReferences(t *testing.T) {
	application := newManagementMutationTestApplication(t, PermissionRepositoryConnectionManage)
	body := `{"connection_id":"connection-a","provider":"github","upstream_origin":"https://github.com","credential_secret_id":"secret-a","credential_grant_id":"grant-a","active":true}`
	request := httptest.NewRequest(http.MethodPost, ManagementBasePath+"/git-connections", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer human-access-token")
	request.Header.Set("Origin", "https://console.example.com")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "connection-create-a")
	response := httptest.NewRecorder()
	application.handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated || strings.Contains(response.Body.String(), "secret-a") || strings.Contains(response.Body.String(), "grant-a") {
		t.Fatalf("status=%d body=%q", response.Code, response.Body.String())
	}
	if application.queries.connectionCalls != 1 || application.queries.connection.TenantID != "tenant-a" ||
		application.queries.connectionMutation.TenantID != "tenant-a" || application.queries.connectionMutation.UserID != "user-a" {
		t.Fatalf("connection=%+v mutation=%+v", application.queries.connection, application.queries.connectionMutation)
	}
}

func TestManagementRejectsSelfDeclaredTenantAndDuplicateJSONBeforeMutation(t *testing.T) {
	for name, body := range map[string]string{
		"tenant":    `{"tenant_id":"tenant-b","connection_id":"connection-a","provider":"public","upstream_origin":"https://github.com","credential_secret_id":"","credential_grant_id":"","active":true}`,
		"duplicate": `{"connection_id":"connection-a","connection_id":"connection-b","provider":"public","upstream_origin":"https://github.com","credential_secret_id":"","credential_grant_id":"","active":true}`,
	} {
		t.Run(name, func(t *testing.T) {
			application := newManagementMutationTestApplication(t, PermissionRepositoryConnectionManage)
			request := httptest.NewRequest(http.MethodPost, ManagementBasePath+"/git-connections", strings.NewReader(body))
			request.Header.Set("Authorization", "Bearer human-access-token")
			request.Header.Set("Origin", "https://console.example.com")
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("Idempotency-Key", "connection-create-a")
			response := httptest.NewRecorder()
			application.handler.ServeHTTP(response, request)
			if response.Code != http.StatusBadRequest || application.queries.connectionCalls != 0 {
				t.Fatalf("status=%d calls=%d", response.Code, application.queries.connectionCalls)
			}
		})
	}
}

func TestManagementSnapshotUsesPrincipalTenantAndExactIdempotencyKey(t *testing.T) {
	authenticator := &authenticatorStub{principal: managementPrincipalFor(PermissionRuntimeSnapshotManage)}
	queries := &managementQueriesStub{}
	snapshots := &snapshotApplicationStub{}
	handler, err := NewManagementHandler(Config{
		AllowedOrigins: []string{"https://console.example.com"}, Clock: fixedClock{}, Snapshots: snapshots,
	}, authenticator, &authorizationStub{allowed: true}, queries, &rateLimiterStub{decision: ManagementRateLimitDecision{Allowed: true}}, &securityRecorderStub{})
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, ManagementBasePath+"/runtime-snapshots", strings.NewReader(
		`{"command_id":"command-a","runtime_id":"runtime-a","snapshot_id":"snapshot-a"}`,
	))
	request.Header.Set("Authorization", "Bearer human-access-token")
	request.Header.Set("Origin", "https://console.example.com")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "command-b")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || snapshots.calls != 0 {
		t.Fatalf("mismatched idempotency status=%d calls=%d", response.Code, snapshots.calls)
	}

	request = httptest.NewRequest(http.MethodPost, ManagementBasePath+"/runtime-snapshots", strings.NewReader(
		`{"tenant_id":"tenant-b","command_id":"command-a","runtime_id":"runtime-a","snapshot_id":"snapshot-a"}`,
	))
	request.Header.Set("Authorization", "Bearer human-access-token")
	request.Header.Set("Origin", "https://console.example.com")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "command-a")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || snapshots.calls != 0 {
		t.Fatalf("self-reported tenant status=%d calls=%d", response.Code, snapshots.calls)
	}

	request = httptest.NewRequest(http.MethodPost, ManagementBasePath+"/runtime-snapshots", strings.NewReader(
		`{"command_id":"command-a","runtime_id":"runtime-a","snapshot_id":"snapshot-a"}`,
	))
	request.Header.Set("Authorization", "Bearer human-access-token")
	request.Header.Set("Origin", "https://console.example.com")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "command-a")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted || snapshots.calls != 1 || snapshots.tenantID != "tenant-a" {
		t.Fatalf("valid snapshot status=%d calls=%d tenant=%q body=%s", response.Code, snapshots.calls, snapshots.tenantID, response.Body.String())
	}
}

func TestManagementMutationRequiresOriginBeforeAuthentication(t *testing.T) {
	application := newManagementMutationTestApplication(t, PermissionRepositoryConnectionManage)
	request := httptest.NewRequest(http.MethodPost, ManagementBasePath+"/git-connections", strings.NewReader(
		`{"connection_id":"connection-a","provider":"public","upstream_origin":"https://github.com","credential_secret_id":"","credential_grant_id":"","active":true}`,
	))
	request.Header.Set("Authorization", "Bearer human-access-token")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "connection-create-a")
	response := httptest.NewRecorder()
	application.handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden || application.authenticator.calls != 0 || application.queries.connectionCalls != 0 {
		t.Fatalf("status=%d authentication=%d mutations=%d", response.Code, application.authenticator.calls, application.queries.connectionCalls)
	}
}

func TestManagementRejectsPlainTextMarkupBeforeMutation(t *testing.T) {
	application := newManagementMutationTestApplication(t, PermissionRepositoryBindingManage)
	request := httptest.NewRequest(http.MethodPost, ManagementBasePath+"/repository-bindings", strings.NewReader(
		`{"repository_binding_id":"binding-a","connection_id":"connection-a","repository_path":"<script>alert(1)</script>","default_branch":"main","access":"read_only","active":true}`,
	))
	request.Header.Set("Authorization", "Bearer human-access-token")
	request.Header.Set("Origin", "https://console.example.com")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "binding-create-a")
	response := httptest.NewRecorder()
	application.handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || application.queries.bindingCalls != 0 {
		t.Fatalf("status=%d mutations=%d", response.Code, application.queries.bindingCalls)
	}
}

type managementTestApplication struct {
	handler       http.Handler
	authenticator *authenticatorStub
	queries       *managementQueriesStub
	rateLimiter   *rateLimiterStub
	security      *securityRecorderStub
}

func newManagementTestApplication(t *testing.T, scope identitysdk.DataScope) managementTestApplication {
	t.Helper()
	authenticator := &authenticatorStub{principal: managementPrincipal(scope)}
	queries := &managementQueriesStub{}
	rateLimiter := &rateLimiterStub{decision: ManagementRateLimitDecision{Allowed: true}}
	security := &securityRecorderStub{}
	handler, err := NewManagementHandler(Config{
		AllowedOrigins: []string{"https://console.example.com"}, Clock: fixedClock{},
	}, authenticator, &authorizationStub{allowed: true}, queries, rateLimiter, security)
	if err != nil {
		t.Fatal(err)
	}
	return managementTestApplication{handler: handler, authenticator: authenticator, queries: queries, rateLimiter: rateLimiter, security: security}
}

func newManagementMutationTestApplication(t *testing.T, permission string) managementTestApplication {
	t.Helper()
	authenticator := &authenticatorStub{principal: managementPrincipalFor(permission)}
	queries := &managementQueriesStub{}
	rateLimiter := &rateLimiterStub{decision: ManagementRateLimitDecision{Allowed: true}}
	security := &securityRecorderStub{}
	handler, err := NewManagementHandler(Config{
		AllowedOrigins: []string{"https://console.example.com"}, Clock: fixedClock{},
	}, authenticator, &authorizationStub{allowed: true}, queries, rateLimiter, security)
	if err != nil {
		t.Fatal(err)
	}
	return managementTestApplication{handler: handler, authenticator: authenticator, queries: queries, rateLimiter: rateLimiter, security: security}
}

func managementPrincipalFor(permission string) identitysdk.Principal {
	separator := strings.LastIndexByte(permission, '.')
	resource, action := identitysdk.ResourceType(permission[:separator]), identitysdk.Action(permission[separator+1:])
	bundle := &identitysdk.AccessBundle{
		ContractVersion: identitysdk.CurrentPolicyBundleVersion, AuthorizationRevision: "revision-a", ExpiresAt: managementTestNow.Add(time.Hour),
		Subject:        identitysdk.Subject{TenantID: "tenant-a", SubjectID: "user-a"},
		FunctionGrants: []identitysdk.FunctionGrant{{Resource: resource, Action: action, Effect: identitysdk.EffectAllow}},
		DataPolicies: []identitysdk.DataPolicy{{
			Key: "management-access", Resource: resource, Action: action, Effect: identitysdk.EffectAllow,
			DataScopes: []identitysdk.DataScope{identitysdk.DataScopeAll},
		}},
	}
	return identitysdk.Principal{
		ContractVersion: identitysdk.PrincipalContextContractVersion, Known: true, TenantID: "tenant-a", UserID: "user-a",
		AuthorizationRevision: "revision-a", AccessBundle: bundle,
	}
}

func managementPrincipal(scope identitysdk.DataScope) identitysdk.Principal {
	resource, action := identitysdk.ResourceType("code.control_resources"), identitysdk.Action("read")
	predicate := identitysdk.Predicate{}
	if scope == identitysdk.DataScopeOwner {
		predicate = identitysdk.Predicate{Fact: "owner_user_id", Operator: identitysdk.OperatorEqual, Value: "$subject.id"}
	}
	bundle := &identitysdk.AccessBundle{
		ContractVersion: identitysdk.CurrentPolicyBundleVersion, AuthorizationRevision: "revision-a", ExpiresAt: managementTestNow.Add(time.Hour),
		Subject:        identitysdk.Subject{TenantID: "tenant-a", SubjectID: "user-a"},
		FunctionGrants: []identitysdk.FunctionGrant{{Resource: resource, Action: action, Effect: identitysdk.EffectAllow}},
		DataPolicies:   []identitysdk.DataPolicy{{Key: "control-resources-read", Resource: resource, Action: action, Effect: identitysdk.EffectAllow, DataScopes: []identitysdk.DataScope{scope}, Predicate: predicate}},
	}
	return identitysdk.Principal{
		ContractVersion: identitysdk.PrincipalContextContractVersion, Known: true, TenantID: "tenant-a", UserID: "user-a",
		AuthorizationRevision: "revision-a", AccessBundle: bundle,
	}
}

func performManagementRequest(handler http.Handler, target string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, target, nil)
	request.Header.Set("Authorization", "Bearer human-access-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

type authenticatorStub struct {
	principal identitysdk.Principal
	calls     int
}

type authorizationStub struct {
	allowed bool
	calls   int
}

func (stub *authorizationStub) ResolveAccess(context.Context, identitysdk.AccessBundleRequest) (identitysdk.AccessBundle, error) {
	return identitysdk.AccessBundle{}, errors.New("not implemented")
}

func (stub *authorizationStub) Reauthorize(_ context.Context, request identitysdk.DecisionRequest) (identitysdk.AccessDecision, error) {
	stub.calls++
	return identitysdk.AccessDecision{
		UserID: request.Identity.Principal.UserID, ObjectKey: request.Access.ObjectKey, Action: request.Access.Action,
		Allowed: stub.allowed, AuthorizationRevision: request.Identity.Principal.AuthorizationRevision,
	}, nil
}

func (stub *authenticatorStub) Authenticate(context.Context, string) (identitysdk.Principal, error) {
	stub.calls++
	return stub.principal, nil
}

type managementQueriesStub struct {
	runtimeQuery       handlers.RuntimeManagementQuery
	workspaceQuery     handlers.WorkspaceManagementQuery
	runtimeCalls       int
	connection         domain.GitProviderConnection
	connectionMutation handlers.RepositoryMutation
	connectionCalls    int
	bindingCalls       int
}

type snapshotApplicationStub struct {
	calls    int
	tenantID string
}

func (stub *snapshotApplicationStub) Request(
	_ context.Context,
	tenantID string,
	request protocol.CreateRuntimeSnapshotRequest,
	_ time.Time,
) (protocol.SnapshotCommandAccepted, error) {
	stub.calls++
	stub.tenantID = tenantID
	return protocol.SnapshotCommandAccepted{
		CommandID: request.CommandID, RuntimeID: request.RuntimeID, SnapshotID: request.SnapshotID, ObservedStatus: protocol.SnapshotCreating,
	}, nil
}

func (stub *managementQueriesStub) CreateGitProviderConnection(
	_ context.Context,
	value domain.GitProviderConnection,
	mutation handlers.RepositoryMutation,
) (domain.GitProviderConnection, bool, error) {
	stub.connectionCalls++
	stub.connection = value
	stub.connectionMutation = mutation
	return value, false, nil
}

func (stub *managementQueriesStub) CreateRepositoryBinding(
	_ context.Context,
	value domain.RepositoryBinding,
	_ handlers.RepositoryMutation,
) (domain.RepositoryBinding, bool, error) {
	stub.bindingCalls++
	return value, false, nil
}

func (stub *managementQueriesStub) ListRuntimeManagement(_ context.Context, input handlers.RuntimeManagementQuery) (handlers.RuntimeManagementPage, error) {
	stub.runtimeCalls++
	stub.runtimeQuery = input
	now := managementTestNow
	return handlers.RuntimeManagementPage{Page: input.Page, Total: 1, Items: []handlers.RuntimeManagementItem{{
		RuntimeID: "runtime-a", UserID: "user-a", ExecutionProfile: "standard", Driver: domain.DriverKubernetes,
		ImageReference: "registry.example.com/praxis/runtime:3", ImageDigest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		CPUCount: 4, MemoryBytes: 8 << 30, VolumeBytes: 100 << 30, PIDLimit: 2048, IdleTimeout: time.Hour, ReadOnlyRootFS: true,
		SecurityProfileRevision: "security-v1", NetworkPolicyRevision: "network-v1", FencingRevision: 1, State: domain.StateReady,
		ObservedAt: now, CreatedAt: now, UpdatedAt: now,
	}}}, nil
}

func (stub *managementQueriesStub) ListWorkspaceManagement(_ context.Context, input handlers.WorkspaceManagementQuery) (handlers.WorkspaceManagementPage, error) {
	stub.workspaceQuery = input
	now := managementTestNow
	return handlers.WorkspaceManagementPage{Page: input.Page, Total: 1, Items: []handlers.WorkspaceManagementItem{{
		WorkspaceID: "workspace-a", RuntimeID: "runtime-a", UserID: "user-a", ExecutionProfile: "standard", RelativePath: "/workspaces/workspace-a",
		State: domain.WorkspaceReady, CreatedAt: now, UpdatedAt: now,
	}}}, nil
}

type rateLimiterStub struct {
	decision ManagementRateLimitDecision
	request  ManagementRateLimitRequest
}

func (stub *rateLimiterStub) AllowManagementRequest(_ context.Context, request ManagementRateLimitRequest) (ManagementRateLimitDecision, error) {
	stub.request = request
	return stub.decision, nil
}

type securityRecorderStub struct{ events []SecurityEvent }

func (stub *securityRecorderStub) RecordManagementSecurityEvent(_ context.Context, event SecurityEvent) error {
	stub.events = append(stub.events, event)
	return nil
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return managementTestNow }

func decodeJSON[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	return value
}
