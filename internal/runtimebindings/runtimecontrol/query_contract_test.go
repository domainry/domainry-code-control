package runtimecontrol

import (
	"strings"
	"testing"
	"time"

	ormdialect "github.com/domainry/domainry-orm/dialect"
	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
)

func TestRuntimeQueriesCarryCompleteTenantAndOwnerPredicatesAcrossDialects(t *testing.T) {
	tests := []struct{ name, driver, schema string }{
		{name: "sqlite", driver: "sqlite"},
		{name: "postgres", driver: "postgres", schema: "control"},
		{name: "mysql", driver: "mysql"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			renderer, err := ormdialect.ParseRenderer(test.driver, test.schema, "")
			if err != nil {
				t.Fatal(err)
			}
			ownerSQL, ownerArgs, err := buildOwnerQuery(renderer, domain.Owner{TenantID: "tenant-a", UserID: "user-a", ExecutionProfile: "standard"})
			if err != nil {
				t.Fatal(err)
			}
			assertQueryContract(t, ownerSQL, ownerArgs, []string{"tenant_id", "user_id", "execution_profile"}, []any{"tenant-a", "user-a", "standard"})

			runtimeSQL, runtimeArgs, err := buildRuntimeByOwnerQuery(renderer, "tenant-a", "owner-a")
			if err != nil {
				t.Fatal(err)
			}
			assertQueryContract(t, runtimeSQL, runtimeArgs, []string{"tenant_id", "owner_key"}, []any{"tenant-a", "owner-a"})

			observation := integrationObservation(integrationSpec("tenant-a", "runtime-a", "owner-a"))
			updateSQL, updateArgs, err := buildObservationUpdate(renderer, observation)
			if err != nil {
				t.Fatal(err)
			}
			assertQueryContract(t, updateSQL, updateArgs,
				[]string{"tenant_id", "runtime_id", "owner_key", "driver", "image_digest", "security_profile_revision", "network_policy_revision", "fencing_revision"},
				[]any{"tenant-a", "runtime-a", "owner-a"})
		})
	}
}

func TestManagementQueriesCarryPrincipalTenantAcrossDialects(t *testing.T) {
	tests := []struct{ name, driver, schema string }{
		{name: "sqlite", driver: "sqlite"},
		{name: "postgres", driver: "postgres", schema: "control"},
		{name: "mysql", driver: "mysql"},
		{name: "tidb", driver: "mysql"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			renderer, err := ormdialect.ParseRenderer(test.driver, test.schema, "")
			if err != nil {
				t.Fatal(err)
			}
			runtimeInput := handlers.RuntimeManagementQuery{
				TenantID: "tenant-a", Page: handlers.ManagementPage{Number: 2, Size: 25},
				Sort: handlers.ManagementSort{Field: "updated_at", Direction: "desc"}, State: domain.StateReady,
			}
			runtimePredicate := runtimeManagementPredicate(runtimeInput)
			runtimeSQL, runtimeArguments, err := buildRuntimeManagementSelect(renderer, runtimeInput, runtimePredicate)
			if err != nil {
				t.Fatal(err)
			}
			assertQueryContract(t, runtimeSQL, runtimeArguments, []string{"tenant_id", "runtime_id", "user_id", "state", "limit", "offset"}, []any{"tenant-a", string(domain.StateReady)})
			if strings.Contains(strings.ToLower(runtimeSQL), "endpoint") {
				t.Fatalf("runtime management query projects internal endpoint: %s", runtimeSQL)
			}

			workspaceInput := handlers.WorkspaceManagementQuery{
				TenantID: "tenant-a", Page: handlers.ManagementPage{Number: 1, Size: 50},
				Sort: handlers.ManagementSort{Field: "user_id", Direction: "asc"}, RuntimeID: "runtime-a", UserID: "user-a",
			}
			joins := []query.Join{ownerWorkspaceJoin("w", "o"), runtimeWorkspaceJoin("w", "r")}
			workspacePredicate := workspaceManagementPredicate(workspaceInput)
			workspaceSQL, workspaceArguments, err := buildWorkspaceManagementSelect(renderer, workspaceInput, joins, workspacePredicate)
			if err != nil {
				t.Fatal(err)
			}
			assertQueryContract(t, workspaceSQL, workspaceArguments, []string{"tenant_id", "workspace_id", "runtime_id", "user_id", "limit"}, []any{"tenant-a", "runtime-a", "user-a"})
		})
	}
}

func TestManagementSecurityQueriesArePortableAcrossDialects(t *testing.T) {
	request := handlers.ManagementRateLimitRequest{
		TenantID: "tenant-a", UserID: "user-a", PolicyID: "control.runtime.list", Limit: 120, Window: time.Minute, Now: time.Now().UTC(),
	}
	event := handlers.ManagementSecurityEvent{
		EventID: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", PolicyID: request.PolicyID, Method: "GET", Reason: "rate_limited",
		TenantID: request.TenantID, UserID: request.UserID, AuthorizationRevision: "revision-a", OccurredAt: request.Now,
	}
	for _, test := range []struct{ name, driver, schema string }{
		{name: "sqlite", driver: "sqlite"}, {name: "postgres", driver: "postgres", schema: "control"},
		{name: "mysql", driver: "mysql"}, {name: "tidb", driver: "mysql"},
	} {
		t.Run(test.name, func(t *testing.T) {
			renderer, err := ormdialect.ParseRenderer(test.driver, test.schema, "")
			if err != nil {
				t.Fatal(err)
			}
			selectSQL, selectArgs, err := buildManagementRateLimitBucketSelect(renderer, request)
			if err != nil {
				t.Fatal(err)
			}
			assertQueryContract(t, selectSQL, selectArgs, []string{"tenant_id", "user_id", "endpoint_policy"}, []any{"tenant-a", "user-a", "control.runtime.list"})
			advanceSQL, advanceArgs, err := buildManagementRateLimitBucketAdvance(renderer, request, 1, request.Now, 2, request.Now)
			if err != nil {
				t.Fatal(err)
			}
			assertQueryContract(t, advanceSQL, advanceArgs, []string{"tenant_id", "user_id", "endpoint_policy", "revision"}, []any{"tenant-a", "user-a", int64(1)})
			eventSQL, eventArgs, err := buildManagementSecurityEventInsert(renderer, event)
			if err != nil {
				t.Fatal(err)
			}
			assertQueryContract(t, eventSQL, eventArgs, []string{"event_id", "tenant_id", "endpoint_policy", "reason"}, []any{event.EventID, "tenant-a", "rate_limited"})
		})
	}
}

func assertQueryContract(t *testing.T, statement string, arguments []any, requiredColumns []string, requiredArguments []any) {
	t.Helper()
	lower := strings.ToLower(statement)
	for _, column := range requiredColumns {
		if !strings.Contains(lower, column) {
			t.Fatalf("query missing %q: %s", column, statement)
		}
	}
	for _, expected := range requiredArguments {
		found := false
		for _, argument := range arguments {
			if argument == expected {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("query arguments %#v do not contain %#v", arguments, expected)
		}
	}
}
