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

func (repository *SQLRepository) ListRuntimeManagement(ctx context.Context, input handlers.RuntimeManagementQuery) (handlers.RuntimeManagementPage, error) {
	if repository == nil || ctx == nil || input.Validate() != nil {
		return handlers.RuntimeManagementPage{}, domain.ErrInvalid
	}
	predicate := runtimeManagementPredicate(input)
	totalStatement, totalArguments, err := buildManagementCount(repository.renderer, runtimeTable, "r", []query.Join{ownerRuntimeJoin("r", "o")}, predicate)
	if err != nil {
		return handlers.RuntimeManagementPage{}, err
	}
	total, err := scanManagementCount(repository.database.QueryRowContext(ctx, totalStatement, totalArguments...))
	if err != nil {
		return handlers.RuntimeManagementPage{}, err
	}
	statement, arguments, err := buildRuntimeManagementSelect(repository.renderer, input, predicate)
	if err != nil {
		return handlers.RuntimeManagementPage{}, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return handlers.RuntimeManagementPage{}, err
	}
	defer rows.Close()
	items := make([]handlers.RuntimeManagementItem, 0, input.Page.Size)
	for rows.Next() {
		item, err := scanRuntimeManagement(rows)
		if err != nil {
			return handlers.RuntimeManagementPage{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return handlers.RuntimeManagementPage{}, err
	}
	return handlers.RuntimeManagementPage{Items: items, Page: input.Page, Total: total}, nil
}

func buildRuntimeManagementSelect(renderer query.Renderer, input handlers.RuntimeManagementQuery, predicate query.Predicate) (string, []any, error) {
	return query.NewSelectBuilder(renderer, runtimeTable).Alias("r").Projections(
		qualified("r", "runtime_id"), qualified("o", "user_id"), qualified("o", "execution_profile"), qualified("r", "driver"),
		qualified("r", "node_id"), qualified("r", "image_reference"), qualified("r", "image_digest"), qualified("r", "cpu_count"),
		qualified("r", "memory_bytes"), qualified("r", "volume_bytes"), qualified("r", "pid_limit"), qualified("r", "idle_timeout_ms"),
		qualified("r", "read_only_root_fs"), qualified("r", "security_profile_revision"), qualified("r", "network_policy_revision"),
		qualified("r", "fencing_revision"), qualified("r", "state"), qualified("r", "observed_at_ms"), qualified("r", "created_at_ms"),
		qualified("r", "updated_at_ms"),
	).Join(ownerRuntimeJoin("r", "o")).Where(predicate).OrderBy(runtimeManagementOrder(input.Sort)...).
		Limit(input.Page.Size).Offset(input.Page.Offset()).Build()
}

func (repository *SQLRepository) ListWorkspaceManagement(ctx context.Context, input handlers.WorkspaceManagementQuery) (handlers.WorkspaceManagementPage, error) {
	if repository == nil || ctx == nil || input.Validate() != nil {
		return handlers.WorkspaceManagementPage{}, domain.ErrInvalid
	}
	joins := []query.Join{ownerWorkspaceJoin("w", "o"), runtimeWorkspaceJoin("w", "r")}
	predicate := workspaceManagementPredicate(input)
	totalStatement, totalArguments, err := buildManagementCount(repository.renderer, workspaceTable, "w", joins, predicate)
	if err != nil {
		return handlers.WorkspaceManagementPage{}, err
	}
	total, err := scanManagementCount(repository.database.QueryRowContext(ctx, totalStatement, totalArguments...))
	if err != nil {
		return handlers.WorkspaceManagementPage{}, err
	}
	statement, arguments, err := buildWorkspaceManagementSelect(repository.renderer, input, joins, predicate)
	if err != nil {
		return handlers.WorkspaceManagementPage{}, err
	}
	rows, err := repository.database.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return handlers.WorkspaceManagementPage{}, err
	}
	defer rows.Close()
	items := make([]handlers.WorkspaceManagementItem, 0, input.Page.Size)
	for rows.Next() {
		var item handlers.WorkspaceManagementItem
		var workspaceID, runtimeID, state string
		var createdAt, updatedAt int64
		if err := rows.Scan(&workspaceID, &runtimeID, &item.UserID, &item.ExecutionProfile, &item.RelativePath, &state, &createdAt, &updatedAt); err != nil {
			return handlers.WorkspaceManagementPage{}, err
		}
		item.WorkspaceID, item.RuntimeID, item.State = domain.WorkspaceID(workspaceID), domain.RuntimeID(runtimeID), domain.WorkspaceState(state)
		item.CreatedAt, item.UpdatedAt = time.UnixMilli(createdAt).UTC(), time.UnixMilli(updatedAt).UTC()
		if item.Validate() != nil {
			return handlers.WorkspaceManagementPage{}, errors.New("workspace management row is invalid")
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return handlers.WorkspaceManagementPage{}, err
	}
	return handlers.WorkspaceManagementPage{Items: items, Page: input.Page, Total: total}, nil
}

func buildWorkspaceManagementSelect(renderer query.Renderer, input handlers.WorkspaceManagementQuery, joins []query.Join, predicate query.Predicate) (string, []any, error) {
	return query.NewSelectBuilder(renderer, workspaceTable).Alias("w").Projections(
		qualified("w", "workspace_id"), qualified("r", "runtime_id"), qualified("o", "user_id"), qualified("o", "execution_profile"),
		qualified("w", "relative_path"), qualified("w", "state"), qualified("w", "created_at_ms"), qualified("w", "updated_at_ms"),
	).Join(joins...).Where(predicate).OrderBy(workspaceManagementOrder(input.Sort)...).
		Limit(input.Page.Size).Offset(input.Page.Offset()).Build()
}

func buildManagementCount(renderer query.Renderer, table, alias string, joins []query.Join, predicate query.Predicate) (string, []any, error) {
	return query.NewSelectBuilder(renderer, table).Alias(alias).Projections(query.Project(query.CountAll())).Join(joins...).Where(predicate).Build()
}

func scanManagementCount(row managementRowScanner) (int64, error) {
	var total int64
	if err := row.Scan(&total); err != nil {
		return 0, err
	}
	if total < 0 {
		return 0, errors.New("management row count is invalid")
	}
	return total, nil
}

func runtimeManagementPredicate(input handlers.RuntimeManagementQuery) query.Predicate {
	predicates := []query.Predicate{query.EqualValue(query.QualifiedColumn("r", "tenant_id"), input.TenantID)}
	if input.State != "" {
		predicates = append(predicates, query.EqualValue(query.QualifiedColumn("r", "state"), string(input.State)))
	}
	if input.Driver != "" {
		predicates = append(predicates, query.EqualValue(query.QualifiedColumn("r", "driver"), string(input.Driver)))
	}
	if input.UserID != "" {
		predicates = append(predicates, query.EqualValue(query.QualifiedColumn("o", "user_id"), input.UserID))
	}
	if input.ExecutionProfile != "" {
		predicates = append(predicates, query.EqualValue(query.QualifiedColumn("o", "execution_profile"), input.ExecutionProfile))
	}
	return query.And(predicates...)
}

func workspaceManagementPredicate(input handlers.WorkspaceManagementQuery) query.Predicate {
	predicates := []query.Predicate{query.EqualValue(query.QualifiedColumn("w", "tenant_id"), input.TenantID)}
	if input.State != "" {
		predicates = append(predicates, query.EqualValue(query.QualifiedColumn("w", "state"), string(input.State)))
	}
	if input.RuntimeID != "" {
		predicates = append(predicates, query.EqualValue(query.QualifiedColumn("r", "runtime_id"), string(input.RuntimeID)))
	}
	if input.UserID != "" {
		predicates = append(predicates, query.EqualValue(query.QualifiedColumn("o", "user_id"), input.UserID))
	}
	if input.ExecutionProfile != "" {
		predicates = append(predicates, query.EqualValue(query.QualifiedColumn("o", "execution_profile"), input.ExecutionProfile))
	}
	return query.And(predicates...)
}

func runtimeManagementOrder(sort handlers.ManagementSort) []query.Order {
	column := map[string]string{"updated_at": "updated_at_ms", "created_at": "created_at_ms", "state": "state", "user_id": "user_id"}[sort.Field]
	qualifier := "r"
	if sort.Field == "user_id" {
		qualifier = "o"
	}
	orders := []query.Order{managementOrder(query.QualifiedColumn(qualifier, column), sort.Direction)}
	return append(orders, query.AscendingExpression(query.QualifiedColumn("r", "runtime_id")))
}

func workspaceManagementOrder(sort handlers.ManagementSort) []query.Order {
	column := map[string]string{"updated_at": "updated_at_ms", "created_at": "created_at_ms", "state": "state", "user_id": "user_id"}[sort.Field]
	qualifier := "w"
	if sort.Field == "user_id" {
		qualifier = "o"
	}
	orders := []query.Order{managementOrder(query.QualifiedColumn(qualifier, column), sort.Direction)}
	return append(orders, query.AscendingExpression(query.QualifiedColumn("w", "workspace_id")))
}

func managementOrder(expression query.Expression, direction string) query.Order {
	if direction == "asc" {
		return query.AscendingExpression(expression)
	}
	return query.DescendingExpression(expression)
}

func qualified(alias, column string) query.Projection {
	return query.Project(query.QualifiedColumn(alias, column))
}

func ownerRuntimeJoin(runtimeAlias, ownerAlias string) query.Join {
	return query.InnerJoin(ownerTable, ownerAlias, query.And(
		query.EqualExpressions(query.QualifiedColumn(runtimeAlias, "tenant_id"), query.QualifiedColumn(ownerAlias, "tenant_id")),
		query.EqualExpressions(query.QualifiedColumn(runtimeAlias, "owner_key"), query.QualifiedColumn(ownerAlias, "owner_key")),
	))
}

func ownerWorkspaceJoin(workspaceAlias, ownerAlias string) query.Join {
	return query.InnerJoin(ownerTable, ownerAlias, query.And(
		query.EqualExpressions(query.QualifiedColumn(workspaceAlias, "tenant_id"), query.QualifiedColumn(ownerAlias, "tenant_id")),
		query.EqualExpressions(query.QualifiedColumn(workspaceAlias, "owner_key"), query.QualifiedColumn(ownerAlias, "owner_key")),
	))
}

func runtimeWorkspaceJoin(workspaceAlias, runtimeAlias string) query.Join {
	return query.InnerJoin(runtimeTable, runtimeAlias, query.And(
		query.EqualExpressions(query.QualifiedColumn(workspaceAlias, "tenant_id"), query.QualifiedColumn(runtimeAlias, "tenant_id")),
		query.EqualExpressions(query.QualifiedColumn(workspaceAlias, "owner_key"), query.QualifiedColumn(runtimeAlias, "owner_key")),
	))
}

type managementRowScanner interface{ Scan(...any) error }

func scanRuntimeManagement(row managementRowScanner) (handlers.RuntimeManagementItem, error) {
	var item handlers.RuntimeManagementItem
	var runtimeID, driver, nodeID, state string
	var cpuCount, pidLimit, fencingRevision int64
	var idleTimeoutMillis, observedAt, createdAt, updatedAt int64
	if err := row.Scan(
		&runtimeID, &item.UserID, &item.ExecutionProfile, &driver, &nodeID, &item.ImageReference, &item.ImageDigest, &cpuCount,
		&item.MemoryBytes, &item.VolumeBytes, &pidLimit, &idleTimeoutMillis, &item.ReadOnlyRootFS, &item.SecurityProfileRevision,
		&item.NetworkPolicyRevision, &fencingRevision, &state, &observedAt, &createdAt, &updatedAt,
	); err != nil {
		return handlers.RuntimeManagementItem{}, err
	}
	if cpuCount < 0 || cpuCount > math.MaxUint16 || pidLimit < 0 || pidLimit > math.MaxUint32 || fencingRevision < 0 ||
		idleTimeoutMillis < 0 || observedAt < 0 || createdAt <= 0 || updatedAt <= 0 {
		return handlers.RuntimeManagementItem{}, errors.New("runtime management row is invalid")
	}
	item.RuntimeID, item.Driver, item.NodeID, item.State = domain.RuntimeID(runtimeID), domain.DriverKind(driver), domain.NodeID(nodeID), domain.RuntimeState(state)
	item.CPUCount, item.PIDLimit, item.FencingRevision = uint16(cpuCount), uint32(pidLimit), uint64(fencingRevision)
	item.IdleTimeout, item.CreatedAt, item.UpdatedAt = time.Duration(idleTimeoutMillis)*time.Millisecond, time.UnixMilli(createdAt).UTC(), time.UnixMilli(updatedAt).UTC()
	if observedAt > 0 {
		item.ObservedAt = time.UnixMilli(observedAt).UTC()
	}
	if item.Validate() != nil {
		return handlers.RuntimeManagementItem{}, errors.New("runtime management row is invalid")
	}
	return item, nil
}

var _ handlers.ListRuntimeManagementCapabilities = (*SQLRepository)(nil)
var _ handlers.ListWorkspaceManagementCapabilities = (*SQLRepository)(nil)
