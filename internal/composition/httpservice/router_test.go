package httpservice

import (
	"net/http"
	"net/http/httptest"
	"testing"

	conversationhttp "github.com/domainry/praxis-control/internal/httpapi/conversation"
	"github.com/domainry/praxis-control/internal/httpapi/frontendmodule"
	runtimehttp "github.com/domainry/praxis-control/internal/httpapi/runtimecontrol"
)

func TestRouterPublishesManagementAndFrontendOnOneHandler(t *testing.T) {
	frontend, err := frontendmodule.NewRoutes()
	if err != nil {
		t.Fatal(err)
	}
	management := http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path != runtimehttp.ManagementBasePath+"/runtimes" {
			t.Fatalf("path=%q", request.URL.Path)
		}
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write([]byte(`{"items":[]}`))
	})
	nodes := http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.WriteHeader(http.StatusOK)
	})
	conversations := http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.WriteHeader(http.StatusAccepted)
	})
	router, err := NewRouter(management, nodes, conversations, frontend, http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{
		"management":   runtimehttp.ManagementBasePath + "/runtimes",
		"nodes":        runtimehttp.NodeBasePath + "/heartbeat",
		"conversation": conversationhttp.BasePath + "/workspaces/workspace-a/sessions/session-a/runs",
		"descriptor":   frontendmodule.ModuleBasePath + "/module.json",
		"asset":        frontendmodule.ModuleBasePath + "/praxis-control-module.v0.1.0.js",
	} {
		t.Run(name, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
			expected := http.StatusOK
			if name == "conversation" {
				expected = http.StatusAccepted
			}
			if response.Code != expected {
				t.Fatalf("status=%d body=%q", response.Code, response.Body.String())
			}
		})
	}
	unknown := httptest.NewRecorder()
	router.ServeHTTP(unknown, httptest.NewRequest(http.MethodGet, "/internal", nil))
	if unknown.Code != http.StatusNotFound || unknown.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("status=%d headers=%v", unknown.Code, unknown.Header())
	}
}
