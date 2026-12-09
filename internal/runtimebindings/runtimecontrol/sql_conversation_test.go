package runtimecontrol

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConversationRuntimeResolutionIsBoundToTenantUserWorkspaceAndReadyState(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("sql_conversation.go"))
	if err != nil {
		t.Fatal(err)
	}
	source := string(content)
	for _, required := range []string{
		`QualifiedColumn("w", "tenant_id")`,
		`QualifiedColumn("w", "workspace_id")`,
		`QualifiedColumn("w", "state")`,
		`QualifiedColumn("o", "user_id")`,
		`QualifiedColumn("r", "state")`,
		`Limit(2)`,
	} {
		if !strings.Contains(source, required) {
			t.Fatalf("conversation Runtime resolution lost required boundary %q", required)
		}
	}
}
