package runtimecontrol

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	identityhttp "github.com/domainry/domainry-identity-sdk/httpmiddleware"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	"github.com/domainry/praxis-identity/serviceidentity"
)

const WorkspaceResolutionPath = "/api/control-service/v1/runtime-workspaces/resolve"

const (
	workspaceResolutionAudience = "praxis-control"
	workspaceResolutionLimit    = int64(4 << 10)
	maximumServiceTokenLifetime = 5*time.Minute + 30*time.Second
)

var workspaceResolutionCallers = map[string]struct{}{
	"praxis-llm-gateway": {},
	"praxis-secret":      {},
}

var workspaceResolutionGrant = serviceidentity.Grant{Resource: "runtime_workspace", Action: "resolve"}

type WorkspaceResolutionVerifier interface {
	Verify(string, string, serviceidentity.Grant, time.Time) (serviceidentity.Principal, error)
}

type workspaceResolutionHandler struct {
	verifier WorkspaceResolutionVerifier
	resolver handlers.ResolveConversationRuntimeCapabilities
	now      func() time.Time
}

type workspaceResolutionRequest struct {
	UserID      string `json:"user_id"`
	RuntimeID   string `json:"runtime_id"`
	WorkspaceID string `json:"workspace_id"`
}

type workspaceResolutionResponse struct {
	TenantID    string `json:"tenant_id"`
	UserID      string `json:"user_id"`
	RuntimeID   string `json:"runtime_id"`
	WorkspaceID string `json:"workspace_id"`
}

func NewWorkspaceResolutionHandler(
	verifier WorkspaceResolutionVerifier,
	resolver handlers.ResolveConversationRuntimeCapabilities,
) (http.Handler, error) {
	if verifier == nil || resolver == nil {
		return nil, errors.New("Runtime Workspace resolution dependencies are required")
	}
	return &workspaceResolutionHandler{
		verifier: verifier,
		resolver: resolver,
		now:      func() time.Time { return time.Now().UTC() },
	}, nil
}

func (handler *workspaceResolutionHandler) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	setWorkspaceResolutionHeaders(response)
	if request == nil || request.Method != http.MethodPost || request.URL.Path != WorkspaceResolutionPath ||
		request.URL.RawQuery != "" || request.URL.RawPath != "" || request.ContentLength < 0 ||
		request.ContentLength > workspaceResolutionLimit || len(request.TransferEncoding) != 0 ||
		hasWorkspaceResolutionBrowserOrIdentityHeaders(request) {
		writeWorkspaceResolutionError(response, http.StatusBadRequest, "invalid_request")
		return
	}
	contentTypes := request.Header.Values("Content-Type")
	accepts := request.Header.Values("Accept")
	if len(contentTypes) != 1 || strings.ToLower(strings.TrimSpace(contentTypes[0])) != "application/json" ||
		len(accepts) != 1 || strings.ToLower(strings.TrimSpace(accepts[0])) != "application/json" {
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
	principal, err := handler.verifier.Verify(token, workspaceResolutionAudience, workspaceResolutionGrant, now)
	_, callerAllowed := workspaceResolutionCallers[principal.ApplicationKey]
	if err != nil || !callerAllowed || principal.Assurance != serviceidentity.WorkloadKeyAssurance ||
		principal.Subject != "service:"+principal.ApplicationKey ||
		principal.Audience != workspaceResolutionAudience || principal.TenantID == "" ||
		principal.AuthorizationRevision == "" || len(principal.Grants) != 1 ||
		principal.Grants[0] != workspaceResolutionGrant || principal.ExpiresAt.After(now.Add(maximumServiceTokenLifetime)) {
		writeWorkspaceResolutionError(response, http.StatusForbidden, "forbidden")
		return
	}
	var input workspaceResolutionRequest
	if decodeWorkspaceResolutionRequest(response, request, &input) != nil ||
		!handlers.ValidScopeIdentifier(strings.TrimSpace(input.UserID)) ||
		domain.RuntimeID(strings.TrimSpace(input.RuntimeID)).Validate() != nil ||
		domain.WorkspaceID(strings.TrimSpace(input.WorkspaceID)).Validate() != nil {
		writeWorkspaceResolutionError(response, http.StatusBadRequest, "invalid_request")
		return
	}
	resolved, err := handlers.ResolveConversationRuntime(
		request.Context(), handler.resolver, principal.TenantID, strings.TrimSpace(input.UserID),
		domain.WorkspaceID(strings.TrimSpace(input.WorkspaceID)),
	)
	if err != nil || resolved.RuntimeID != domain.RuntimeID(strings.TrimSpace(input.RuntimeID)) {
		writeWorkspaceResolutionError(response, http.StatusForbidden, "workspace_unavailable")
		return
	}
	writeWorkspaceResolutionJSON(response, http.StatusOK, workspaceResolutionResponse{
		TenantID: resolved.TenantID, UserID: resolved.UserID, RuntimeID: string(resolved.RuntimeID),
		WorkspaceID: string(resolved.WorkspaceID),
	})
}

func hasWorkspaceResolutionBrowserOrIdentityHeaders(request *http.Request) bool {
	for _, name := range []string{
		"Origin", "Cookie", "Referer", "Forwarded", "X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto",
		"X-Tenant-ID", "X-Domainry-Tenant-ID", "X-Praxis-Tenant-ID", "X-User-ID", "X-Domainry-User-ID",
		"X-Principal-ID", "X-Authorization-Revision", "DPoP", "Idempotency-Key", "Content-Encoding",
	} {
		if len(request.Header.Values(name)) != 0 {
			return true
		}
	}
	return false
}

func decodeWorkspaceResolutionRequest(response http.ResponseWriter, request *http.Request, target any) error {
	request.Body = http.MaxBytesReader(response, request.Body, workspaceResolutionLimit)
	content, err := io.ReadAll(request.Body)
	if err != nil || len(content) == 0 {
		return errors.New("invalid request")
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("trailing request data")
	}
	return nil
}

func setWorkspaceResolutionHeaders(response http.ResponseWriter) {
	response.Header().Set("Cache-Control", "no-store")
	response.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	response.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	response.Header().Set("Referrer-Policy", "no-referrer")
	response.Header().Set("X-Content-Type-Options", "nosniff")
}

func writeWorkspaceResolutionJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}

func writeWorkspaceResolutionError(response http.ResponseWriter, status int, code string) {
	writeWorkspaceResolutionJSON(response, status, map[string]string{"error": code})
}
