package runtimecontrol

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
)

var _ handlers.ResolveRuntimeAssignmentCapabilities = (*SQLRepository)(nil)

func (repository *SQLRepository) ResolveRuntimeAssignment(
	ctx context.Context,
	runtimeID domain.RuntimeID,
	ownerKey domain.OwnerKey,
	nodeID domain.NodeID,
	fencingRevision uint64,
) (domain.Owner, domain.RuntimeSpec, error) {
	if repository == nil || ctx == nil || runtimeID.Validate() != nil || ownerKey.Validate() != nil || nodeID == "" || nodeID.Validate() != nil ||
		fencingRevision == 0 || fencingRevision > math.MaxInt64 {
		return domain.Owner{}, domain.RuntimeSpec{}, domain.ErrInvalid
	}
	projections := make([]query.Projection, 0, len(runtimeColumns)+2)
	for _, column := range runtimeColumns {
		projections = append(projections, qualified("r", column))
	}
	projections = append(projections, qualified("o", "user_id"), qualified("o", "execution_profile"))
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, runtimeTable).Alias("r").Projections(projections...).
		Join(ownerRuntimeJoin("r", "o")).Where(query.And(
		query.EqualValue(query.QualifiedColumn("r", "runtime_id"), string(runtimeID)),
		query.EqualValue(query.QualifiedColumn("r", "owner_key"), string(ownerKey)),
		query.EqualValue(query.QualifiedColumn("r", "node_id"), string(nodeID)),
		query.EqualValue(query.QualifiedColumn("r", "fencing_revision"), int64(fencingRevision)),
	)).Limit(2).Build()
	if err != nil {
		return domain.Owner{}, domain.RuntimeSpec{}, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return domain.Owner{}, domain.RuntimeSpec{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return domain.Owner{}, domain.RuntimeSpec{}, err
		}
		return domain.Owner{}, domain.RuntimeSpec{}, handlers.ErrRuntimeNotFound
	}
	owner, spec, err := scanRuntimeAssignment(rows)
	if err != nil {
		return domain.Owner{}, domain.RuntimeSpec{}, err
	}
	if rows.Next() {
		return domain.Owner{}, domain.RuntimeSpec{}, domain.ErrObservationDrift
	}
	if err := rows.Err(); err != nil {
		return domain.Owner{}, domain.RuntimeSpec{}, err
	}
	return owner, spec, nil
}

func scanRuntimeAssignment(row rowScanner) (domain.Owner, domain.RuntimeSpec, error) {
	var value domain.RuntimeSpec
	var driver, state, runtimeID, ownerKey, nodeID, userID, executionProfile string
	var cpuCount, pidLimit, fencingRevision int64
	var idleTimeoutMillis, observedAtMillis, createdAtMillis, updatedAtMillis int64
	var endpoint string
	err := row.Scan(
		&value.TenantID, &runtimeID, &ownerKey, &driver, &nodeID, &value.Image.Reference, &value.Image.Digest, &cpuCount,
		&value.Resources.MemoryBytes, &value.Resources.VolumeBytes, &pidLimit, &idleTimeoutMillis, &value.Resources.ReadOnlyRootFS,
		&value.SecurityProfileRevision, &value.NetworkPolicyRevision, &fencingRevision, &state, &endpoint, &observedAtMillis, &createdAtMillis, &updatedAtMillis,
		&userID, &executionProfile,
	)
	if err != nil {
		return domain.Owner{}, domain.RuntimeSpec{}, err
	}
	if cpuCount <= 0 || cpuCount > math.MaxUint16 || pidLimit <= 0 || pidLimit > math.MaxUint32 || fencingRevision <= 0 ||
		idleTimeoutMillis <= 0 || createdAtMillis <= 0 || updatedAtMillis <= 0 {
		return domain.Owner{}, domain.RuntimeSpec{}, errors.New("runtime assignment row is invalid")
	}
	value.RuntimeID, value.OwnerKey, value.Driver, value.NodeID = domain.RuntimeID(runtimeID), domain.OwnerKey(ownerKey), domain.DriverKind(driver), domain.NodeID(nodeID)
	value.Resources.CPUCount, value.Resources.PIDLimit = uint16(cpuCount), uint32(pidLimit)
	value.Resources.IdleTimeout, value.FencingRevision = time.Duration(idleTimeoutMillis)*time.Millisecond, uint64(fencingRevision)
	owner := domain.Owner{TenantID: value.TenantID, UserID: userID, ExecutionProfile: executionProfile}
	if value.Validate() != nil || owner.Validate() != nil || owner.TenantID != value.TenantID {
		return domain.Owner{}, domain.RuntimeSpec{}, errors.New("runtime assignment row is invalid")
	}
	return owner, value, nil
}
