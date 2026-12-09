package runtimecontrol

import (
	"strings"
	"testing"

	ormdialect "github.com/domainry/domainry-orm/dialect"
	ormmysql "github.com/domainry/domainry-orm/mysql"
	ormpostgres "github.com/domainry/domainry-orm/postgres"
	ormsqlite "github.com/domainry/domainry-orm/sqlite"
)

func TestBaselineSchemaBuildsForEverySupportedDialect(t *testing.T) {
	tests := []struct {
		name, driver, schema string
		profile              interface {
			Name() ormdialect.Name
		}
	}{
		{name: "sqlite", driver: "sqlite", profile: ormsqlite.NewProfile()},
		{name: "postgres", driver: "postgres", schema: "control", profile: ormpostgres.NewProfile()},
		{name: "mysql", driver: "mysql", profile: ormmysql.NewProfile()},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			renderer, err := ormdialect.ParseRenderer(test.driver, test.schema, "")
			if err != nil {
				t.Fatal(err)
			}
			var repository *SQLRepository
			switch test.name {
			case "sqlite":
				repository = &SQLRepository{profile: ormsqlite.NewProfile(), renderer: renderer}
			case "postgres":
				repository = &SQLRepository{profile: ormpostgres.NewProfile(), renderer: renderer}
			default:
				repository = &SQLRepository{profile: ormmysql.NewProfile(), renderer: renderer}
			}
			statements, err := repository.baselineStatements()
			if err != nil {
				t.Fatal(err)
			}
			joined := strings.ToLower(strings.Join(statements, "\n"))
			for _, required := range []string{ownerTable, runtimeTable, workspaceTable, commandTable, launchReceiptTable, kubernetesReceiptTable, snapshotTable, artifactUploadTable, "tenant_id", "owner_key", "node_snapshot_id", "token_digest", "fencing_revision", "security_profile_revision", "network_policy_revision", "workload_id", "volume_id", "network_id", "pod_uid", "persistent_volume_claim_uid", "service_uid", "network_policy_uid", "launched_at_ms"} {
				if !strings.Contains(joined, required) {
					t.Fatalf("schema does not contain %q", required)
				}
			}
			for _, forbidden := range []string{"secret_value", "bearer_token", "access_token", "prompt", "source_code", "host_path", "docker_socket", "privileged"} {
				if strings.Contains(joined, forbidden) {
					t.Fatalf("schema contains forbidden column %q", forbidden)
				}
			}
		})
	}
}
