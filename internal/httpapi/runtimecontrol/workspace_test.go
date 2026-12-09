package runtimecontrol

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	identitysdk "github.com/domainry/domainry-identity-sdk"
	protocol "github.com/domainry/praxis-protocol/go/v8"
)

func TestWorkspaceCommandBindsIdempotencyHeaderToCommandID(t *testing.T) {
	application := &workspaceHTTPApplicationStub{}
	authenticator := &authenticatorStub{principal: workspacePrincipal(PermissionWorkspaceManage)}
	handler, err := NewWorkspaceHandler(Config{AllowedOrigins: []string{"https://console.example.com"}, Clock: fixedClock{}}, authenticator, application)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"command":"delete","params":{"commandId":"delete-a","workspaceId":"workspace-a","deleteData":false}}`
	request := httptest.NewRequest(http.MethodPost, CodeBasePath+"/workspaces/command", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer human-access-token")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "delete-b")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest || application.calls != 0 {
		t.Fatalf("status=%d calls=%d body=%s", response.Code, application.calls, response.Body.String())
	}

	request = httptest.NewRequest(http.MethodPost, CodeBasePath+"/workspaces/command", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer human-access-token")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "delete-a")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || application.calls != 1 || application.tenantID != "tenant-a" || application.userID != "user-a" {
		t.Fatalf("status=%d calls=%d tenant=%q user=%q body=%s", response.Code, application.calls, application.tenantID, application.userID, response.Body.String())
	}
}

func TestWorkspaceReadRejectsSelfReportedIdentityBeforeAuthentication(t *testing.T) {
	application := &workspaceHTTPApplicationStub{}
	authenticator := &authenticatorStub{principal: workspacePrincipal(PermissionWorkspaceRead)}
	handler, err := NewWorkspaceHandler(Config{AllowedOrigins: []string{"https://console.example.com"}, Clock: fixedClock{}}, authenticator, application)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, CodeBasePath+"/config", nil)
	request.Header.Set("Authorization", "Bearer human-access-token")
	request.Header.Set("X-Tenant-ID", "tenant-b")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest || authenticator.calls != 0 || application.calls != 0 {
		t.Fatalf("status=%d auth=%d calls=%d body=%s", response.Code, authenticator.calls, application.calls, response.Body.String())
	}
}

func TestWorkspaceListRejectsTransportIdempotencyKey(t *testing.T) {
	application := &workspaceHTTPApplicationStub{}
	authenticator := &authenticatorStub{principal: workspacePrincipal(PermissionWorkspaceRead)}
	handler, err := NewWorkspaceHandler(Config{AllowedOrigins: []string{"https://console.example.com"}, Clock: fixedClock{}}, authenticator, application)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"command":"list","params":{"cursor":null,"limit":25}}`
	request := httptest.NewRequest(http.MethodPost, CodeBasePath+"/workspaces/command", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer human-access-token")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "unrelated")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest || application.calls != 0 {
		t.Fatalf("status=%d calls=%d body=%s", response.Code, application.calls, response.Body.String())
	}
}

type workspaceHTTPApplicationStub struct {
	calls    int
	tenantID string
	userID   string
}

func (stub *workspaceHTTPApplicationStub) Configuration() protocol.ControlConfiguration {
	stub.calls++
	return protocol.ControlConfiguration{ProtocolVersion: protocol.CurrentProtocolVersion()}
}

func (stub *workspaceHTTPApplicationStub) Nodes(context.Context) (protocol.NodeList, error) {
	stub.calls++
	return protocol.NodeList{}, nil
}

func (stub *workspaceHTTPApplicationStub) Execute(_ context.Context, tenantID, userID string, command protocol.WorkspaceCommand, _ time.Time) (protocol.WorkspaceCommandResult, error) {
	stub.calls++
	stub.tenantID, stub.userID = tenantID, userID
	input := command.Params().(protocol.DeleteWorkspaceCommand)
	return protocol.NewWorkspaceAcceptedResult(protocol.WorkspaceCommandAccepted{
		CommandID: input.CommandID, WorkspaceID: input.WorkspaceID, ObservedStatus: protocol.WorkspaceDeleting,
	}), nil
}

func workspacePrincipal(permission string) identitysdk.Principal {
	resource, action := identitysdk.ResourceType("code.workspaces"), identitysdk.Action("read")
	if permission == PermissionWorkspaceManage {
		resource, action = identitysdk.ResourceType("code.workspaces"), identitysdk.Action("manage")
	}
	bundle := &identitysdk.AccessBundle{
		ContractVersion: identitysdk.CurrentPolicyBundleVersion, AuthorizationRevision: "revision-a", ExpiresAt: managementTestNow.Add(time.Hour),
		Subject:        identitysdk.Subject{TenantID: "tenant-a", SubjectID: "user-a"},
		FunctionGrants: []identitysdk.FunctionGrant{{Resource: resource, Action: action, Effect: identitysdk.EffectAllow}},
		DataPolicies:   []identitysdk.DataPolicy{{Key: "workspace-access", Resource: resource, Action: action, Effect: identitysdk.EffectAllow, DataScopes: []identitysdk.DataScope{identitysdk.DataScopeOwner}}},
	}
	return identitysdk.Principal{
		ContractVersion: identitysdk.PrincipalContextContractVersion, Known: true, TenantID: "tenant-a", UserID: "user-a",
		AuthorizationRevision: "revision-a", AccessBundle: bundle,
	}
}
