package runtimecontrol

import (
	"context"
	"database/sql"

	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

type kubernetesReceiptExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func replaceKubernetesLaunchReceipt(
	ctx context.Context,
	executor kubernetesReceiptExecutor,
	renderer query.Renderer,
	observation domain.Observation,
) error {
	if err := deleteKubernetesLaunchReceipt(ctx, executor, renderer, observation.TenantID, observation.RuntimeID); err != nil {
		return err
	}
	if observation.KubernetesLaunchReceipt == nil {
		return nil
	}
	receipt := *observation.KubernetesLaunchReceipt
	statement, arguments, err := query.NewInsertBuilder(renderer, kubernetesReceiptTable).Columns(
		"tenant_id", "runtime_id", "owner_key", "driver", "image_digest", "security_profile_revision", "network_policy_revision",
		"fencing_revision", "pod_uid", "persistent_volume_claim_uid", "service_uid", "network_policy_uid", "launched_at_ms", "observed_at_ms",
	).Values(
		receipt.TenantID, string(receipt.RuntimeID), string(receipt.OwnerKey), string(domain.DriverKubernetes), receipt.ImageDigest,
		receipt.SecurityProfileRevision, receipt.NetworkPolicyRevision, int64(receipt.FencingRevision), receipt.PodUID,
		receipt.PersistentVolumeClaimUID, receipt.ServiceUID, receipt.NetworkPolicyUID, receipt.LaunchedAt.UTC().UnixMilli(), receipt.ObservedAt.UTC().UnixMilli(),
	).Build()
	if err != nil {
		return err
	}
	_, err = executor.ExecContext(ctx, statement, arguments...)
	return err
}

func deleteKubernetesLaunchReceipt(
	ctx context.Context,
	executor kubernetesReceiptExecutor,
	renderer query.Renderer,
	tenantID string,
	runtimeID domain.RuntimeID,
) error {
	statement, arguments, err := query.NewDeleteBuilder(renderer, kubernetesReceiptTable).Where(query.And(
		query.Equal("tenant_id", tenantID), query.Equal("runtime_id", string(runtimeID)),
	)).Build()
	if err != nil {
		return err
	}
	_, err = executor.ExecContext(ctx, statement, arguments...)
	return err
}
