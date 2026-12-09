package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestSplitOriginsDropsOnlyEmptyEntries(t *testing.T) {
	actual := splitOrigins(" https://console.example.com, ,http://127.0.0.1:5173 ")
	expected := []string{"https://console.example.com", "http://127.0.0.1:5173"}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("origins=%#v expected=%#v", actual, expected)
	}
}

func TestHealthHandlerUsesStableLowSensitivityResponses(t *testing.T) {
	tests := []struct {
		name   string
		check  func(context.Context) error
		status int
		body   string
	}{
		{name: "live", status: http.StatusNoContent},
		{name: "ready", check: func(context.Context) error { return nil }, status: http.StatusNoContent},
		{name: "unavailable", check: func(context.Context) error { return errors.New("sensitive database detail") }, status: http.StatusServiceUnavailable, body: "unavailable\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/ready", nil)
			healthHandler(test.check).ServeHTTP(response, request)
			if response.Code != test.status || response.Body.String() != test.body {
				t.Fatalf("status=%d body=%q", response.Code, response.Body.String())
			}
			if response.Header().Get("Cache-Control") != "no-store" || response.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Fatalf("security headers=%v", response.Header())
			}
			if test.name == "unavailable" && response.Body.String() != "unavailable\n" {
				t.Fatal("health response leaked dependency detail")
			}
		})
	}
}

func TestControlTLSIsRequiredOutsideDevelopment(t *testing.T) {
	t.Setenv("PRAXIS_CONTROL_TLS_CERT_FILE", "")
	t.Setenv("PRAXIS_CONTROL_TLS_KEY_FILE", "")
	if config, err := controlTLSConfig(true); err != nil || config != nil {
		t.Fatalf("development TLS config=%v err=%v", config, err)
	}
	if _, err := controlTLSConfig(false); err == nil {
		t.Fatal("production accepted a plaintext Control listener")
	}
	t.Setenv("PRAXIS_CONTROL_TLS_CERT_FILE", "/run/secrets/praxis-control/tls.crt")
	if _, err := controlTLSConfig(false); err == nil {
		t.Fatal("production accepted incomplete TLS material")
	}
}

func TestProductionContainerUsesOnlyGoControlEntryPoint(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("source path unavailable")
	}
	containerfilePath := filepath.Clean(filepath.Join(filepath.Dir(file), "../../deploy/Containerfile"))
	content, err := os.ReadFile(containerfilePath)
	if err != nil {
		t.Fatal(err)
	}
	value := string(content)
	for _, required := range []string{
		"go build -trimpath",
		"./cmd/praxis-control",
		`USER 10002:10002`,
		`ENTRYPOINT ["/usr/local/bin/praxis-control"]`,
	} {
		if !strings.Contains(value, required) {
			t.Errorf("production Containerfile is missing %q", required)
		}
	}
	for _, forbidden := range []string{
		"cargo build",
		"COPY src",
		"PRAXIS_CONTROL_CONTEXT",
		"DOMAINRY_CODE_CONTEXT",
		"node-enrollment",
		"relay-shared",
	} {
		if strings.Contains(value, forbidden) {
			t.Errorf("production Containerfile contains retired path %q", forbidden)
		}
	}
}
