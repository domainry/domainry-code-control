package runtimecontrol

import (
	"strings"

	identitysdk "github.com/domainry/domainry-identity-sdk"
)

const permissionSourceOwner = "service:praxis-control"

func PermissionSourceOwner() string { return permissionSourceOwner }

func PermissionDefinitions() []identitysdk.PermissionDefinition {
	capability := PermissionControlResourceRead
	separator := strings.LastIndexByte(capability, '.')
	resource, operation := capability[:separator], capability[separator+1:]
	return []identitysdk.PermissionDefinition{{
		PermissionKey: capability, ModuleKey: "control", GroupKey: resource,
		ResourceKey: resource, OperationKey: operation, Label: "View Control resources",
		Description: "View runtimes and workspaces owned by the current tenant", Category: "Code Control",
		SourceKind: "module_http", GrantMode: "direct", ScopeKind: "none", DefaultLocale: "en",
		I18n: identitysdk.PermissionLocalizedText{
			"en": {
				ModuleLabel: "Code Control", GroupLabel: "Runtime resources", ResourceLabel: "Control resources", OperationLabel: "View",
				Label: "View Control resources", Description: "View runtimes and workspaces owned by the current tenant",
			},
			"zh-CN": {
				ModuleLabel: "代码控制", GroupLabel: "运行资源", ResourceLabel: "控制资源", OperationLabel: "查看",
				Label: "查看控制资源", Description: "查看当前租户拥有的运行时和工作区",
			},
			"ja": {
				ModuleLabel: "コード制御", GroupLabel: "ランタイムリソース", ResourceLabel: "制御リソース", OperationLabel: "表示",
				Label: "制御リソースを表示", Description: "現在のテナントが所有するランタイムとワークスペースを表示します",
			},
		},
	}}
}

func ManagementEndpointPolicies() []ManagementEndpointPolicy {
	result := make([]ManagementEndpointPolicy, len(managementPolicies))
	for index, policy := range managementPolicies {
		result[index] = policy
		result[index].AllowedQuery = make(map[string]struct{}, len(policy.AllowedQuery))
		for key := range policy.AllowedQuery {
			result[index].AllowedQuery[key] = struct{}{}
		}
	}
	return result
}
