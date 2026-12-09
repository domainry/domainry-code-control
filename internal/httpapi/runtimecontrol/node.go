package runtimecontrol

import (
	"errors"
	"io"
	"net/http"
	"strings"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

const (
	NodeBasePath                       = "/v1/nodes"
	nodeRegisterPath                   = NodeBasePath + "/register"
	nodeHeartbeatPath                  = NodeBasePath + "/heartbeat"
	maximumNodeRequestBytes      int64 = 4 << 20
	nodeHeartbeatIntervalSeconds       = uint32(10)
)

type nodeHandler struct {
	registration  *handlers.NodeEnrollmentVerifier
	capabilities  handlers.NodeCommandCapabilities
	authority     handlers.RuntimePrincipalAuthority
	connections   handlers.RuntimeConnectionPublisher
	relayCommands handlers.NodeRelayCommandSource
	commandSigner handlers.NodeCommandResponseSigner
	clock         Clock
}

func NewNodeHandler(
	registration *handlers.NodeEnrollmentVerifier,
	capabilities handlers.NodeCommandCapabilities,
	authority handlers.RuntimePrincipalAuthority,
	connections handlers.RuntimeConnectionPublisher,
	relayCommands handlers.NodeRelayCommandSource,
	commandSigner handlers.NodeCommandResponseSigner,
	clock Clock,
) (http.Handler, error) {
	if registration == nil || capabilities == nil || authority == nil || connections == nil || relayCommands == nil || commandSigner == nil {
		return nil, errors.New("Control Node dependencies are required")
	}
	if clock == nil {
		clock = systemClock{}
	}
	return &nodeHandler{registration: registration, capabilities: capabilities, authority: authority, connections: connections, relayCommands: relayCommands, commandSigner: commandSigner, clock: clock}, nil
}

func (handler *nodeHandler) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	setSecurityHeaders(response.Header())
	if !validNodeRequestShape(request) {
		writeError(response, http.StatusBadRequest, "invalid_request")
		return
	}
	switch request.URL.Path {
	case nodeRegisterPath:
		handler.register(response, request)
	case nodeHeartbeatPath:
		handler.heartbeat(response, request)
	default:
		writeError(response, http.StatusNotFound, "not_found")
	}
}

func (handler *nodeHandler) register(response http.ResponseWriter, request *http.Request) {
	var input protocol.RegisterNodeRequest
	if err := decodeNodeRequest(request, &input); err != nil {
		writeError(response, http.StatusBadRequest, "invalid_request")
		return
	}
	now := handler.clock.Now().UTC()
	if err := handler.registration.Register(request.Context(), handler.capabilities, input, now); err != nil {
		writeNodeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, protocol.RegisterNodeResponse{
		NodeID: input.NodeID, HeartbeatIntervalSeconds: nodeHeartbeatIntervalSeconds,
		AcceptedProtocolVersion: protocol.CurrentProtocolVersion(), RegisteredAt: protocol.UnixMillis(now.UnixMilli()),
	})
}

func (handler *nodeHandler) heartbeat(response http.ResponseWriter, request *http.Request) {
	var input protocol.NodeHeartbeatRequest
	if err := decodeNodeRequest(request, &input); err != nil {
		writeError(response, http.StatusBadRequest, "invalid_request")
		return
	}
	result, err := handlers.ProcessNodeHeartbeat(request.Context(), handler.capabilities, handler.authority, handler.connections, handler.relayCommands, handler.commandSigner, input, handler.clock.Now().UTC())
	if err != nil {
		writeNodeError(response, err)
		return
	}
	writeJSON(response, http.StatusOK, result)
}

func validNodeRequestShape(request *http.Request) bool {
	return request != nil && request.Method == http.MethodPost && request.URL != nil && request.URL.RawQuery == "" && request.URL.Fragment == "" &&
		request.ContentLength > 0 && request.ContentLength <= maximumNodeRequestBytes && len(request.TransferEncoding) == 0 &&
		len(request.Header.Values("Content-Type")) == 1 && strings.EqualFold(strings.TrimSpace(request.Header.Get("Content-Type")), "application/json") &&
		len(request.Header.Values("Content-Encoding")) == 0 && len(request.Header.Values("Authorization")) == 0 &&
		len(request.Header.Values("Cookie")) == 0 && len(request.Header.Values("Origin")) == 0
}

func decodeNodeRequest(request *http.Request, target any) error {
	body, err := io.ReadAll(io.LimitReader(request.Body, maximumNodeRequestBytes+1))
	defer clear(body)
	if err != nil || int64(len(body)) != request.ContentLength || int64(len(body)) > maximumNodeRequestBytes {
		return domain.ErrInvalid
	}
	return protocol.DecodeStrict(body, target)
}

func writeNodeError(response http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, handlers.ErrNodeAuthentication), errors.Is(err, handlers.ErrNodeNotFound), errors.Is(err, handlers.ErrRuntimePrincipalRejected):
		writeError(response, http.StatusUnauthorized, "node_authentication_failed")
	case errors.Is(err, domain.ErrInvalid):
		writeError(response, http.StatusBadRequest, "invalid_request")
	case errors.Is(err, domain.ErrObservationDrift):
		writeError(response, http.StatusConflict, "node_state_rejected")
	default:
		writeError(response, http.StatusServiceUnavailable, "control_unavailable")
	}
}
