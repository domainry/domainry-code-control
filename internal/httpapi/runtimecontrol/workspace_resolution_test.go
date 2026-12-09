package runtimecontrol

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/domainry/praxis-identity/serviceidentity"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
)

var workspaceResolutionTestNow = time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)

type workspaceResolutionVerifierStub struct {
	principal serviceidentity.Principal
	err       error
}

func (stub workspaceResolutionVerifierStub) Verify(
	_, _ string,
	_ serviceidentity.Grant,
	_ time.Time,
) (serviceidentity.Principal, error) {
	return stub.principal, stub.err
}

type workspaceResolutionRepositoryStub struct {
	resolved handlers.ConversationRuntime
	calls    int
}

func (stub *workspaceResolutionRepositoryStub) ResolveConversationRuntime(
	_ context.Context,
	tenantID string,
	userID string,
	workspaceID domain.WorkspaceID,
) (handlers.ConversationRuntime, error) {
	stub.calls++
	if stub.resolved.TenantID != tenantID || stub.resolved.UserID != userID || stub.resolved.WorkspaceID != workspaceID {
		return handlers.ConversationRuntime{}, handlers.ErrConversationRuntimeNotFound
	}
	return stub.resolved, nil
}

func TestWorkspaceResolutionUsesServicePrincipalTenantAndReadyBinding(t *testing.T) {
	repository := &workspaceResolutionRepositoryStub{resolved: handlers.ConversationRuntime{
		TenantID: "tenant-a", UserID: "user-a", RuntimeID: "runtime-a", WorkspaceID: "workspace-a",
	}}
	handler := workspaceResolutionTestHandler(t, repository)
	request := workspaceResolutionRequestFor(`{"user_id":"user-a","runtime_id":"runtime-a","workspace_id":"workspace-a"}`)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK || repository.calls != 1 || strings.Contains(response.Body.String(), "access_token") {
		t.Fatalf("status=%d calls=%d body=%s", response.Code, repository.calls, response.Body.String())
	}
}

func TestWorkspaceResolutionRejectsCallerAuthoredTenantBeforeRepository(t *testing.T) {
	repository := &workspaceResolutionRepositoryStub{}
	handler := workspaceResolutionTestHandler(t, repository)
	request := workspaceResolutionRequestFor(`{"user_id":"user-a","runtime_id":"runtime-a","workspace_id":"workspace-a"}`)
	request.Header.Set("X-Praxis-Tenant-ID", "tenant-b")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest || repository.calls != 0 {
		t.Fatalf("status=%d calls=%d", response.Code, repository.calls)
	}
}

func TestWorkspaceResolutionRejectsRuntimeOutsideWorkspaceBinding(t *testing.T) {
	repository := &workspaceResolutionRepositoryStub{resolved: handlers.ConversationRuntime{
		TenantID: "tenant-a", UserID: "user-a", RuntimeID: "runtime-a", WorkspaceID: "workspace-a",
	}}
	handler := workspaceResolutionTestHandler(t, repository)
	request := workspaceResolutionRequestFor(`{"user_id":"user-a","runtime_id":"runtime-b","workspace_id":"workspace-a"}`)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden || repository.calls != 1 {
		t.Fatalf("status=%d calls=%d", response.Code, repository.calls)
	}
}

func workspaceResolutionTestHandler(t *testing.T, repository *workspaceResolutionRepositoryStub) http.Handler {
	t.Helper()
	principal := serviceidentity.Principal{
		Subject: "service:praxis-llm-gateway", Audience: workspaceResolutionAudience,
		TenantID: "tenant-a", ApplicationKey: workspaceResolutionCaller, WorkloadKeyID: "gateway-key",
		AuthorizationRevision: "revision-a", Grants: []serviceidentity.Grant{workspaceResolutionGrant},
		Assurance: serviceidentity.WorkloadKeyAssurance, IssuedAt: workspaceResolutionTestNow.Add(-time.Minute),
		ExpiresAt: workspaceResolutionTestNow.Add(time.Minute),
	}
	handler, err := NewWorkspaceResolutionHandler(workspaceResolutionVerifierStub{principal: principal}, repository)
	if err != nil {
		t.Fatal(err)
	}
	concrete := handler.(*workspaceResolutionHandler)
	concrete.now = func() time.Time { return workspaceResolutionTestNow }
	return concrete
}

func workspaceResolutionRequestFor(body string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, WorkspaceResolutionPath, strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer service-token")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	return request
}
