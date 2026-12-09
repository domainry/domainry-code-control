package runtimecontrol

import (
	"errors"
	"net/http"
	"strings"
	"time"

	identityhttp "github.com/domainry/domainry-identity-sdk/httpmiddleware"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	"github.com/domainry/praxis-identity/serviceidentity"
)

const RepositoryResolutionPath = "/api/control-service/v1/repositories/resolve"

var repositoryResolutionGrant = serviceidentity.Grant{Resource: "repository", Action: "resolve"}

var repositoryResolutionCallers = map[string]struct{}{
	"praxis-git-broker": {},
	"praxis-secret":     {},
}

type repositoryResolutionHandler struct {
	verifier WorkspaceResolutionVerifier
	resolver handlers.ResolveRepositoryCapabilities
	now      func() time.Time
}

type repositoryResolutionRequest struct {
	UserID              string `json:"user_id"`
	RuntimeID           string `json:"runtime_id"`
	WorkspaceID         string `json:"workspace_id"`
	RepositoryBindingID string `json:"repository_binding_id"`
	BindingRevision     string `json:"binding_revision"`
	Operation           string `json:"operation"`
}

type repositoryResolutionResponse struct {
	TenantID            string `json:"tenant_id"`
	UserID              string `json:"user_id"`
	RuntimeID           string `json:"runtime_id"`
	WorkspaceID         string `json:"workspace_id"`
	RepositoryBindingID string `json:"repository_binding_id"`
	BindingRevision     string `json:"binding_revision"`
	Access              string `json:"access"`
	Provider            string `json:"provider"`
	UpstreamOrigin      string `json:"upstream_origin"`
	RepositoryPath      string `json:"repository_path"`
	ConnectionID        string `json:"connection_id"`
	ConnectionRevision  string `json:"connection_revision"`
	CredentialSecretID  string `json:"credential_secret_id"`
	CredentialGrantID   string `json:"credential_grant_id"`
}

func NewRepositoryResolutionHandler(verifier WorkspaceResolutionVerifier, resolver handlers.ResolveRepositoryCapabilities) (http.Handler, error) {
	if verifier == nil || resolver == nil {
		return nil, errors.New("Repository resolution dependencies are required")
	}
	return &repositoryResolutionHandler{verifier: verifier, resolver: resolver, now: func() time.Time { return time.Now().UTC() }}, nil
}

func (handler *repositoryResolutionHandler) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	setWorkspaceResolutionHeaders(response)
	if request == nil || request.Method != http.MethodPost || request.URL.Path != RepositoryResolutionPath || request.URL.RawQuery != "" ||
		request.URL.RawPath != "" || request.ContentLength < 0 || request.ContentLength > workspaceResolutionLimit ||
		len(request.TransferEncoding) != 0 || hasWorkspaceResolutionBrowserOrIdentityHeaders(request) {
		writeWorkspaceResolutionError(response, http.StatusBadRequest, "invalid_request")
		return
	}
	if values := request.Header.Values("Content-Type"); len(values) != 1 || strings.ToLower(strings.TrimSpace(values[0])) != "application/json" {
		writeWorkspaceResolutionError(response, http.StatusBadRequest, "invalid_request")
		return
	}
	if values := request.Header.Values("Accept"); len(values) != 1 || strings.ToLower(strings.TrimSpace(values[0])) != "application/json" {
		writeWorkspaceResolutionError(response, http.StatusBadRequest, "invalid_request")
		return
	}
	authorization := request.Header.Values("Authorization")
	token, ok := identityhttp.BearerToken(request)
	if len(authorization) != 1 || strings.Contains(authorization[0], ",") || !ok {
		response.Header().Set("WWW-Authenticate", "Bearer")
		writeWorkspaceResolutionError(response, http.StatusUnauthorized, "unauthorized")
		return
	}
	now := handler.now().UTC()
	principal, err := handler.verifier.Verify(token, workspaceResolutionAudience, repositoryResolutionGrant, now)
	_, callerAllowed := repositoryResolutionCallers[principal.ApplicationKey]
	if err != nil || !callerAllowed || principal.Assurance != serviceidentity.WorkloadKeyAssurance ||
		principal.Subject != "service:"+principal.ApplicationKey || principal.Audience != workspaceResolutionAudience ||
		principal.TenantID == "" || principal.AuthorizationRevision == "" || len(principal.Grants) != 1 ||
		principal.Grants[0] != repositoryResolutionGrant || principal.ExpiresAt.After(now.Add(maximumServiceTokenLifetime)) {
		writeWorkspaceResolutionError(response, http.StatusForbidden, "forbidden")
		return
	}
	var input repositoryResolutionRequest
	if decodeWorkspaceResolutionRequest(response, request, &input) != nil {
		writeWorkspaceResolutionError(response, http.StatusBadRequest, "invalid_request")
		return
	}
	requestValue := handlers.RepositoryResolutionRequest{
		TenantID: principal.TenantID, UserID: strings.TrimSpace(input.UserID), RuntimeID: domain.RuntimeID(strings.TrimSpace(input.RuntimeID)),
		WorkspaceID: domain.WorkspaceID(strings.TrimSpace(input.WorkspaceID)), RepositoryBindingID: strings.TrimSpace(input.RepositoryBindingID),
		BindingRevision: strings.TrimSpace(input.BindingRevision), Operation: handlers.RepositoryOperation(strings.TrimSpace(input.Operation)),
	}
	resolved, err := handlers.ResolveRepository(request.Context(), handler.resolver, requestValue)
	if err != nil {
		writeWorkspaceResolutionError(response, http.StatusForbidden, "repository_unavailable")
		return
	}
	writeWorkspaceResolutionJSON(response, http.StatusOK, repositoryResolutionResponse{
		TenantID: resolved.Request.TenantID, UserID: resolved.Request.UserID, RuntimeID: string(resolved.Request.RuntimeID),
		WorkspaceID: string(resolved.Request.WorkspaceID), RepositoryBindingID: resolved.Binding.RepositoryBindingID,
		BindingRevision: resolved.Binding.Revision, Access: string(resolved.Binding.Access), Provider: string(resolved.Connection.Provider),
		UpstreamOrigin: resolved.Connection.UpstreamOrigin, RepositoryPath: resolved.Binding.RepositoryPath,
		ConnectionID: resolved.Connection.ConnectionID, ConnectionRevision: resolved.Connection.Revision,
		CredentialSecretID: resolved.Connection.CredentialSecretID, CredentialGrantID: resolved.Connection.CredentialGrantID,
	})
}
