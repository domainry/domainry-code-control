use crate::console::{
    ConsoleAuthState, ConsoleVerifier, ControlPrincipalAuthorization, ResourceScope,
    RuntimeConversationSigner, authenticate_console,
};
use crate::store::ControlStore;
use axum::extract::{Extension, Path, Query, State};
use axum::http::{HeaderMap, HeaderValue, StatusCode, header};
use axum::routing::{get, post};
use axum::{Json, Router};
use domainry_code_protocol::{
    CatalogScope, ControlConfiguration, ControlDeviceTrust, ControlPrincipalContext,
    CreateEnvironmentBlueprintRequest, CreateEnvironmentRequest,
    CreateGitProviderConnectionRequest, CreateRepositoryBindingRequest,
    CreateWorkspaceSnapshotRequest, DeleteWorkspaceSnapshotRequest, Environment,
    EnvironmentBlueprint, EnvironmentBlueprintId, EnvironmentBlueprintList, EnvironmentId,
    EnvironmentList, GitProviderConnection, GitProviderConnectionId, GitProviderConnectionList,
    NodeHeartbeatRequest, NodeHeartbeatResponse, NodeList, RegisterNodeRequest,
    RegisterNodeResponse, RepositoryBinding, RepositoryBindingId, RepositoryBindingList,
    ResolveApprovalResult, RuntimeConversationAccess, SessionId, SessionIndex, SessionIndexList,
    Snapshot, SnapshotCommandAccepted, SnapshotId, SnapshotList, TrustedApprovalRequest,
    UpsertSessionIndexRequest, Workspace, WorkspaceCommand, WorkspaceCommandResult,
    WorkspaceConnection, WorkspaceId, WorkspaceList, WorkspaceSpec,
};
use std::sync::Arc;

pub fn router(
    store: Arc<ControlStore>,
    verifier: ConsoleVerifier,
    conversation_signer: RuntimeConversationSigner,
) -> Router {
    let protected = Router::new()
        .route("/v1/config", get(configuration))
        .route("/v1/nodes", get(list_nodes))
        .route(
            "/v1/git-provider-connections",
            get(list_git_provider_connections).post(create_git_provider_connection),
        )
        .route(
            "/v1/git-provider-connections/{git_provider_connection_id}",
            get(get_git_provider_connection),
        )
        .route(
            "/v1/repository-bindings",
            get(list_repository_bindings).post(create_repository_binding),
        )
        .route(
            "/v1/repository-bindings/{repository_binding_id}",
            get(get_repository_binding),
        )
        .route(
            "/v1/environment-blueprints",
            get(list_environment_blueprints).post(create_environment_blueprint),
        )
        .route(
            "/v1/environment-blueprints/{environment_blueprint_id}/versions/{version}",
            get(get_environment_blueprint),
        )
        .route(
            "/v1/environments",
            get(list_environments).post(create_environment),
        )
        .route("/v1/environments/{environment_id}", get(get_environment))
        .route(
            "/v1/session-index",
            get(list_session_index).post(upsert_session_index),
        )
        .route("/v1/session-index/{session_id}", get(get_session_index))
        .route("/v1/workspaces/command", post(workspace_command))
        .route(
            "/v1/workspaces/{workspace_id}/approvals/{approval_id}/resolve",
            post(resolve_trusted_approval),
        )
        .route(
            "/v1/workspaces/{workspace_id}/connection",
            get(workspace_connection),
        )
        .route(
            "/v1/workspaces/{workspace_id}/conversation-context",
            get(workspace_conversation_context),
        )
        .route(
            "/v1/workspaces/{workspace_id}/snapshots",
            get(list_snapshots).post(create_snapshot),
        )
        .route(
            "/v1/workspaces/{workspace_id}/snapshots/{snapshot_id}",
            get(get_snapshot).delete(delete_snapshot),
        )
        .route_layer(axum::middleware::from_fn_with_state(
            ConsoleAuthState {
                store: store.clone(),
                verifier,
                conversation_signer,
            },
            authenticate_console,
        ));
    Router::new()
        .route("/health", get(health))
        .route("/v1/nodes/register", post(register_node))
        .route("/v1/nodes/heartbeat", post(heartbeat))
        .merge(protected)
        .with_state(store)
}

async fn health() -> &'static str {
    "ok"
}

async fn configuration(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
) -> Result<Json<ControlConfiguration>, (StatusCode, String)> {
    principal
        .authorize("code.control_config.get", principal_scope(&principal))
        .map_err(forbidden)?;
    Ok(Json(store.configuration()))
}

async fn list_nodes(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
) -> Result<Json<NodeList>, (StatusCode, String)> {
    principal
        .authorize(
            "code.nodes.list",
            ResourceScope {
                tenant_id: &principal.tenant_id,
                organization_id: "",
                owner_user_id: "",
            },
        )
        .map_err(forbidden)?;
    store.list_nodes().await.map(Json).map_err(bad_request)
}

async fn create_git_provider_connection(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Json(mut request): Json<CreateGitProviderConnectionRequest>,
) -> Result<Json<GitProviderConnection>, (StatusCode, String)> {
    request.tenant_id = principal.tenant_id.clone();
    principal
        .authorize(
            "code.git_provider_connections.create",
            ResourceScope {
                tenant_id: &request.tenant_id,
                organization_id: &request.organization_id,
                owner_user_id: "",
            },
        )
        .map_err(forbidden)?;
    store
        .create_git_provider_connection(&request)
        .await
        .map(Json)
        .map_err(bad_request)
}

async fn get_git_provider_connection(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Path(git_provider_connection_id): Path<String>,
) -> Result<Json<GitProviderConnection>, (StatusCode, String)> {
    let connection = store
        .git_provider_connection(&GitProviderConnectionId(git_provider_connection_id))
        .await
        .map_err(bad_request)?;
    principal
        .authorize(
            "code.git_provider_connections.get",
            ResourceScope {
                tenant_id: &connection.tenant_id,
                organization_id: &connection.organization_id,
                owner_user_id: "",
            },
        )
        .map_err(forbidden)?;
    Ok(Json(connection))
}

async fn list_git_provider_connections(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Query(mut scope): Query<CatalogScope>,
) -> Result<Json<GitProviderConnectionList>, (StatusCode, String)> {
    scope.tenant_id = principal.tenant_id.clone();
    let mut result = store
        .list_git_provider_connections(&scope)
        .await
        .map_err(bad_request)?;
    result.items.retain(|item| {
        principal
            .authorize(
                "code.git_provider_connections.list",
                ResourceScope {
                    tenant_id: &item.tenant_id,
                    organization_id: &item.organization_id,
                    owner_user_id: "",
                },
            )
            .is_ok()
    });
    Ok(Json(result))
}

async fn create_repository_binding(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Json(mut request): Json<CreateRepositoryBindingRequest>,
) -> Result<Json<RepositoryBinding>, (StatusCode, String)> {
    request.tenant_id = principal.tenant_id.clone();
    principal
        .authorize(
            "code.repository_bindings.create",
            ResourceScope {
                tenant_id: &request.tenant_id,
                organization_id: &request.organization_id,
                owner_user_id: "",
            },
        )
        .map_err(forbidden)?;
    store
        .create_repository_binding(&request)
        .await
        .map(Json)
        .map_err(bad_request)
}

async fn get_repository_binding(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Path(repository_binding_id): Path<String>,
) -> Result<Json<RepositoryBinding>, (StatusCode, String)> {
    let binding = store
        .repository_binding(&RepositoryBindingId(repository_binding_id))
        .await
        .map_err(bad_request)?;
    principal
        .authorize(
            "code.repository_bindings.get",
            ResourceScope {
                tenant_id: &binding.tenant_id,
                organization_id: &binding.organization_id,
                owner_user_id: "",
            },
        )
        .map_err(forbidden)?;
    Ok(Json(binding))
}

async fn list_repository_bindings(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Query(mut scope): Query<CatalogScope>,
) -> Result<Json<RepositoryBindingList>, (StatusCode, String)> {
    scope.tenant_id = principal.tenant_id.clone();
    let mut result = store
        .list_repository_bindings(&scope)
        .await
        .map_err(bad_request)?;
    result.items.retain(|item| {
        principal
            .authorize(
                "code.repository_bindings.list",
                ResourceScope {
                    tenant_id: &item.tenant_id,
                    organization_id: &item.organization_id,
                    owner_user_id: "",
                },
            )
            .is_ok()
    });
    Ok(Json(result))
}

async fn create_environment_blueprint(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Json(mut request): Json<CreateEnvironmentBlueprintRequest>,
) -> Result<Json<EnvironmentBlueprint>, (StatusCode, String)> {
    request.tenant_id = principal.tenant_id.clone();
    request.created_by_user_id = principal.user_id.clone();
    principal
        .authorize(
            "code.environment_blueprints.create",
            ResourceScope {
                tenant_id: &request.tenant_id,
                organization_id: &request.organization_id,
                owner_user_id: &request.created_by_user_id,
            },
        )
        .map_err(forbidden)?;
    store
        .create_environment_blueprint(&request)
        .await
        .map(Json)
        .map_err(bad_request)
}

async fn get_environment_blueprint(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Path((environment_blueprint_id, version)): Path<(String, u32)>,
) -> Result<Json<EnvironmentBlueprint>, (StatusCode, String)> {
    let blueprint = store
        .environment_blueprint(&EnvironmentBlueprintId(environment_blueprint_id), version)
        .await
        .map_err(bad_request)?;
    principal
        .authorize(
            "code.environment_blueprints.get",
            ResourceScope {
                tenant_id: &blueprint.tenant_id,
                organization_id: &blueprint.organization_id,
                owner_user_id: &blueprint.created_by_user_id,
            },
        )
        .map_err(forbidden)?;
    Ok(Json(blueprint))
}

async fn list_environment_blueprints(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Query(mut scope): Query<CatalogScope>,
) -> Result<Json<EnvironmentBlueprintList>, (StatusCode, String)> {
    scope.tenant_id = principal.tenant_id.clone();
    let mut result = store
        .list_environment_blueprints(&scope)
        .await
        .map_err(bad_request)?;
    result.items.retain(|item| {
        principal
            .authorize(
                "code.environment_blueprints.list",
                ResourceScope {
                    tenant_id: &item.tenant_id,
                    organization_id: &item.organization_id,
                    owner_user_id: &item.created_by_user_id,
                },
            )
            .is_ok()
    });
    Ok(Json(result))
}

async fn create_environment(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Json(mut request): Json<CreateEnvironmentRequest>,
) -> Result<Json<Environment>, (StatusCode, String)> {
    request.tenant_id = principal.tenant_id.clone();
    if request.owner_user_id.trim().is_empty() {
        request.owner_user_id = principal.user_id.clone();
    }
    if request.owner_user_id == principal.user_id {
        request.owner_role = principal.role_key.clone();
    }
    principal
        .authorize(
            "code.environments.create",
            ResourceScope {
                tenant_id: &request.tenant_id,
                organization_id: &request.organization_id,
                owner_user_id: &request.owner_user_id,
            },
        )
        .map_err(forbidden)?;
    store
        .create_environment(&request)
        .await
        .map(Json)
        .map_err(bad_request)
}

async fn get_environment(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Path(environment_id): Path<String>,
) -> Result<Json<Environment>, (StatusCode, String)> {
    let environment = store
        .environment(&EnvironmentId(environment_id))
        .await
        .map_err(bad_request)?;
    principal
        .authorize("code.environments.get", environment_scope(&environment))
        .map_err(forbidden)?;
    Ok(Json(environment))
}

async fn list_environments(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Query(mut scope): Query<CatalogScope>,
) -> Result<Json<EnvironmentList>, (StatusCode, String)> {
    scope.tenant_id = principal.tenant_id.clone();
    let mut result = store.list_environments(&scope).await.map_err(bad_request)?;
    result.items.retain(|item| {
        principal
            .authorize("code.environments.list", environment_scope(item))
            .is_ok()
    });
    Ok(Json(result))
}

async fn upsert_session_index(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Json(request): Json<UpsertSessionIndexRequest>,
) -> Result<Json<SessionIndex>, (StatusCode, String)> {
    let workspace = store
        .workspace(&request.workspace_id)
        .await
        .map_err(bad_request)?;
    principal
        .authorize("code.sessions.upsert", workspace_scope(&workspace))
        .map_err(forbidden)?;
    store
        .upsert_session_index(&request)
        .await
        .map(Json)
        .map_err(bad_request)
}

async fn get_session_index(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Path(session_id): Path<String>,
) -> Result<Json<SessionIndex>, (StatusCode, String)> {
    let index = store
        .session_index(&SessionId(session_id))
        .await
        .map_err(bad_request)?;
    principal
        .authorize("code.sessions.get", session_scope(&index))
        .map_err(forbidden)?;
    Ok(Json(index))
}

async fn list_session_index(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Query(mut scope): Query<CatalogScope>,
) -> Result<Json<SessionIndexList>, (StatusCode, String)> {
    scope.tenant_id = principal.tenant_id.clone();
    let mut result = store
        .list_session_index(&scope)
        .await
        .map_err(bad_request)?;
    result.items.retain(|item| {
        principal
            .authorize("code.sessions.list", session_scope(item))
            .is_ok()
    });
    Ok(Json(result))
}

async fn register_node(
    State(store): State<Arc<ControlStore>>,
    Json(request): Json<RegisterNodeRequest>,
) -> Result<Json<RegisterNodeResponse>, (StatusCode, String)> {
    store
        .register_node(&request)
        .await
        .map(Json)
        .map_err(bad_request)
}

async fn heartbeat(
    State(store): State<Arc<ControlStore>>,
    Json(request): Json<NodeHeartbeatRequest>,
) -> Result<Json<NodeHeartbeatResponse>, (StatusCode, String)> {
    store
        .heartbeat(&request)
        .await
        .map(Json)
        .map_err(bad_request)
}

async fn workspace_command(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Json(mut command): Json<WorkspaceCommand>,
) -> Result<Json<WorkspaceCommandResult>, (StatusCode, String)> {
    match &mut command {
        WorkspaceCommand::Create(create) => {
            create.spec.tenant_id = principal.tenant_id.clone();
            create.spec.owner_user_id = principal.user_id.clone();
            create.spec.owner_role = principal.role_key.clone();
            principal
                .authorize("code.workspaces.manage", workspace_spec_scope(&create.spec))
                .map_err(forbidden)?;
        }
        WorkspaceCommand::Get(get) => {
            let workspace = store
                .workspace(&get.workspace_id)
                .await
                .map_err(bad_request)?;
            principal
                .authorize("code.workspaces.manage", workspace_scope(&workspace))
                .map_err(forbidden)?;
        }
        WorkspaceCommand::List(list) => {
            if !(1..=200).contains(&list.limit) {
                return Err((StatusCode::BAD_REQUEST, "limit must be 1-200".to_string()));
            }
            let mut items = store
                .list_workspaces(list.limit)
                .await
                .map_err(bad_request)?;
            items.retain(|workspace| {
                principal
                    .authorize("code.workspaces.manage", workspace_scope(workspace))
                    .is_ok()
            });
            return Ok(Json(WorkspaceCommandResult::WorkspaceList(WorkspaceList {
                items,
                next_cursor: None,
            })));
        }
        WorkspaceCommand::Start(identity)
        | WorkspaceCommand::Stop(identity)
        | WorkspaceCommand::Sleep(identity)
        | WorkspaceCommand::Resume(identity) => {
            let workspace = store
                .workspace(&identity.workspace_id)
                .await
                .map_err(bad_request)?;
            principal
                .authorize("code.workspaces.manage", workspace_scope(&workspace))
                .map_err(forbidden)?;
        }
        WorkspaceCommand::Delete(delete) => {
            let workspace = store
                .workspace(&delete.workspace_id)
                .await
                .map_err(bad_request)?;
            principal
                .authorize("code.workspaces.manage", workspace_scope(&workspace))
                .map_err(forbidden)?;
        }
    }
    store
        .workspace_command(command)
        .await
        .map(Json)
        .map_err(bad_request)
}

async fn resolve_trusted_approval(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Path((workspace_id, approval_id)): Path<(String, String)>,
    Json(request): Json<TrustedApprovalRequest>,
) -> Result<Json<ResolveApprovalResult>, (StatusCode, String)> {
    ensure_path_identity(&workspace_id, &request.workspace_id.0, "Workspace")?;
    ensure_path_identity(&approval_id, &request.command.approval_id.0, "Approval")?;
    let Some(device) = principal.device.as_ref() else {
        return Err((
            StatusCode::FORBIDDEN,
            "Trusted approval requires a signed user device".to_string(),
        ));
    };
    if request.command.device_id != device.device_id || device.trust != ControlDeviceTrust::Trusted
    {
        return Err((
            StatusCode::FORBIDDEN,
            "Trusted approval requires the signed trusted device".to_string(),
        ));
    }
    let workspace = store
        .workspace(&request.workspace_id)
        .await
        .map_err(bad_request)?;
    principal
        .authorize("code.approvals.resolve", workspace_scope(&workspace))
        .map_err(forbidden)?;
    store
        .resolve_trusted_approval(&request, &device.public_key)
        .await
        .map(Json)
        .map_err(bad_request)
}

async fn workspace_connection(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Path(workspace_id): Path<String>,
) -> Result<(HeaderMap, Json<WorkspaceConnection>), (StatusCode, String)> {
    let workspace_id = WorkspaceId(workspace_id);
    let workspace = store.workspace(&workspace_id).await.map_err(bad_request)?;
    principal
        .authorize("code.connections.get", workspace_scope(&workspace))
        .map_err(forbidden)?;
    let connection = store
        .workspace_connection(&workspace_id)
        .await
        .map_err(bad_request)?;
    let mut headers = HeaderMap::new();
    headers.insert(header::CACHE_CONTROL, HeaderValue::from_static("no-store"));
    Ok((headers, Json(connection)))
}

async fn workspace_conversation_context(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Extension(context_signer): Extension<RuntimeConversationSigner>,
    Path(workspace_id): Path<String>,
) -> Result<(HeaderMap, Json<RuntimeConversationAccess>), (StatusCode, String)> {
    let workspace_id = WorkspaceId(workspace_id);
    let workspace = store.workspace(&workspace_id).await.map_err(bad_request)?;
    principal
        .authorize("code.agent.prompt", workspace_scope(&workspace))
        .map_err(forbidden)?;
    let conversation = context_signer
        .issue(
            &principal,
            workspace_id,
            workspace.spec.organization_id.clone(),
        )
        .map_err(bad_request)?;
    let mut headers = HeaderMap::new();
    headers.insert(header::CACHE_CONTROL, HeaderValue::from_static("no-store"));
    Ok((headers, Json(conversation)))
}

async fn create_snapshot(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Path(workspace_id): Path<String>,
    Json(request): Json<CreateWorkspaceSnapshotRequest>,
) -> Result<Json<SnapshotCommandAccepted>, (StatusCode, String)> {
    ensure_path_identity(&workspace_id, &request.workspace_id.0, "Workspace")?;
    let workspace = store
        .workspace(&request.workspace_id)
        .await
        .map_err(bad_request)?;
    principal
        .authorize("code.snapshots.create", workspace_scope(&workspace))
        .map_err(forbidden)?;
    store
        .create_snapshot(request)
        .await
        .map(Json)
        .map_err(bad_request)
}

async fn delete_snapshot(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Path((workspace_id, snapshot_id)): Path<(String, String)>,
    Json(request): Json<DeleteWorkspaceSnapshotRequest>,
) -> Result<Json<SnapshotCommandAccepted>, (StatusCode, String)> {
    ensure_path_identity(&workspace_id, &request.workspace_id.0, "Workspace")?;
    ensure_path_identity(&snapshot_id, &request.snapshot_id.0, "Snapshot")?;
    let workspace = store
        .workspace(&request.workspace_id)
        .await
        .map_err(bad_request)?;
    principal
        .authorize("code.snapshots.delete", workspace_scope(&workspace))
        .map_err(forbidden)?;
    store
        .delete_snapshot(request)
        .await
        .map(Json)
        .map_err(bad_request)
}

async fn list_snapshots(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Path(workspace_id): Path<String>,
) -> Result<Json<SnapshotList>, (StatusCode, String)> {
    let workspace_id = WorkspaceId(workspace_id);
    let workspace = store.workspace(&workspace_id).await.map_err(bad_request)?;
    principal
        .authorize("code.snapshots.list", workspace_scope(&workspace))
        .map_err(forbidden)?;
    store
        .list_snapshots(&workspace_id)
        .await
        .map(Json)
        .map_err(bad_request)
}

async fn get_snapshot(
    State(store): State<Arc<ControlStore>>,
    Extension(principal): Extension<ControlPrincipalContext>,
    Path((workspace_id, snapshot_id)): Path<(String, String)>,
) -> Result<Json<Snapshot>, (StatusCode, String)> {
    let workspace_id = WorkspaceId(workspace_id);
    let workspace = store.workspace(&workspace_id).await.map_err(bad_request)?;
    principal
        .authorize("code.snapshots.get", workspace_scope(&workspace))
        .map_err(forbidden)?;
    store
        .snapshot(&workspace_id, &SnapshotId(snapshot_id))
        .await
        .map(Json)
        .map_err(bad_request)
}

fn ensure_path_identity(
    path_value: &str,
    request_value: &str,
    kind: &str,
) -> Result<(), (StatusCode, String)> {
    if path_value == request_value {
        Ok(())
    } else {
        Err((
            StatusCode::BAD_REQUEST,
            format!("{kind} path does not match request body"),
        ))
    }
}

fn principal_scope(principal: &ControlPrincipalContext) -> ResourceScope<'_> {
    ResourceScope {
        tenant_id: &principal.tenant_id,
        organization_id: &principal.organization_id,
        owner_user_id: &principal.user_id,
    }
}

fn workspace_spec_scope(spec: &WorkspaceSpec) -> ResourceScope<'_> {
    ResourceScope {
        tenant_id: &spec.tenant_id,
        organization_id: &spec.organization_id,
        owner_user_id: &spec.owner_user_id,
    }
}

fn workspace_scope(workspace: &Workspace) -> ResourceScope<'_> {
    workspace_spec_scope(&workspace.spec)
}

fn environment_scope(environment: &Environment) -> ResourceScope<'_> {
    ResourceScope {
        tenant_id: &environment.tenant_id,
        organization_id: &environment.organization_id,
        owner_user_id: &environment.owner_user_id,
    }
}

fn session_scope(session: &SessionIndex) -> ResourceScope<'_> {
    ResourceScope {
        tenant_id: &session.tenant_id,
        organization_id: &session.organization_id,
        owner_user_id: &session.owner_user_id,
    }
}

fn bad_request(error: impl std::fmt::Display) -> (StatusCode, String) {
    (StatusCode::BAD_REQUEST, error.to_string())
}

fn forbidden(error: impl std::fmt::Display) -> (StatusCode, String) {
    (StatusCode::FORBIDDEN, error.to_string())
}
