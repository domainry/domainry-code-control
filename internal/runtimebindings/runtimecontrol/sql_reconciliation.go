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

var _ handlers.ListRuntimeReconciliationCapabilities = (*SQLRepository)(nil)

func (repository *SQLRepository) ListRuntimeReconciliation(
	ctx context.Context,
	driver domain.DriverKind,
	limit uint16,
) ([]handlers.RuntimeReconciliation, error) {
	if repository == nil || ctx == nil || driver.Validate() != nil || limit == 0 || limit > 4096 {
		return nil, domain.ErrInvalid
	}
	projections := make([]query.Projection, 0, len(runtimeColumns)+2)
	for _, column := range runtimeColumns {
		projections = append(projections, qualified("r", column))
	}
	projections = append(projections, qualified("o", "user_id"), qualified("o", "execution_profile"))
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, runtimeTable).Alias("r").Projections(projections...).
		Join(ownerRuntimeJoin("r", "o")).
		Where(query.And(
			query.EqualValue(query.QualifiedColumn("r", "driver"), string(driver)),
			query.Or(
				query.EqualValue(query.QualifiedColumn("r", "state"), string(domain.StateProvisioning)),
				query.EqualValue(query.QualifiedColumn("r", "state"), string(domain.StateReady)),
				query.EqualValue(query.QualifiedColumn("r", "state"), string(domain.StateFailed)),
			),
		)).
		OrderBy(query.AscendingExpression(query.QualifiedColumn("r", "updated_at_ms")), query.AscendingExpression(query.QualifiedColumn("r", "runtime_id"))).
		Limit(int(limit)).Build()
	if err != nil {
		return nil, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]handlers.RuntimeReconciliation, 0)
	for rows.Next() {
		item, scanErr := scanRuntimeReconciliation(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanRuntimeReconciliation(row rowScanner) (handlers.RuntimeReconciliation, error) {
	var spec domain.RuntimeSpec
	var driver, state, runtimeID, ownerKey, nodeID, userID, executionProfile string
	var cpuCount, pidLimit, fencingRevision int64
	var idleTimeoutMillis, observedAtMillis, createdAtMillis, updatedAtMillis int64
	var endpoint string
	err := row.Scan(
		&spec.TenantID, &runtimeID, &ownerKey, &driver, &nodeID, &spec.Image.Reference, &spec.Image.Digest, &cpuCount,
		&spec.Resources.MemoryBytes, &spec.Resources.VolumeBytes, &pidLimit, &idleTimeoutMillis, &spec.Resources.ReadOnlyRootFS,
		&spec.SecurityProfileRevision, &spec.NetworkPolicyRevision, &fencingRevision, &state, &endpoint, &observedAtMillis, &createdAtMillis, &updatedAtMillis,
		&userID, &executionProfile,
	)
	if err != nil {
		return handlers.RuntimeReconciliation{}, err
	}
	if cpuCount <= 0 || cpuCount > math.MaxUint16 || pidLimit <= 0 || pidLimit > math.MaxUint32 || fencingRevision <= 0 ||
		idleTimeoutMillis <= 0 || createdAtMillis <= 0 || updatedAtMillis <= 0 {
		return handlers.RuntimeReconciliation{}, errors.New("runtime reconciliation row is invalid")
	}
	spec.RuntimeID, spec.OwnerKey, spec.Driver, spec.NodeID = domain.RuntimeID(runtimeID), domain.OwnerKey(ownerKey), domain.DriverKind(driver), domain.NodeID(nodeID)
	spec.Resources.CPUCount, spec.Resources.PIDLimit = uint16(cpuCount), uint32(pidLimit)
	spec.Resources.IdleTimeout, spec.FencingRevision = time.Duration(idleTimeoutMillis)*time.Millisecond, uint64(fencingRevision)
	item := handlers.RuntimeReconciliation{
		Owner: domain.Owner{TenantID: spec.TenantID, UserID: userID, ExecutionProfile: executionProfile},
		Spec:  spec, State: domain.RuntimeState(state),
	}
	if item.Validate() != nil {
		return handlers.RuntimeReconciliation{}, errors.New("runtime reconciliation row is invalid")
	}
	return item, nil
}
