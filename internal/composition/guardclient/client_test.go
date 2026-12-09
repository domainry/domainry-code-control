package guardclient

import (
	"fmt"
	"strings"
	"testing"
)

func TestProductionGuardEndpointRequiresHTTPSAndRejectsMetadata(t *testing.T) {
	for _, endpoint := range []string{
		"http://guard.internal:31930", "http://169.254.169.254:31930", "https://user:password@guard.example.com", "https://guard.example.com/path",
	} {
		if _, _, err := validateEndpoint(endpoint, false, ""); err == nil {
			t.Fatalf("unsafe Guard endpoint accepted: %s", endpoint)
		}
	}
	if _, _, err := validateEndpoint("https://guard.example.com", false, ""); err != nil {
		t.Fatal(err)
	}
}

func TestEvaluateResponseFormattingRedactsAdmissionToken(t *testing.T) {
	response := EvaluateResponse{DecisionID: "decision-a", Verdict: "allow", AdmissionToken: "signed-secret-artifact"}
	formatted := fmt.Sprintf("%v %#v", response, response)
	if strings.Contains(formatted, response.AdmissionToken) || !strings.Contains(formatted, "[redacted]") {
		t.Fatalf("Admission token leaked: %s", formatted)
	}
}
