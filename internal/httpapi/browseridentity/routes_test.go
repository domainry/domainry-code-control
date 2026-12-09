package browseridentity

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthorizationCallbackAcceptsOnlyExactOpaqueCodeAndState(t *testing.T) {
	valid := httptest.NewRecorder()
	authorizationCallback(valid, httptest.NewRequest(http.MethodGet, BasePath+"/callback?code=code-a&state=state-a", nil))
	if valid.Code != http.StatusNoContent || valid.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", valid.Code, valid.Body.String())
	}
	for _, target := range []string{
		BasePath + "/callback?code=code-a",
		BasePath + "/callback?code=code-a&state=state-a&next=https://evil.example",
		BasePath + "/callback?code=code-a%0d%0aAuthorization:secret&state=state-a",
	} {
		response := httptest.NewRecorder()
		authorizationCallback(response, httptest.NewRequest(http.MethodGet, target, nil))
		if response.Code != http.StatusBadRequest || response.Header().Get("Cache-Control") != "" {
			t.Fatalf("target=%q status=%d headers=%v", target, response.Code, response.Header())
		}
	}
}
