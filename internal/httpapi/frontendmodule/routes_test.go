package frontendmodule

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmbeddedDistributionHasExactContractAndSecurityHeaders(t *testing.T) {
	handler, err := NewRoutes()
	if err != nil {
		t.Fatal(err)
	}
	manifest := httptest.NewRecorder()
	handler.ServeHTTP(manifest, httptest.NewRequest(http.MethodGet, manifestPath, nil))
	if manifest.Code != http.StatusOK || manifest.Header().Get("Cache-Control") != "no-store" ||
		manifest.Header().Get("Content-Security-Policy") == "" || manifest.Header().Get("X-Content-Type-Options") != "nosniff" ||
		manifest.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("status=%d headers=%v body=%q", manifest.Code, manifest.Header(), manifest.Body.String())
	}
	var value descriptor
	if err := json.Unmarshal(manifest.Body.Bytes(), &value); err != nil || value.ModuleKey != "praxis-control" ||
		value.ShellContractVersion != "praxis-console-shell-v1" || len(value.Routes) != 1 || len(value.Navigation) != 1 {
		t.Fatalf("descriptor=%+v err=%v", value, err)
	}
	asset := httptest.NewRecorder()
	handler.ServeHTTP(asset, httptest.NewRequest(http.MethodGet, assetPath, nil))
	if asset.Code != http.StatusOK || !strings.Contains(asset.Header().Get("Cache-Control"), "immutable") ||
		asset.Header().Get("ETag") == "" || !strings.Contains(asset.Body.String(), "mountPraxisControlResourcesModule") {
		t.Fatalf("status=%d headers=%v size=%d", asset.Code, asset.Header(), asset.Body.Len())
	}
	digest := sha256.Sum256(asset.Body.Bytes())
	if value.ContentDigestSHA256 != hex.EncodeToString(digest[:]) || value.Integrity != "sha256-"+base64.StdEncoding.EncodeToString(digest[:]) {
		t.Fatal("descriptor digest does not bind the served asset")
	}
	notModifiedRequest := httptest.NewRequest(http.MethodGet, assetPath, nil)
	notModifiedRequest.Header.Set("If-None-Match", asset.Header().Get("ETag"))
	notModified := httptest.NewRecorder()
	handler.ServeHTTP(notModified, notModifiedRequest)
	if notModified.Code != http.StatusNotModified || notModified.Body.Len() != 0 {
		t.Fatalf("status=%d size=%d", notModified.Code, notModified.Body.Len())
	}
}

func TestDistributionRejectsDescriptorTamperingAndInvalidTargets(t *testing.T) {
	manifest, err := distribution.ReadFile("assets/module.json")
	if err != nil {
		t.Fatal(err)
	}
	asset, err := distribution.ReadFile("assets/" + assetName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newRoutes(manifest, append(asset, 'x')); err == nil {
		t.Fatal("tampered asset accepted")
	}
	for name, tampered := range map[string]string{
		"capability": strings.Replace(string(manifest), "code.control_resources.read", "code.control_resources.write", 1),
		"audience":   strings.Replace(string(manifest), `"audience": "praxis-control"`, `"audience": "praxis-node"`, 1),
		"route":      strings.Replace(string(manifest), "/code/resources", "/code/other", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := newRoutes([]byte(tampered), asset); err == nil {
				t.Fatal("tampered descriptor accepted")
			}
		})
	}
	handler, err := NewRoutes()
	if err != nil {
		t.Fatal(err)
	}
	for name, request := range map[string]*http.Request{
		"query":   httptest.NewRequest(http.MethodGet, manifestPath+"?tenant=other", nil),
		"write":   httptest.NewRequest(http.MethodPost, manifestPath, nil),
		"unknown": httptest.NewRequest(http.MethodGet, ModuleBasePath+"/other.js", nil),
	} {
		t.Run(name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code < 400 {
				t.Fatalf("status=%d", response.Code)
			}
		})
	}
}
