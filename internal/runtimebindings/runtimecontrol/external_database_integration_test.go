package runtimecontrol

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/domainry/praxis-control/internal/composition/databasehost"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
)

func TestExternalDatabaseRuntimeControlContract(t *testing.T) {
	tests := []struct {
		name      string
		driver    string
		dsnEnv    string
		schemaEnv string
	}{
		{name: "postgres", driver: "postgres", dsnEnv: "PRAXIS_CONTROL_TEST_POSTGRES_DSN", schemaEnv: "PRAXIS_CONTROL_TEST_POSTGRES_SCHEMA"},
		{name: "mysql", driver: "mysql", dsnEnv: "PRAXIS_CONTROL_TEST_MYSQL_DSN"},
		{name: "tidb", driver: "tidb", dsnEnv: "PRAXIS_CONTROL_TEST_TIDB_DSN"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dsn := strings.TrimSpace(os.Getenv(test.dsnEnv))
			if dsn == "" {
				t.Skipf("%s is not configured", test.dsnEnv)
			}
			host, err := databasehost.Open(t.Context(), databasehost.Config{
				Driver: test.driver,
				DSN:    dsn,
				Schema: strings.TrimSpace(os.Getenv(test.schemaEnv)),
			})
			if err != nil {
				t.Fatal(err)
			}
			defer host.Close()
			migrations, err := databasehost.NewMigrationCoordinator(host)
			if err != nil {
				t.Fatal(err)
			}
			repository, err := NewSQLRepository(host.Database(), host.Profile(), host.Renderer())
			if err != nil {
				t.Fatal(err)
			}
			if err := repository.Prepare(t.Context(), migrations); err != nil {
				t.Fatal(err)
			}
			if err := repository.Prepare(t.Context(), migrations); err != nil {
				t.Fatalf("migration replay failed: %v", err)
			}
			exerciseExternalDatabaseContract(t, repository, test.driver)
		})
	}
}

func exerciseExternalDatabaseContract(t *testing.T, repository *SQLRepository, driver string) {
	t.Helper()
	suffix := fmt.Sprintf("%s-%d", driver, time.Now().UTC().UnixNano())
	tenantA := "tenant-a-" + suffix
	tenantB := "tenant-b-" + suffix
	ownerA := domain.Owner{TenantID: tenantA, UserID: "user-a-" + suffix, ExecutionProfile: "standard"}
	ownerB := domain.Owner{TenantID: tenantB, UserID: "user-b-" + suffix, ExecutionProfile: "standard"}
	reservedA, err := repository.Reserve(t.Context(), ownerA, integrationSpec(tenantA, "runtime-a-"+suffix, "owner-a-"+suffix))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Reserve(t.Context(), ownerB, integrationSpec(tenantB, "runtime-b-"+suffix, "owner-b-"+suffix)); err != nil {
		t.Fatal(err)
	}
	workspace, err := domain.NewWorkspace(tenantA, domain.WorkspaceID("workspace-a-"+suffix), reservedA.OwnerKey, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.CreateWorkspace(t.Context(), workspace); err != nil {
		t.Fatal(err)
	}
	page, err := repository.ListRuntimeManagement(t.Context(), handlers.RuntimeManagementQuery{
		TenantID: tenantA,
		Page:     handlers.ManagementPage{Number: 1, Size: 10},
		Sort:     handlers.ManagementSort{Field: "created_at", Direction: "asc"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].RuntimeID != reservedA.RuntimeID {
		t.Fatalf("tenant runtime projection escaped scope: %+v", page)
	}
	other, err := repository.ListWorkspaceManagement(t.Context(), handlers.WorkspaceManagementQuery{
		TenantID:  tenantB,
		RuntimeID: reservedA.RuntimeID,
		Page:      handlers.ManagementPage{Number: 1, Size: 10},
		Sort:      handlers.ManagementSort{Field: "created_at", Direction: "asc"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if other.Total != 0 || len(other.Items) != 0 {
		t.Fatalf("cross-tenant runtime filter returned data: %+v", other)
	}
}
