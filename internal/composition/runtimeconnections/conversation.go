package runtimeconnections

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v8"
)

const (
	maximumRuntimeResponseBytes = 256 << 10
	maximumRuntimeRequestBytes  = 2 << 20
)

var (
	ErrConversationRevisionConflict = errors.New("conversation revision changed")
	ErrRuntimeRequestRejected       = handlers.ErrWorkspaceRuntimeRejected
)

func (registry *Registry) ExecuteWorkspaceCommand(
	ctx context.Context,
	now time.Time,
	tenantID string,
	runtimeID string,
	command protocol.RuntimeWorkspaceCommand,
	expectedCommandID protocol.CommandID,
	expectedWorkspaceID protocol.WorkspaceID,
) (protocol.RuntimeWorkspaceCommandResult, error) {
	if expectedCommandID == "" || expectedWorkspaceID == "" {
		return protocol.RuntimeWorkspaceCommandResult{}, ErrRuntimeRequestRejected
	}
	connection, err := registry.ResolveVerified(ctx, now, tenantID, runtimeID)
	if err != nil {
		return protocol.RuntimeWorkspaceCommandResult{}, err
	}
	var output protocol.RuntimeWorkspaceCommandResult
	if _, err := registry.runtimeRequest(ctx, connection, http.MethodPost, "/praxis/v1/workspaces/command", command, http.StatusOK, &output); err != nil {
		return protocol.RuntimeWorkspaceCommandResult{}, err
	}
	if output.CommandID != expectedCommandID || output.Workspace.WorkspaceID != expectedWorkspaceID {
		registry.invalidate(connection)
		return protocol.RuntimeWorkspaceCommandResult{}, ErrRuntimeConnectionUnavailable
	}
	return output, nil
}

func (registry *Registry) RuntimeActivity(
	ctx context.Context,
	now time.Time,
	tenantID string,
	runtimeID string,
) (protocol.WorkspaceActivity, error) {
	return registry.runtimeActivityRequest(ctx, now, tenantID, runtimeID, http.MethodGet, "/praxis/v1/activity")
}

func (registry *Registry) QuiesceRuntime(
	ctx context.Context,
	now time.Time,
	tenantID string,
	runtimeID string,
) (protocol.WorkspaceActivity, error) {
	return registry.runtimeActivityRequest(ctx, now, tenantID, runtimeID, http.MethodPost, "/praxis/v1/activity/quiesce")
}

func (registry *Registry) ResumeRuntime(
	ctx context.Context,
	now time.Time,
	tenantID string,
	runtimeID string,
) (protocol.WorkspaceActivity, error) {
	return registry.runtimeActivityRequest(ctx, now, tenantID, runtimeID, http.MethodPost, "/praxis/v1/activity/resume")
}

func (registry *Registry) runtimeActivityRequest(
	ctx context.Context,
	now time.Time,
	tenantID string,
	runtimeID string,
	method string,
	path string,
) (protocol.WorkspaceActivity, error) {
	connection, err := registry.ResolveVerified(ctx, now, tenantID, runtimeID)
	if err != nil {
		return protocol.WorkspaceActivity{}, err
	}
	var activity protocol.WorkspaceActivity
	if _, err := registry.runtimeRequest(ctx, connection, method, path, nil, http.StatusOK, &activity); err != nil {
		return protocol.WorkspaceActivity{}, err
	}
	lastActivityAt := time.UnixMilli(int64(activity.LastActivityAt)).UTC()
	if int64(activity.LastActivityAt) <= 0 || lastActivityAt.After(now.UTC().Add(5*time.Minute)) ||
		activity.ActiveRuns > 0 && activity.SafeCheckpoint != nil {
		registry.invalidate(connection)
		return protocol.WorkspaceActivity{}, ErrRuntimeConnectionUnavailable
	}
	if activity.SafeCheckpoint != nil {
		createdAt := time.UnixMilli(int64(activity.SafeCheckpoint.CreatedAt)).UTC()
		if activity.SafeCheckpoint.CheckpointID == "" || len(activity.SafeCheckpoint.CheckpointID) > 512 ||
			strings.ContainsAny(activity.SafeCheckpoint.CheckpointID, "\x00\r\n\t ") || int64(activity.SafeCheckpoint.CreatedAt) <= 0 ||
			createdAt.After(now.UTC().Add(5*time.Minute)) {
			registry.invalidate(connection)
			return protocol.WorkspaceActivity{}, ErrRuntimeConnectionUnavailable
		}
	}
	return activity, nil
}

func (registry *Registry) ConversationRevision(
	ctx context.Context,
	now time.Time,
	tenantID string,
	runtimeID string,
	workspaceID string,
	sessionID string,
) (protocol.ConversationRevision, error) {
	connection, err := registry.ResolveVerified(ctx, now, tenantID, runtimeID)
	if err != nil {
		return protocol.ConversationRevision{}, err
	}
	path := conversationPath(workspaceID, sessionID) + "/revision"
	var output protocol.ConversationRevision
	if _, err := registry.runtimeRequest(ctx, connection, http.MethodGet, path, nil, http.StatusOK, &output); err != nil {
		return protocol.ConversationRevision{}, err
	}
	if string(output.WorkspaceID) != workspaceID || string(output.SessionID) != sessionID {
		registry.invalidate(connection)
		return protocol.ConversationRevision{}, ErrRuntimeConnectionUnavailable
	}
	return output, nil
}

func (registry *Registry) SubmitConversationPrompt(
	ctx context.Context,
	now time.Time,
	tenantID string,
	runtimeID string,
	workspaceID string,
	sessionID string,
	input protocol.SubmitConversationPromptRequest,
) (protocol.ConversationRunAccepted, error) {
	connection, err := registry.ResolveVerified(ctx, now, tenantID, runtimeID)
	if err != nil {
		return protocol.ConversationRunAccepted{}, err
	}
	var output protocol.ConversationRunAccepted
	if _, err := registry.runtimeRequest(ctx, connection, http.MethodPost, conversationPath(workspaceID, sessionID)+"/runs", input, http.StatusAccepted, &output); err != nil {
		return protocol.ConversationRunAccepted{}, err
	}
	if string(output.WorkspaceID) != workspaceID || string(output.SessionID) != sessionID || output.MessageID != input.MessageID {
		registry.invalidate(connection)
		return protocol.ConversationRunAccepted{}, ErrRuntimeConnectionUnavailable
	}
	return output, nil
}

func (registry *Registry) SteerConversationRun(
	ctx context.Context,
	now time.Time,
	tenantID string,
	runtimeID string,
	workspaceID string,
	sessionID string,
	runID string,
	input protocol.SteerConversationRunRequest,
) (protocol.ConversationRunAccepted, error) {
	connection, err := registry.ResolveVerified(ctx, now, tenantID, runtimeID)
	if err != nil {
		return protocol.ConversationRunAccepted{}, err
	}
	path := conversationPath(workspaceID, sessionID) + "/runs/" + url.PathEscape(runID) + "/steer"
	var output protocol.ConversationRunAccepted
	if _, err := registry.runtimeRequest(ctx, connection, http.MethodPost, path, input, http.StatusAccepted, &output); err != nil {
		return protocol.ConversationRunAccepted{}, err
	}
	if string(output.WorkspaceID) != workspaceID || string(output.SessionID) != sessionID || string(output.RunID) != runID || output.MessageID != input.MessageID {
		registry.invalidate(connection)
		return protocol.ConversationRunAccepted{}, ErrRuntimeConnectionUnavailable
	}
	return output, nil
}

func conversationPath(workspaceID, sessionID string) string {
	return "/praxis/v1/workspaces/" + url.PathEscape(workspaceID) + "/sessions/" + url.PathEscape(sessionID)
}

func (registry *Registry) runtimeRequest(
	ctx context.Context,
	connection Connection,
	method string,
	path string,
	input any,
	expectedStatus int,
	output any,
) (int, error) {
	if ctx == nil || registry == nil || registry.policy == nil || path == "" || !strings.HasPrefix(path, "/praxis/v1/") {
		return 0, ErrRuntimeConnectionUnavailable
	}
	endpoint, err := registry.validateEndpoint(connection)
	if err != nil {
		registry.invalidate(connection)
		return 0, ErrRuntimeConnectionUnavailable
	}
	var body []byte
	if input != nil {
		body, err = json.Marshal(input)
		if err != nil || len(body) == 0 || len(body) > maximumRuntimeRequestBytes {
			clear(body)
			return 0, ErrRuntimeRequestRejected
		}
		defer clear(body)
	}
	endpoint.Path = path
	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return 0, ErrRuntimeConnectionUnavailable
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("X-Secret-Key", connection.AccessToken)
	if input != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := runtimeHTTPClient().Do(request)
	if err != nil {
		return 0, ErrRuntimeConnectionUnavailable
	}
	defer response.Body.Close()
	content, err := io.ReadAll(io.LimitReader(response.Body, maximumRuntimeResponseBytes+1))
	if err != nil || len(content) > maximumRuntimeResponseBytes || response.Header.Get("Content-Encoding") != "" {
		clear(content)
		return response.StatusCode, ErrRuntimeConnectionUnavailable
	}
	defer clear(content)
	mediaType, parameters, mediaErr := mime.ParseMediaType(strings.TrimSpace(response.Header.Get("Content-Type")))
	if mediaErr != nil || mediaType != "application/json" || len(parameters) != 0 || len(content) == 0 {
		return response.StatusCode, ErrRuntimeConnectionUnavailable
	}
	if response.StatusCode != expectedStatus {
		var runtimeError protocol.RuntimeErrorResponse
		if protocol.DecodeStrict(content, &runtimeError) != nil {
			return response.StatusCode, ErrRuntimeConnectionUnavailable
		}
		if response.StatusCode == http.StatusConflict && runtimeError.Code == protocol.RuntimeErrorConversationRevisionConflict && runtimeError.Retryable {
			return response.StatusCode, ErrConversationRevisionConflict
		}
		if response.StatusCode >= 400 && response.StatusCode < 500 {
			return response.StatusCode, ErrRuntimeRequestRejected
		}
		return response.StatusCode, ErrRuntimeConnectionUnavailable
	}
	if protocol.DecodeStrict(content, output) != nil {
		return response.StatusCode, ErrRuntimeConnectionUnavailable
	}
	return response.StatusCode, nil
}
