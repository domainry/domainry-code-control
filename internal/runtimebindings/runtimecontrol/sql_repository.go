package runtimecontrol

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

func (repository *SQLRepository) Reserve(ctx context.Context, owner domain.Owner, proposed domain.RuntimeSpec) (result domain.RuntimeSpec, returnedErr error) {
	if repository == nil || ctx == nil || owner.Validate() != nil || proposed.Validate() != nil || owner.TenantID != proposed.TenantID {
		return domain.RuntimeSpec{}, domain.ErrInvalid
	}
	transaction, err := repository.profile.BeginWrite(ctx, repository.database)
	if err != nil {
		return domain.RuntimeSpec{}, err
	}
	defer func() {
		if returnedErr != nil {
			_ = transaction.Rollback(ctx)
		}
	}()

	statement, arguments, err := buildOwnerQuery(repository.renderer, owner)
	if err != nil {
		return domain.RuntimeSpec{}, err
	}
	var ownerKey string
	err = transaction.QueryRowContext(ctx, statement, arguments...).Scan(&ownerKey)
	now := time.Now().UTC().UnixMilli()
	if errors.Is(err, sql.ErrNoRows) {
		ownerKey = string(proposed.OwnerKey)
		statement, arguments, err = query.NewInsertBuilder(repository.renderer, ownerTable).
			Columns("tenant_id", "owner_key", "user_id", "execution_profile", "created_at_ms", "updated_at_ms").
			Values(owner.TenantID, ownerKey, owner.UserID, owner.ExecutionProfile, now, now).Build()
		if err != nil {
			return domain.RuntimeSpec{}, err
		}
		if _, err := transaction.ExecContext(ctx, statement, arguments...); err != nil {
			return domain.RuntimeSpec{}, err
		}
	} else if err != nil {
		return domain.RuntimeSpec{}, err
	}

	statement, arguments, err = buildRuntimeByOwnerQuery(repository.renderer, owner.TenantID, domain.OwnerKey(ownerKey))
	if err != nil {
		return domain.RuntimeSpec{}, err
	}
	existing, existingState, scanErr := scanRuntime(transaction.QueryRowContext(ctx, statement, arguments...))
	if errors.Is(scanErr, sql.ErrNoRows) {
		proposed.OwnerKey = domain.OwnerKey(ownerKey)
		if err := insertRuntime(ctx, transaction, repository.renderer, proposed, now); err != nil {
			return domain.RuntimeSpec{}, err
		}
		if proposed.Driver == domain.DriverRemoteDocker {
			if err := enqueueRuntimeProvision(ctx, transaction, repository.renderer, proposed, now); err != nil {
				return domain.RuntimeSpec{}, err
			}
		}
		if err := transaction.Commit(ctx); err != nil {
			return domain.RuntimeSpec{}, err
		}
		return proposed, nil
	}
	if scanErr != nil {
		return domain.RuntimeSpec{}, scanErr
	}
	proposed.OwnerKey, proposed.RuntimeID, proposed.FencingRevision = existing.OwnerKey, existing.RuntimeID, existing.FencingRevision
	existingDigest, err := existing.Digest()
	if err != nil {
		return domain.RuntimeSpec{}, err
	}
	proposedDigest, err := proposed.Digest()
	if err != nil {
		return domain.RuntimeSpec{}, err
	}
	if existingDigest == proposedDigest {
		if existingState == domain.StateStopped {
			if err := wakeRuntime(ctx, transaction, repository.renderer, existing, time.UnixMilli(now).UTC()); err != nil {
				return domain.RuntimeSpec{}, err
			}
		}
		if err := transaction.Commit(ctx); err != nil {
			return domain.RuntimeSpec{}, err
		}
		return existing, nil
	}
	if existing.FencingRevision == math.MaxUint64 {
		return domain.RuntimeSpec{}, errors.New("runtime fencing revision exhausted")
	}
	proposed.FencingRevision = existing.FencingRevision + 1
	if err := updateRuntimeSpec(ctx, transaction, repository.renderer, proposed, existing.FencingRevision, now); err != nil {
		return domain.RuntimeSpec{}, err
	}
	if proposed.Driver == domain.DriverRemoteDocker {
		if err := enqueueRuntimeProvision(ctx, transaction, repository.renderer, proposed, now); err != nil {
			return domain.RuntimeSpec{}, err
		}
	}
	if err := transaction.Commit(ctx); err != nil {
		return domain.RuntimeSpec{}, err
	}
	return proposed, nil
}

func (repository *SQLRepository) RecordObservation(ctx context.Context, observation domain.Observation) (returnedErr error) {
	if repository == nil || ctx == nil || observation.Validate() != nil {
		return domain.ErrInvalid
	}
	transaction, err := repository.profile.BeginWrite(ctx, repository.database)
	if err != nil {
		return err
	}
	defer func() {
		if returnedErr != nil {
			_ = transaction.Rollback(ctx)
		}
	}()
	statement, arguments, err := buildObservationUpdate(repository.renderer, observation)
	if err != nil {
		return err
	}
	result, err := transaction.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return domain.ErrObservationDrift
	}
	if err := replaceKubernetesLaunchReceipt(ctx, transaction, repository.renderer, observation); err != nil {
		return err
	}
	return transaction.Commit(ctx)
}

func (repository *SQLRepository) RecordProvisionFailure(ctx context.Context, identity domain.Identity) (returnedErr error) {
	if repository == nil || ctx == nil || identity.Validate() != nil {
		return domain.ErrInvalid
	}
	transaction, err := repository.profile.BeginWrite(ctx, repository.database)
	if err != nil {
		return err
	}
	defer func() {
		if returnedErr != nil {
			_ = transaction.Rollback(ctx)
		}
	}()
	statement, arguments, err := buildFailureUpdate(repository.renderer, identity, time.Now().UTC().UnixMilli())
	if err != nil {
		return err
	}
	result, err := transaction.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return domain.ErrObservationDrift
	}
	if err := deleteKubernetesLaunchReceipt(ctx, transaction, repository.renderer, identity.TenantID, identity.RuntimeID); err != nil {
		return err
	}
	return transaction.Commit(ctx)
}

type rowScanner interface{ Scan(...any) error }

func scanRuntime(row rowScanner) (domain.RuntimeSpec, domain.RuntimeState, error) {
	var value domain.RuntimeSpec
	var driver, state, runtimeID, ownerKey, nodeID string
	var cpuCount, pidLimit, fencingRevision int64
	var idleTimeoutMillis, observedAtMillis, createdAtMillis, updatedAtMillis int64
	var endpoint string
	err := row.Scan(
		&value.TenantID, &runtimeID, &ownerKey, &driver, &nodeID, &value.Image.Reference, &value.Image.Digest, &cpuCount,
		&value.Resources.MemoryBytes, &value.Resources.VolumeBytes, &pidLimit, &idleTimeoutMillis, &value.Resources.ReadOnlyRootFS,
		&value.SecurityProfileRevision, &value.NetworkPolicyRevision, &fencingRevision, &state, &endpoint, &observedAtMillis, &createdAtMillis, &updatedAtMillis,
	)
	if err != nil {
		return domain.RuntimeSpec{}, "", err
	}
	if cpuCount < 0 || cpuCount > math.MaxUint16 || pidLimit < 0 || pidLimit > math.MaxUint32 || fencingRevision < 0 {
		return domain.RuntimeSpec{}, "", domain.ErrInvalid
	}
	value.RuntimeID, value.OwnerKey, value.Driver, value.NodeID = domain.RuntimeID(runtimeID), domain.OwnerKey(ownerKey), domain.DriverKind(driver), domain.NodeID(nodeID)
	value.Resources.CPUCount, value.Resources.PIDLimit = uint16(cpuCount), uint32(pidLimit)
	value.Resources.IdleTimeout, value.FencingRevision = time.Duration(idleTimeoutMillis)*time.Millisecond, uint64(fencingRevision)
	parsedState := domain.RuntimeState(state)
	if value.Validate() != nil || parsedState.Validate() != nil {
		return domain.RuntimeSpec{}, "", domain.ErrInvalid
	}
	return value, parsedState, nil
}

func insertRuntime(ctx context.Context, executor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, renderer query.Renderer, value domain.RuntimeSpec, now int64) error {
	digest, err := value.Digest()
	if err != nil {
		return err
	}
	statement, arguments, err := query.NewInsertBuilder(renderer, runtimeTable).Columns(
		"tenant_id", "runtime_id", "owner_key", "driver", "node_id", "image_reference", "image_digest", "cpu_count", "memory_bytes", "volume_bytes",
		"pid_limit", "idle_timeout_ms", "read_only_root_fs", "security_profile_revision", "network_policy_revision", "fencing_revision", "spec_digest",
		"state", "endpoint", "observed_at_ms", "created_at_ms", "updated_at_ms",
	).Values(
		value.TenantID, string(value.RuntimeID), string(value.OwnerKey), string(value.Driver), string(value.NodeID), value.Image.Reference, value.Image.Digest,
		int64(value.Resources.CPUCount), value.Resources.MemoryBytes, value.Resources.VolumeBytes, int64(value.Resources.PIDLimit), value.Resources.IdleTimeout.Milliseconds(),
		value.Resources.ReadOnlyRootFS, value.SecurityProfileRevision, value.NetworkPolicyRevision, int64(value.FencingRevision), digest,
		string(domain.StateProvisioning), "", int64(0), now, now,
	).Build()
	if err != nil {
		return err
	}
	_, err = executor.ExecContext(ctx, statement, arguments...)
	return err
}

func updateRuntimeSpec(ctx context.Context, executor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, renderer query.Renderer, value domain.RuntimeSpec, expectedFencing uint64, now int64) error {
	digest, err := value.Digest()
	if err != nil {
		return err
	}
	statement, arguments, err := query.NewUpdateBuilder(renderer, runtimeTable).
		Set("driver", string(value.Driver)).Set("node_id", string(value.NodeID)).Set("image_reference", value.Image.Reference).Set("image_digest", value.Image.Digest).
		Set("cpu_count", int64(value.Resources.CPUCount)).Set("memory_bytes", value.Resources.MemoryBytes).Set("volume_bytes", value.Resources.VolumeBytes).
		Set("pid_limit", int64(value.Resources.PIDLimit)).Set("idle_timeout_ms", value.Resources.IdleTimeout.Milliseconds()).Set("read_only_root_fs", value.Resources.ReadOnlyRootFS).
		Set("security_profile_revision", value.SecurityProfileRevision).Set("network_policy_revision", value.NetworkPolicyRevision).
		Set("fencing_revision", int64(value.FencingRevision)).Set("spec_digest", digest).Set("state", string(domain.StateProvisioning)).Set("endpoint", "").Set("observed_at_ms", int64(0)).Set("updated_at_ms", now).
		Where(query.And(
			query.Equal("tenant_id", value.TenantID), query.Equal("runtime_id", string(value.RuntimeID)), query.Equal("owner_key", string(value.OwnerKey)),
			query.Equal("fencing_revision", int64(expectedFencing)),
		)).Build()
	if err != nil {
		return err
	}
	result, err := executor.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		return fmt.Errorf("runtime desired state changed concurrently")
	}
	return deleteKubernetesLaunchReceipt(ctx, executor, renderer, value.TenantID, value.RuntimeID)
}
