package runtimecontrol

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	identitysdk "github.com/domainry/domainry-identity-sdk"
	identityhttp "github.com/domainry/domainry-identity-sdk/httpmiddleware"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v7"
)

const (
	CodeBasePath              = "/api/code/v1"
	PermissionWorkspaceRead   = "code.workspaces.read"
	PermissionWorkspaceManage = "code.workspaces.manage"
	maximumWorkspaceBodyBytes = 64 << 10
)

type workspaceApplication interface {
	Configuration() protocol.ControlConfiguration
	Nodes(context.Context) (protocol.NodeList, error)
	Execute(context.Context, string, string, protocol.WorkspaceCommand, time.Time) (protocol.WorkspaceCommandResult, error)
}

type workspaceHandler struct {
	mux            *http.ServeMux
	authentication *identityhttp.Middleware
	application    workspaceApplication
	allowedOrigins map[string]struct{}
	development    bool
	clock          Clock
}

func NewWorkspaceHandler(config Config, authenticator identitysdk.PrincipalAuthenticator, application workspaceApplication) (http.Handler, error) {
	if authenticator == nil || application == nil {
		return nil, errors.New("Workspace HTTP dependencies are required")
	}
	origins, err := parseAllowedOrigins(config.AllowedOrigins, config.Development)
	if err != nil {
		return nil, err
	}
	authentication, err := identityhttp.New(authenticator)
	if err != nil {
		return nil, err
	}
	clock := config.Clock
	if clock == nil {
		clock = systemClock{}
	}
	handler := &workspaceHandler{
		mux: http.NewServeMux(), authentication: authentication, application: application,
		allowedOrigins: origins, development: config.Development, clock: clock,
	}
	handler.register(http.MethodGet+" "+CodeBasePath+"/config", PermissionWorkspaceRead, http.HandlerFunc(handler.configuration))
	handler.register(http.MethodGet+" "+CodeBasePath+"/nodes", PermissionWorkspaceRead, http.HandlerFunc(handler.nodes))
	handler.register(http.MethodPost+" "+CodeBasePath+"/workspaces/command", "", http.HandlerFunc(handler.command))
	handler.mux.HandleFunc("/", func(response http.ResponseWriter, _ *http.Request) {
		writeError(response, http.StatusNotFound, "not_found")
	})
	return handler, nil
}

func (handler *workspaceHandler) register(pattern, permission string, endpoint http.Handler) {
	if permission != "" {
		endpoint = handler.requirePermission(permission, endpoint)
	}
	endpoint = handler.authentication.RequirePasswordChanged(endpoint)
	endpoint = handler.authentication.Authenticate(endpoint)
	endpoint = enforceWorkspaceRequestShape(endpoint)
	handler.mux.Handle(pattern, endpoint)
}

func (handler *workspaceHandler) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	setSecurityHeaders(response.Header())
	if request.Method == http.MethodOptions {
		handler.preflight(response, request)
		return
	}
	if !handler.allowOrigin(response, request) {
		return
	}
	handler.mux.ServeHTTP(response, request)
}

func (handler *workspaceHandler) configuration(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, handler.application.Configuration())
}

func (handler *workspaceHandler) nodes(response http.ResponseWriter, request *http.Request) {
	result, err := handler.application.Nodes(request.Context())
	if err != nil {
		writeError(response, http.StatusServiceUnavailable, "control_unavailable")
		return
	}
	writeJSON(response, http.StatusOK, result)
}

func (handler *workspaceHandler) command(response http.ResponseWriter, request *http.Request) {
	principal, ok := identitysdk.PrincipalFromContext(request.Context())
	if !ok || principal.Workload != nil || (domain.Owner{TenantID: principal.TenantID, UserID: principal.UserID, ExecutionProfile: "validation"}).Validate() != nil {
		writeError(response, http.StatusForbidden, "forbidden")
		return
	}
	content, err := io.ReadAll(io.LimitReader(request.Body, maximumWorkspaceBodyBytes+1))
	defer clear(content)
	if err != nil || len(content) == 0 || len(content) > maximumWorkspaceBodyBytes || int64(len(content)) != request.ContentLength {
		writeError(response, http.StatusBadRequest, "invalid_request")
		return
	}
	var command protocol.WorkspaceCommand
	if protocol.DecodeStrict(content, &command) != nil {
		writeError(response, http.StatusBadRequest, "invalid_request")
		return
	}
	commandID, mutating, valid := workspaceCommandIdentity(command)
	idempotencyKeys := request.Header.Values("Idempotency-Key")
	if !valid || mutating && (len(idempotencyKeys) != 1 || strings.TrimSpace(idempotencyKeys[0]) != commandID) || !mutating && len(idempotencyKeys) != 0 {
		writeError(response, http.StatusBadRequest, "invalid_request")
		return
	}
	permission := PermissionWorkspaceRead
	if command.Command() != "get" && command.Command() != "list" {
		permission = PermissionWorkspaceManage
	}
	if !principal.HasPermission(permission) {
		writeError(response, http.StatusForbidden, "forbidden")
		return
	}
	result, err := handler.application.Execute(request.Context(), principal.TenantID, principal.UserID, command, handler.clock.Now().UTC())
	if err != nil {
		writeWorkspaceApplicationError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, result)
}

func workspaceCommandIdentity(command protocol.WorkspaceCommand) (string, bool, bool) {
	switch command.Command() {
	case "create":
		value, ok := command.Params().(protocol.CreateWorkspaceCommand)
		return string(value.CommandID), true, ok
	case "start", "stop", "sleep", "resume":
		value, ok := command.Params().(protocol.WorkspaceIdentityCommand)
		return string(value.CommandID), true, ok
	case "delete":
		value, ok := command.Params().(protocol.DeleteWorkspaceCommand)
		return string(value.CommandID), true, ok
	case "get", "list":
		return "", false, true
	default:
		return "", false, false
	}
}

func (handler *workspaceHandler) requirePermission(permission string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		principal, ok := identitysdk.PrincipalFromContext(request.Context())
		if !ok || principal.Workload != nil || !principal.HasPermission(permission) {
			writeError(response, http.StatusForbidden, "forbidden")
			return
		}
		next.ServeHTTP(response, request)
	})
}

func enforceWorkspaceRequestShape(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL == nil || request.URL.RawQuery != "" || request.URL.Fragment != "" || !uniqueBearer(request) || len(request.Header.Values("Cookie")) != 0 ||
			len(request.TransferEncoding) != 0 || len(request.Header.Values("Content-Encoding")) != 0 {
			writeError(response, http.StatusBadRequest, "invalid_request")
			return
		}
		for _, header := range []string{"X-Tenant-ID", "X-Domainry-Tenant-ID", "X-Praxis-Tenant-ID", "X-User-ID", "X-Domainry-User-ID", "X-Principal-ID", "DPoP"} {
			if len(request.Header.Values(header)) != 0 {
				writeError(response, http.StatusBadRequest, "invalid_request")
				return
			}
		}
		if request.Method == http.MethodGet {
			if request.ContentLength > 0 || len(request.Header.Values("Content-Type")) != 0 {
				writeError(response, http.StatusBadRequest, "invalid_request")
				return
			}
		} else if request.Method == http.MethodPost {
			if request.ContentLength <= 0 || request.ContentLength > maximumWorkspaceBodyBytes || len(request.Header.Values("Content-Type")) != 1 ||
				!strings.EqualFold(strings.TrimSpace(request.Header.Get("Content-Type")), "application/json") || len(request.Header.Values("Idempotency-Key")) > 1 {
				writeError(response, http.StatusBadRequest, "invalid_request")
				return
			}
		}
		next.ServeHTTP(response, request)
	})
}

func (handler *workspaceHandler) allowOrigin(response http.ResponseWriter, request *http.Request) bool {
	values := request.Header.Values("Origin")
	if len(values) == 0 {
		return true
	}
	if len(values) != 1 {
		writeError(response, http.StatusForbidden, "forbidden")
		return false
	}
	origin, err := canonicalOrigin(values[0], handler.development)
	if err != nil {
		writeError(response, http.StatusForbidden, "forbidden")
		return false
	}
	if _, allowed := handler.allowedOrigins[origin]; !allowed {
		writeError(response, http.StatusForbidden, "forbidden")
		return false
	}
	response.Header().Set("Access-Control-Allow-Origin", origin)
	appendVary(response.Header(), "Origin")
	return true
}

func (handler *workspaceHandler) preflight(response http.ResponseWriter, request *http.Request) {
	method := strings.ToUpper(strings.TrimSpace(request.Header.Get("Access-Control-Request-Method")))
	if method != http.MethodGet && method != http.MethodPost {
		writeError(response, http.StatusForbidden, "forbidden")
		return
	}
	if !handler.allowOrigin(response, request) {
		return
	}
	headers, ok := workspacePreflightHeaders(request.Header.Values("Access-Control-Request-Headers"), method)
	if !ok {
		writeError(response, http.StatusForbidden, "forbidden")
		return
	}
	response.Header().Set("Access-Control-Allow-Methods", method)
	if len(headers) != 0 {
		response.Header().Set("Access-Control-Allow-Headers", strings.Join(headers, ", "))
	}
	response.Header().Set("Access-Control-Max-Age", "600")
	appendVary(response.Header(), "Access-Control-Request-Method")
	appendVary(response.Header(), "Access-Control-Request-Headers")
	response.WriteHeader(http.StatusNoContent)
}

func workspacePreflightHeaders(values []string, method string) ([]string, bool) {
	allowed := map[string]string{"authorization": "Authorization"}
	if method == http.MethodPost {
		allowed["content-type"] = "Content-Type"
		allowed["idempotency-key"] = "Idempotency-Key"
	}
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		for _, entry := range strings.Split(value, ",") {
			entry = strings.ToLower(strings.TrimSpace(entry))
			canonical, found := allowed[entry]
			if !found || entry == "" {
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

func writeWorkspaceApplicationError(response http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalid):
		writeError(response, http.StatusBadRequest, "invalid_request")
	case errors.Is(err, domain.ErrNotFound):
		writeError(response, http.StatusNotFound, "workspace_not_found")
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrIdempotencyConflict):
		writeError(response, http.StatusConflict, "workspace_conflict")
	default:
		writeError(response, http.StatusServiceUnavailable, "control_unavailable")
	}
}
