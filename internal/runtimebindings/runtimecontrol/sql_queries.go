package runtimecontrol

import (
	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

var runtimeColumns = []string{
	"tenant_id", "runtime_id", "owner_key", "driver", "node_id", "image_reference", "image_digest", "cpu_count",
	"memory_bytes", "volume_bytes", "pid_limit", "idle_timeout_ms", "read_only_root_fs", "security_profile_revision",
	"network_policy_revision", "fencing_revision", "state", "endpoint", "observed_at_ms", "created_at_ms", "updated_at_ms",
}

func buildOwnerQuery(renderer query.Renderer, owner domain.Owner) (string, []any, error) {
	return query.NewSelectBuilder(renderer, ownerTable).Columns("owner_key").Where(query.And(
		query.Equal("tenant_id", owner.TenantID), query.Equal("user_id", owner.UserID), query.Equal("execution_profile", owner.ExecutionProfile),
	)).Build()
}

func buildRuntimeByOwnerQuery(renderer query.Renderer, tenantID string, ownerKey domain.OwnerKey) (string, []any, error) {
	return query.NewSelectBuilder(renderer, runtimeTable).Columns(runtimeColumns...).Where(query.And(
		query.Equal("tenant_id", tenantID), query.Equal("owner_key", string(ownerKey)),
	)).Build()
}

func buildObservationUpdate(renderer query.Renderer, value domain.Observation) (string, []any, error) {
	return query.NewUpdateBuilder(renderer, runtimeTable).
		Set("state", string(value.State)).Set("endpoint", value.Endpoint).Set("observed_at_ms", value.ObservedAt.UTC().UnixMilli()).Set("updated_at_ms", value.ObservedAt.UTC().UnixMilli()).
		Where(query.And(
			query.Equal("tenant_id", value.TenantID), query.Equal("runtime_id", string(value.RuntimeID)), query.Equal("owner_key", string(value.OwnerKey)),
			query.Equal("driver", string(value.Driver)), query.Equal("node_id", string(value.NodeID)), query.Equal("image_digest", value.ImageDigest),
			query.Equal("security_profile_revision", value.SecurityProfileRevision), query.Equal("network_policy_revision", value.NetworkPolicyRevision),
			query.Equal("fencing_revision", int64(value.FencingRevision)),
		)).Build()
}

func buildFailureUpdate(renderer query.Renderer, value domain.Identity, nowMillis int64) (string, []any, error) {
	return query.NewUpdateBuilder(renderer, runtimeTable).Set("state", string(domain.StateFailed)).Set("endpoint", "").Set("updated_at_ms", nowMillis).
		Where(query.And(
			query.Equal("tenant_id", value.TenantID), query.Equal("runtime_id", string(value.RuntimeID)), query.Equal("owner_key", string(value.OwnerKey)),
			query.Equal("fencing_revision", int64(value.FencingRevision)),
		)).Build()
}
