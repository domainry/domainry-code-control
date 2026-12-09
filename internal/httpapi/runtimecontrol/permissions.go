package runtimecontrol

import (
	"strings"

	identitysdk "github.com/domainry/domainry-identity-sdk"
)

const permissionSourceOwner = "service:praxis-control"

const (
	PermissionRuntimeExecute     = "code.runtime.execute"
	PermissionGitRepositoryProxy = "git_repository.proxy"
)

func PermissionSourceOwner() string { return permissionSourceOwner }

func PermissionDefinitions() []identitysdk.PermissionDefinition {
	return []identitysdk.PermissionDefinition{
		permissionDefinition(
			PermissionRuntimeExecute, "Execute coding runtimes", "Run coding work only for the current user",
			"执行编程运行时", "仅为当前用户运行编程任务", "コーディングランタイムを実行", "現在のユーザーに限定してコーディング処理を実行します",
		),
		permissionDefinition(
			PermissionGitRepositoryProxy, "Use bound Git repositories", "Fetch or push only repositories bound to the current user's workspace",
			"使用已绑定的 Git 仓库", "仅拉取或推送绑定到当前用户工作区的仓库", "バインド済み Git リポジトリを使用", "現在のユーザーのワークスペースにバインドされたリポジトリのみ取得またはプッシュします",
		),
		permissionDefinition(
			PermissionControlResourceRead, "View Control resources", "View runtimes and workspaces owned by the current tenant",
			"查看控制资源", "查看当前租户拥有的运行时和工作区", "制御リソースを表示", "現在のテナントが所有するランタイムとワークスペースを表示します",
		),
		permissionDefinition(
			PermissionWorkspaceRead, "View coding workspaces", "View coding workspaces owned by the current user",
			"查看编程工作区", "查看当前用户拥有的编程工作区", "コーディングワークスペースを表示", "現在のユーザーが所有するコーディングワークスペースを表示します",
		),
		permissionDefinition(
			PermissionWorkspaceManage, "Manage coding workspaces", "Create and operate coding workspaces owned by the current user",
			"管理编程工作区", "创建并操作当前用户拥有的编程工作区", "コーディングワークスペースを管理", "現在のユーザーが所有するコーディングワークスペースを作成および操作します",
		),
		permissionDefinition(
			PermissionRepositoryConnectionManage, "Manage Git connections", "Create tenant-scoped Git provider connections without exposing credential values",
			"管理 Git 连接", "创建租户范围的 Git 提供商连接且不暴露凭据值", "Git 接続を管理", "認証情報を公開せずにテナント単位の Git プロバイダー接続を作成します",
		),
		permissionDefinition(
			PermissionRepositoryBindingManage, "Manage repository bindings", "Bind tenant repositories to approved Git connections and access modes",
			"管理仓库绑定", "将租户仓库绑定到已批准的 Git 连接和访问模式", "リポジトリバインドを管理", "テナントのリポジトリを承認済み Git 接続とアクセスモードにバインドします",
		),
		permissionDefinition(
			PermissionRuntimeSnapshotManage, "Create runtime snapshots", "Create a controlled snapshot for one runtime without exposing storage credentials",
			"创建运行时快照", "为单个运行时创建传输快照且不暴露存储凭据", "ランタイムスナップショットを作成", "ストレージ認証情報を公開せずに単一ランタイムの転送スナップショットを作成します",
		),
	}
}

func permissionDefinition(key, label, description, zhLabel, zhDescription, jaLabel, jaDescription string) identitysdk.PermissionDefinition {
	separator := strings.LastIndexByte(key, '.')
	resource, operation := key[:separator], key[separator+1:]
	return identitysdk.PermissionDefinition{
		PermissionKey: key, ModuleKey: "control", GroupKey: resource, ResourceKey: resource, OperationKey: operation,
		Label: label, Description: description, Category: "Code Control", SourceKind: "module_http", GrantMode: "direct", ScopeKind: "none",
		DefaultLocale: "en", I18n: identitysdk.PermissionLocalizedText{
			"en": {
				ModuleLabel: "Code Control", GroupLabel: "Coding workspaces", ResourceLabel: "Coding workspaces", OperationLabel: operation,
				Label: label, Description: description,
			},
			"zh-CN": {
				ModuleLabel: "代码控制", GroupLabel: "编程工作区", ResourceLabel: "编程工作区", OperationLabel: operation,
				Label: zhLabel, Description: zhDescription,
			},
			"ja": {
				ModuleLabel: "コード制御", GroupLabel: "コーディングワークスペース", ResourceLabel: "コーディングワークスペース", OperationLabel: operation,
				Label: jaLabel, Description: jaDescription,
			},
		},
	}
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
