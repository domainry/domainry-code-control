package runtimecontrol

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"time"

	"github.com/domainry/domainry-orm/query"
	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v4"
)

const nodeFreshness = 30 * time.Second

func (repository *SQLRepository) RuntimeForOwner(ctx context.Context, owner domain.Owner) (domain.RuntimeSpec, domain.RuntimeState, error) {
	if repository == nil || ctx == nil || owner.Validate() != nil {
		return domain.RuntimeSpec{}, "", domain.ErrInvalid
	}
	projections := make([]query.Projection, 0, len(runtimeColumns))
	for _, column := range runtimeColumns {
		projections = append(projections, qualified("r", column))
	}
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, runtimeTable).Alias("r").Projections(projections...).
		Join(ownerRuntimeJoin("r", "o")).Where(query.And(
		query.EqualValue(query.QualifiedColumn("o", "tenant_id"), owner.TenantID), query.EqualValue(query.QualifiedColumn("o", "user_id"), owner.UserID),
		query.EqualValue(query.QualifiedColumn("o", "execution_profile"), owner.ExecutionProfile),
	)).Build()
	if err != nil {
		return domain.RuntimeSpec{}, "", err
	}
	spec, state, err := scanRuntime(repository.database.QueryRowContext(ctx, statement, arguments...))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RuntimeSpec{}, "", domain.ErrNotFound
	}
	return spec, state, err
}

func (repository *SQLRepository) ListNodeDirectory(ctx context.Context) ([]protocol.NodeSummary, error) {
	if repository == nil || ctx == nil {
		return nil, domain.ErrInvalid
	}
	statement, arguments, err := query.NewSelectBuilder(repository.renderer, nodeTable).Columns(
		"node_id", "status", "descriptor_json", "capabilities_json", "last_seen_at_ms",
	).OrderBy(query.Ascending("node_id")).Build()
	if err != nil {
		return nil, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]protocol.NodeSummary, 0)
	for rows.Next() {
		item, err := scanNodeSummary(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (repository *SQLRepository) SelectRuntimeNode(ctx context.Context, resources protocol.RuntimeResources, now time.Time) (domain.NodeID, error) {
	if repository == nil || ctx == nil || now.IsZero() || resources.CPUMillis == 0 || resources.MemoryBytes == 0 || resources.VolumeBytes == 0 || resources.PIDsLimit == 0 {
		return "", domain.ErrInvalid
	}
	items, err := repository.ListNodeDirectory(ctx)
	if err != nil {
		return "", err
	}
	candidates := make([]protocol.NodeSummary, 0, len(items))
	for _, item := range items {
		if item.Status != protocol.NodeOnline && item.Status != protocol.NodeBusy || time.UnixMilli(int64(item.LastSeenAt)).Before(now.UTC().Add(-nodeFreshness)) ||
			!item.Capabilities.SupportsPersistentVolumes || !item.Capabilities.SupportsEncryptedRelay ||
			item.Capabilities.Resources.CPUAvailableMillis < uint64(resources.CPUMillis) || item.Capabilities.Resources.MemoryAvailableBytes < resources.MemoryBytes ||
			item.Capabilities.Resources.DiskAvailableBytes < resources.VolumeBytes || !supportsDocker(item.Capabilities.RuntimeDrivers) {
			continue
		}
		candidates = append(candidates, item)
	}
	if len(candidates) == 0 {
		return "", domain.ErrNotFound
	}
	sort.Slice(candidates, func(left, right int) bool {
		if candidates[left].Capabilities.Resources.CPUAvailableMillis != candidates[right].Capabilities.Resources.CPUAvailableMillis {
			return candidates[left].Capabilities.Resources.CPUAvailableMillis > candidates[right].Capabilities.Resources.CPUAvailableMillis
		}
		if candidates[left].Capabilities.Resources.MemoryAvailableBytes != candidates[right].Capabilities.Resources.MemoryAvailableBytes {
			return candidates[left].Capabilities.Resources.MemoryAvailableBytes > candidates[right].Capabilities.Resources.MemoryAvailableBytes
		}
		return candidates[left].NodeID < candidates[right].NodeID
	})
	return domain.NodeID(candidates[0].NodeID), nil
}

func scanNodeSummary(row rowScanner) (protocol.NodeSummary, error) {
	var nodeID, status, descriptorJSON, capabilitiesJSON string
	var lastSeen int64
	if err := row.Scan(&nodeID, &status, &descriptorJSON, &capabilitiesJSON, &lastSeen); err != nil {
		return protocol.NodeSummary{}, err
	}
	if lastSeen < 0 {
		return protocol.NodeSummary{}, domain.ErrInvalid
	}
	var descriptor protocol.RegisterNodeRequest
	if protocol.DecodeStrict([]byte(descriptorJSON), &descriptor) != nil || string(descriptor.NodeID) != nodeID || descriptor.Authentication != nil || descriptor.Enrollment != nil {
		return protocol.NodeSummary{}, domain.ErrInvalid
	}
	var capabilities protocol.NodeCapabilities
	if protocol.DecodeStrict([]byte(capabilitiesJSON), &capabilities) != nil {
		return protocol.NodeSummary{}, domain.ErrInvalid
	}
	parsedStatus := protocol.NodeStatus(status)
	if parsedStatus != protocol.NodeOnline && parsedStatus != protocol.NodeBusy && parsedStatus != protocol.NodeSleeping && parsedStatus != protocol.NodeOffline {
		return protocol.NodeSummary{}, domain.ErrInvalid
	}
	capabilities.Labels = publicNodeLabels(capabilities.Labels)
	return protocol.NodeSummary{
		NodeID: protocol.NodeID(nodeID), DisplayName: descriptor.DisplayName, Placement: descriptor.Placement,
		Status: parsedStatus, Capabilities: capabilities, LastSeenAt: protocol.UnixMillis(lastSeen),
	}, nil
}

func publicNodeLabels(labels map[string]string) map[string]string {
	value := make(map[string]string, 1)
	if admission, found := labels["io.praxis.runtime-message-admission"]; found {
		value["io.praxis.runtime-message-admission"] = admission
	}
	return value
}

func supportsDocker(drivers []protocol.RuntimeDriverKind) bool {
	for _, driver := range drivers {
		if driver == protocol.RuntimeDriverDocker {
			return true
		}
	}
	return false
}
