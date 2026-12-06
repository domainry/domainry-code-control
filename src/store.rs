use anyhow::{Context, Result, ensure};
use domainry_code_protocol::{
    CommandId, ControlConfiguration, CreateRuntimeCommand, CreateSnapshotCommand,
    CreateWorkspaceSnapshotRequest, DeleteSnapshotCommand, DeleteWorkspaceSnapshotRequest, LeaseId,
    NodeCommand, NodeHeartbeatRequest, NodeHeartbeatResponse, NodeId, NodeList, NodePlacement,
    NodeStatus, NodeSummary, OciImage, PROTOCOL_MAJOR, PROTOCOL_MINOR, PROTOCOL_PATCH,
    ProtocolVersion, RegisterNodeRequest, RegisterNodeResponse, ResolveApprovalResult,
    RuntimeCodingAgentRoute, RuntimeId, RuntimeLaunchPolicy, RuntimeLease, RuntimeLifecycleCommand,
    RuntimeRepositorySource, RuntimeStatus, RuntimeUsageScope, SafeCheckpoint, Snapshot,
    SnapshotCommand, SnapshotCommandAccepted, SnapshotList, SnapshotStatus, StartRuntimeCommand,
    StopRuntimeCommand, TrustedApprovalRequest, UnixMillis, Workspace, WorkspaceCommand,
    WorkspaceCommandAccepted, WorkspaceCommandResult, WorkspaceConnection, WorkspaceId,
    WorkspaceList, WorkspaceStatus,
};
use sqlx::sqlite::{SqliteConnectOptions, SqlitePoolOptions};
use sqlx::{Row, Sqlite, SqlitePool, Transaction};
use std::path::PathBuf;

const HEARTBEAT_INTERVAL_SECONDS: u32 = 15;
const LEASE_DURATION_MILLIS: i64 = 24 * 60 * 60 * 1000;
const NODE_OFFLINE_AFTER_MILLIS: i64 = 3 * HEARTBEAT_INTERVAL_SECONDS as i64 * 1000;
const HARD_VOLUME_QUOTA_LABEL: &str = "domainry.io/workspace-volume-hard-quota";

pub struct ControlStore {
    pub(crate) pool: SqlitePool,
    pub(crate) runtime_image: OciImage,
    http: reqwest::Client,
    relay: Option<crate::relay::RelayIssuer>,
    model: crate::model::ModelResolver,
    node_enrollment: crate::identity::NodeEnrollmentVerifier,
}

impl ControlStore {
    pub async fn open(
        data_dir: PathBuf,
        runtime_image: OciImage,
        relay: Option<crate::relay::RelayIssuer>,
        model: crate::model::ModelResolver,
        node_enrollment: crate::identity::NodeEnrollmentVerifier,
    ) -> Result<Self> {
        std::fs::create_dir_all(&data_dir)?;
        let options = SqliteConnectOptions::new()
            .filename(data_dir.join("control.db"))
            .create_if_missing(true)
            .foreign_keys(true)
            .journal_mode(sqlx::sqlite::SqliteJournalMode::Wal)
            .busy_timeout(std::time::Duration::from_secs(30));
        let pool = SqlitePoolOptions::new()
            .max_connections(5)
            .connect_with(options)
            .await?;
        let store = Self {
            pool,
            runtime_image,
            http: reqwest::Client::builder()
                .connect_timeout(std::time::Duration::from_secs(5))
                .timeout(std::time::Duration::from_secs(30))
                .build()?,
            relay,
            model,
            node_enrollment,
        };
        store.create_schema().await?;
        Ok(store)
    }

    pub fn configuration(&self) -> ControlConfiguration {
        ControlConfiguration {
            protocol_version: ProtocolVersion {
                major: PROTOCOL_MAJOR,
                minor: PROTOCOL_MINOR,
                patch: PROTOCOL_PATCH,
            },
            runtime_image: self.runtime_image.clone(),
        }
    }

    pub async fn list_nodes(&self) -> Result<NodeList> {
        let rows = sqlx::query(
            "SELECT registration_json, status, last_seen_at FROM nodes ORDER BY node_id",
        )
        .fetch_all(&self.pool)
        .await?;
        let items = rows
            .into_iter()
            .map(|row| {
                let registration: RegisterNodeRequest =
                    serde_json::from_str(&row.get::<String, _>("registration_json"))?;
                Ok(NodeSummary {
                    node_id: registration.node_id,
                    display_name: registration.display_name,
                    placement: registration.placement,
                    status: parse_node_status(&row.get::<String, _>("status"))?,
                    capabilities: registration.capabilities,
                    last_seen_at: UnixMillis(row.get("last_seen_at")),
                })
            })
            .collect::<Result<Vec<_>>>()?;
        Ok(NodeList { items })
    }

    async fn create_schema(&self) -> Result<()> {
        let mut tx = self.pool.begin().await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS nodes (
                node_id TEXT PRIMARY KEY,
                public_key TEXT NOT NULL,
                registration_json TEXT NOT NULL,
                registration_issued_at INTEGER NOT NULL,
                status TEXT NOT NULL,
                heartbeat_sequence INTEGER NOT NULL DEFAULT 0,
                last_seen_at INTEGER NOT NULL
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS workspaces (
                workspace_id TEXT PRIMARY KEY,
                workspace_json TEXT NOT NULL,
                fencing_token INTEGER NOT NULL DEFAULT 0
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS node_commands (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                node_id TEXT NOT NULL REFERENCES nodes(node_id) ON DELETE CASCADE,
                command_json TEXT NOT NULL,
                delivered_sequence INTEGER
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            "CREATE INDEX IF NOT EXISTS idx_node_commands_delivery ON node_commands(node_id, delivered_sequence, id)",
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS runtime_routes (
                workspace_id TEXT PRIMARY KEY REFERENCES workspaces(workspace_id) ON DELETE CASCADE,
                runtime_id TEXT NOT NULL,
                node_id TEXT NOT NULL,
                endpoint TEXT NOT NULL,
                control_endpoint TEXT NOT NULL,
                access_token TEXT NOT NULL,
                expires_at INTEGER NOT NULL,
                control_access_token TEXT NOT NULL,
                control_expires_at INTEGER NOT NULL,
                active_runs INTEGER,
                updated_at INTEGER NOT NULL
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS workspace_commands (
                command_id TEXT PRIMARY KEY,
                workspace_id TEXT NOT NULL,
                request_json TEXT NOT NULL,
                response_json TEXT NOT NULL,
                created_at INTEGER NOT NULL
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS workspace_checkpoints (
                workspace_id TEXT PRIMARY KEY REFERENCES workspaces(workspace_id) ON DELETE CASCADE,
                checkpoint_json TEXT NOT NULL,
                updated_at INTEGER NOT NULL
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS snapshots (
                snapshot_id TEXT PRIMARY KEY,
                workspace_id TEXT NOT NULL REFERENCES workspaces(workspace_id) ON DELETE CASCADE,
                snapshot_json TEXT NOT NULL
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS snapshot_commands (
                command_id TEXT PRIMARY KEY,
                workspace_id TEXT NOT NULL,
                request_json TEXT NOT NULL,
                response_json TEXT NOT NULL,
                created_at INTEGER NOT NULL
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS git_provider_connections (
                git_provider_connection_id TEXT PRIMARY KEY,
                tenant_id TEXT NOT NULL,
                organization_id TEXT NOT NULL,
                connection_json TEXT NOT NULL
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            "CREATE INDEX IF NOT EXISTS idx_git_provider_connections_scope ON git_provider_connections(tenant_id, organization_id, git_provider_connection_id)",
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS repository_bindings (
                repository_binding_id TEXT PRIMARY KEY,
                tenant_id TEXT NOT NULL,
                organization_id TEXT NOT NULL,
                binding_json TEXT NOT NULL
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            "CREATE INDEX IF NOT EXISTS idx_repository_bindings_scope ON repository_bindings(tenant_id, organization_id, repository_binding_id)",
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS environment_blueprints (
                environment_blueprint_id TEXT NOT NULL,
                version INTEGER NOT NULL,
                tenant_id TEXT NOT NULL,
                organization_id TEXT NOT NULL,
                blueprint_json TEXT NOT NULL,
                PRIMARY KEY (environment_blueprint_id, version)
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            "CREATE INDEX IF NOT EXISTS idx_environment_blueprints_scope ON environment_blueprints(tenant_id, organization_id, environment_blueprint_id, version)",
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS environments (
                environment_id TEXT PRIMARY KEY,
                workspace_id TEXT NOT NULL UNIQUE REFERENCES workspaces(workspace_id) ON DELETE CASCADE,
                tenant_id TEXT NOT NULL,
                organization_id TEXT NOT NULL,
                repository_binding_id TEXT NOT NULL,
                owner_user_id TEXT NOT NULL,
                environment_json TEXT NOT NULL
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            "CREATE INDEX IF NOT EXISTS idx_environments_scope ON environments(tenant_id, organization_id, environment_id)",
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            "CREATE INDEX IF NOT EXISTS idx_environments_repository_owner ON environments(repository_binding_id, owner_user_id, environment_id)",
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS session_index (
                session_id TEXT PRIMARY KEY,
                workspace_id TEXT NOT NULL REFERENCES workspaces(workspace_id) ON DELETE CASCADE,
                tenant_id TEXT NOT NULL,
                organization_id TEXT NOT NULL,
                index_json TEXT NOT NULL
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            r#"
            CREATE TABLE IF NOT EXISTS console_request_nonces (
                request_id TEXT PRIMARY KEY,
                expires_at INTEGER NOT NULL
            )
            "#,
        )
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            "CREATE INDEX IF NOT EXISTS idx_session_index_scope ON session_index(tenant_id, organization_id, session_id)",
        )
        .execute(&mut *tx)
        .await?;
        tx.commit().await?;
        Ok(())
    }

    pub async fn register_node(
        &self,
        request: &RegisterNodeRequest,
    ) -> Result<RegisterNodeResponse> {
        ensure!(
            request.protocol_version.major == PROTOCOL_MAJOR
                && request.protocol_version.minor >= PROTOCOL_MINOR,
            "Node protocol version is incompatible"
        );
        let now = now();
        let mut tx = self.pool.begin_with("BEGIN IMMEDIATE").await?;
        let registered =
            sqlx::query("SELECT public_key, registration_issued_at FROM nodes WHERE node_id = ?")
                .bind(&request.node_id.0)
                .fetch_optional(&mut *tx)
                .await?;
        let registered_public_key = registered
            .as_ref()
            .map(|row| row.get::<String, _>("public_key"));
        let registered_issued_at = registered
            .as_ref()
            .map(|row| UnixMillis(row.get::<i64, _>("registration_issued_at")));
        let registration_issued_at = crate::identity::verify_registration(
            request,
            registered_public_key.as_deref(),
            registered_issued_at,
            now,
            &self.node_enrollment,
        )?;
        let mut stored_registration = request.clone();
        stored_registration.authentication = None;
        stored_registration.enrollment = None;
        sqlx::query(
            r#"
            INSERT INTO nodes (node_id, public_key, registration_json, registration_issued_at, status, last_seen_at)
            VALUES (?, ?, ?, ?, 'online', ?)
            ON CONFLICT(node_id) DO UPDATE SET
                registration_json = excluded.registration_json,
                registration_issued_at = excluded.registration_issued_at,
                status = excluded.status,
                heartbeat_sequence = 0,
                last_seen_at = excluded.last_seen_at
            "#,
        )
        .bind(&request.node_id.0)
        .bind(&request.public_key)
        .bind(serde_json::to_string(&stored_registration)?)
        .bind(registration_issued_at.0)
        .bind(now.0)
        .execute(&mut *tx)
        .await?;
        sqlx::query("UPDATE node_commands SET delivered_sequence = NULL WHERE node_id = ?")
            .bind(&request.node_id.0)
            .execute(&mut *tx)
            .await?;
        tx.commit().await?;
        Ok(RegisterNodeResponse {
            node_id: request.node_id.clone(),
            heartbeat_interval_seconds: HEARTBEAT_INTERVAL_SECONDS,
            accepted_protocol_version: domainry_code_protocol::ProtocolVersion {
                major: PROTOCOL_MAJOR,
                minor: PROTOCOL_MINOR,
                patch: PROTOCOL_PATCH,
            },
            registered_at: now,
            relay: self
                .relay
                .as_ref()
                .map(|relay| relay.issue_node(&request.node_id, now))
                .transpose()?,
        })
    }

    pub async fn heartbeat(&self, request: &NodeHeartbeatRequest) -> Result<NodeHeartbeatResponse> {
        let sequence = i64::try_from(request.sequence).context("heartbeat sequence overflow")?;
        let observed_at = now();
        let mut tx = self.pool.begin_with("BEGIN IMMEDIATE").await?;
        let registered_public_key =
            sqlx::query_scalar::<_, String>("SELECT public_key FROM nodes WHERE node_id = ?")
                .bind(&request.node_id.0)
                .fetch_optional(&mut *tx)
                .await?
                .context("Node is unknown")?;
        crate::identity::verify_heartbeat(request, &registered_public_key, observed_at)?;
        let updated = sqlx::query(
            "UPDATE nodes SET status = ?, heartbeat_sequence = ?, last_seen_at = ?, registration_json = json_set(registration_json, '$.capabilities', json(?)) WHERE node_id = ? AND heartbeat_sequence <= ?",
        )
        .bind(status_text(request.status))
        .bind(sequence)
        .bind(observed_at.0)
        .bind(serde_json::to_string(&request.capabilities)?)
        .bind(&request.node_id.0)
        .bind(sequence)
        .execute(&mut *tx)
        .await?;
        ensure!(
            updated.rows_affected() == 1,
            "Node is unknown or heartbeat is stale"
        );

        let acknowledged_rows = sqlx::query(
            "SELECT command_json FROM node_commands WHERE node_id = ? AND delivered_sequence IS NOT NULL AND delivered_sequence < ? ORDER BY id",
        )
        .bind(&request.node_id.0)
        .bind(sequence)
        .fetch_all(&mut *tx)
        .await?;
        for row in acknowledged_rows {
            let command: NodeCommand = serde_json::from_str(&row.get::<String, _>("command_json"))?;
            if let NodeCommand::Runtime(RuntimeLifecycleCommand::Delete(command)) = command {
                let workspace_json = sqlx::query_scalar::<_, String>(
                    "SELECT workspace_json FROM workspaces WHERE workspace_id = ?",
                )
                .bind(&command.lease.workspace_id.0)
                .fetch_optional(&mut *tx)
                .await?;
                if let Some(workspace_json) = workspace_json {
                    let workspace: Workspace = serde_json::from_str(&workspace_json)?;
                    if workspace.status == WorkspaceStatus::Deleting
                        && workspace.active_runtime_id.as_ref() == Some(&command.lease.runtime_id)
                    {
                        sqlx::query("DELETE FROM workspaces WHERE workspace_id = ?")
                            .bind(&workspace.workspace_id.0)
                            .execute(&mut *tx)
                            .await?;
                    }
                }
            }
        }

        for observation in &request.observed_runtimes {
            ensure!(
                observation.runtime.node_id == request.node_id
                    && observation.runtime.lease.node_id == request.node_id,
                "Runtime observation belongs to another Node"
            );
            let workspace_json = sqlx::query_scalar::<_, String>(
                "SELECT workspace_json FROM workspaces WHERE workspace_id = ?",
            )
            .bind(&observation.runtime.workspace_id.0)
            .fetch_optional(&mut *tx)
            .await?;
            let Some(workspace_json) = workspace_json else {
                continue;
            };
            let mut workspace: Workspace = serde_json::from_str(&workspace_json)?;
            if workspace.assigned_node_id.as_ref() != Some(&request.node_id)
                || workspace.active_runtime_id.as_ref() != Some(&observation.runtime.runtime_id)
            {
                continue;
            }
            if let Some(checkpoint) = &observation.safe_checkpoint {
                sqlx::query(
                    r#"
                    INSERT INTO workspace_checkpoints (workspace_id, checkpoint_json, updated_at)
                    VALUES (?, ?, ?)
                    ON CONFLICT(workspace_id) DO UPDATE SET
                        checkpoint_json = excluded.checkpoint_json,
                        updated_at = excluded.updated_at
                    "#,
                )
                .bind(&workspace.workspace_id.0)
                .bind(serde_json::to_string(checkpoint)?)
                .bind(observed_at.0)
                .execute(&mut *tx)
                .await?;
            }
            let observed_status =
                observed_workspace_status(workspace.status, observation.runtime.status);
            if workspace.status != observed_status {
                workspace.status = observed_status;
                workspace.updated_at = observed_at;
                sqlx::query("UPDATE workspaces SET workspace_json = ? WHERE workspace_id = ?")
                    .bind(serde_json::to_string(&workspace)?)
                    .bind(&workspace.workspace_id.0)
                    .execute(&mut *tx)
                    .await?;
            }

            if workspace.status == WorkspaceStatus::Ready {
                if let (
                    Some(endpoint),
                    Some(control_endpoint),
                    Some(access),
                    Some(control_access),
                ) = (
                    &observation.endpoint,
                    &observation.control_endpoint,
                    &observation.access,
                    &observation.control_access,
                ) {
                    ensure!(!endpoint.trim().is_empty(), "Runtime endpoint is empty");
                    ensure!(
                        !control_endpoint.trim().is_empty(),
                        "Runtime Control endpoint is empty"
                    );
                    ensure!(
                        !access.token.trim().is_empty() && access.expires_at.0 > observed_at.0,
                        "Runtime access token is invalid or expired"
                    );
                    ensure!(
                        !control_access.token.trim().is_empty()
                            && control_access.expires_at.0 > observed_at.0,
                        "Runtime Control token is invalid or expired"
                    );
                    sqlx::query(
                        r#"
                        INSERT INTO runtime_routes (
                            workspace_id, runtime_id, node_id, endpoint, control_endpoint,
                            access_token, expires_at, control_access_token,
                            control_expires_at, active_runs, updated_at
                        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
                        ON CONFLICT(workspace_id) DO UPDATE SET
                            runtime_id = excluded.runtime_id,
                            node_id = excluded.node_id,
                            endpoint = excluded.endpoint,
                            control_endpoint = excluded.control_endpoint,
                            access_token = excluded.access_token,
                            expires_at = excluded.expires_at,
                            control_access_token = excluded.control_access_token,
                            control_expires_at = excluded.control_expires_at,
                            active_runs = excluded.active_runs,
                            updated_at = excluded.updated_at
                        "#,
                    )
                    .bind(&workspace.workspace_id.0)
                    .bind(&observation.runtime.runtime_id.0)
                    .bind(&request.node_id.0)
                    .bind(endpoint)
                    .bind(control_endpoint)
                    .bind(&access.token)
                    .bind(access.expires_at.0)
                    .bind(&control_access.token)
                    .bind(control_access.expires_at.0)
                    .bind(observation.active_runs.map(i64::from))
                    .bind(observed_at.0)
                    .execute(&mut *tx)
                    .await?;
                } else {
                    sqlx::query("DELETE FROM runtime_routes WHERE workspace_id = ?")
                        .bind(&workspace.workspace_id.0)
                        .execute(&mut *tx)
                        .await?;
                }
            } else {
                sqlx::query("DELETE FROM runtime_routes WHERE workspace_id = ?")
                    .bind(&workspace.workspace_id.0)
                    .execute(&mut *tx)
                    .await?;
            }
        }

        for snapshot in &request.observed_snapshots {
            ensure!(
                snapshot.source_node_id == request.node_id,
                "Snapshot observation belongs to another Node"
            );
            let assigned_node_id = sqlx::query_scalar::<_, String>(
                "SELECT json_extract(workspace_json, '$.assignedNodeId') FROM workspaces WHERE workspace_id = ?",
            )
            .bind(&snapshot.workspace_id.0)
            .fetch_optional(&mut *tx)
            .await?;
            if assigned_node_id.as_deref() != Some(request.node_id.0.as_str()) {
                continue;
            }
            let updated = sqlx::query(
                r#"
                INSERT INTO snapshots (snapshot_id, workspace_id, snapshot_json)
                VALUES (?, ?, ?)
                ON CONFLICT(snapshot_id) DO UPDATE SET
                    snapshot_json = excluded.snapshot_json
                WHERE snapshots.workspace_id = excluded.workspace_id
                "#,
            )
            .bind(&snapshot.snapshot_id.0)
            .bind(&snapshot.workspace_id.0)
            .bind(serde_json::to_string(snapshot)?)
            .execute(&mut *tx)
            .await?;
            ensure!(
                updated.rows_affected() == 1,
                "snapshot_id belongs to another Workspace"
            );
        }

        sqlx::query(
            "DELETE FROM node_commands WHERE node_id = ? AND delivered_sequence IS NOT NULL AND delivered_sequence < ?",
        )
        .bind(&request.node_id.0)
        .bind(sequence)
        .execute(&mut *tx)
        .await?;
        sqlx::query(
            "UPDATE node_commands SET delivered_sequence = ? WHERE node_id = ? AND delivered_sequence IS NULL",
        )
        .bind(sequence)
        .bind(&request.node_id.0)
        .execute(&mut *tx)
        .await?;
        let rows = sqlx::query(
            "SELECT command_json FROM node_commands WHERE node_id = ? AND delivered_sequence = ? ORDER BY id",
        )
        .bind(&request.node_id.0)
        .bind(sequence)
        .fetch_all(&mut *tx)
        .await?;
        let commands = rows
            .into_iter()
            .map(|row| serde_json::from_str(&row.get::<String, _>("command_json")))
            .collect::<Result<Vec<NodeCommand>, _>>()?;
        tx.commit().await?;
        Ok(NodeHeartbeatResponse {
            acknowledged_sequence: request.sequence,
            acknowledged_at: now(),
            commands,
            relay: self
                .relay
                .as_ref()
                .map(|relay| relay.issue_node(&request.node_id, now()))
                .transpose()?,
        })
    }

    pub async fn workspace_connection(
        &self,
        workspace_id: &WorkspaceId,
    ) -> Result<WorkspaceConnection> {
        let row = sqlx::query(
            r#"
            SELECT runtime_id, node_id, endpoint, access_token, expires_at
            FROM runtime_routes
            WHERE workspace_id = ? AND expires_at > ?
            "#,
        )
        .bind(&workspace_id.0)
        .bind(now().0)
        .fetch_optional(&self.pool)
        .await?
        .context("Workspace Runtime is not ready or its route has expired")?;
        let runtime_id = RuntimeId(row.try_get("runtime_id")?);
        let node_id = NodeId(row.try_get("node_id")?);
        let expires_at = UnixMillis(row.try_get("expires_at")?);
        Ok(WorkspaceConnection {
            workspace_id: workspace_id.clone(),
            runtime_id: runtime_id.clone(),
            node_id: node_id.clone(),
            endpoint: row.try_get("endpoint")?,
            access: domainry_code_protocol::RuntimeAccess {
                token: row.try_get("access_token")?,
                expires_at,
            },
            relay: self
                .relay
                .as_ref()
                .map(|relay| relay.issue_client(&node_id, workspace_id, &runtime_id, expires_at))
                .transpose()?,
        })
    }

    pub async fn resolve_trusted_approval(
        &self,
        request: &TrustedApprovalRequest,
        device_public_key: &str,
    ) -> Result<ResolveApprovalResult> {
        ensure_identity(&request.workspace_id.0, "workspace_id")?;
        ensure_identity(&request.command.approval_id.0, "approval_id")?;
        ensure_identity(&request.command.device_id.0, "device_id")?;
        crate::identity::verify_trusted_approval(request, device_public_key, now())?;

        let route = sqlx::query(
            r#"
            SELECT control_endpoint, control_access_token
            FROM runtime_routes
            WHERE workspace_id = ? AND control_expires_at > ?
            "#,
        )
        .bind(&request.workspace_id.0)
        .bind(now().0)
        .fetch_optional(&self.pool)
        .await?
        .context("Workspace Runtime Control route is unavailable")?;
        let endpoint = route.get::<String, _>("control_endpoint");
        let url = format!(
            "{}/domainry/v1/approvals/{}/resolve",
            endpoint.trim_end_matches('/'),
            request.command.approval_id.0
        );
        let response = self
            .http
            .post(url)
            .header(
                "X-Domainry-Control-Token",
                route.get::<String, _>("control_access_token"),
            )
            .json(&request.command)
            .send()
            .await?;
        let status = response.status();
        let body = response.bytes().await?;
        ensure!(
            status.is_success(),
            "Workspace Runtime rejected trusted approval with {status}: {}",
            String::from_utf8_lossy(&body)
        );
        Ok(serde_json::from_slice(&body)?)
    }

    pub async fn reconcile_offline_nodes(&self) -> Result<()> {
        let cutoff = now().0 - NODE_OFFLINE_AFTER_MILLIS;
        let mut tx = self.pool.begin_with("BEGIN IMMEDIATE").await?;
        let nodes = sqlx::query(
            "SELECT node_id, registration_json FROM nodes WHERE status NOT IN ('offline', 'sleeping') AND last_seen_at < ?",
        )
        .bind(cutoff)
        .fetch_all(&mut *tx)
        .await?;
        if nodes.is_empty() {
            tx.commit().await?;
            return Ok(());
        }
        for node in nodes {
            let node_id = node.get::<String, _>("node_id");
            let registration: RegisterNodeRequest =
                serde_json::from_str(&node.get::<String, _>("registration_json"))?;
            let status = if matches!(registration.placement, NodePlacement::Local { .. }) {
                "sleeping"
            } else {
                "offline"
            };
            sqlx::query("UPDATE nodes SET status = ? WHERE node_id = ?")
                .bind(status)
                .bind(&node_id)
                .execute(&mut *tx)
                .await?;
            let rows = sqlx::query_scalar::<_, String>(
                "SELECT workspace_json FROM workspaces ORDER BY workspace_id",
            )
            .fetch_all(&mut *tx)
            .await?;
            for json in rows {
                let mut workspace: Workspace = serde_json::from_str(&json)?;
                if workspace.assigned_node_id.as_ref().map(|id| &id.0) != Some(&node_id)
                    || matches!(
                        workspace.status,
                        WorkspaceStatus::Stopped
                            | WorkspaceStatus::Sleeping
                            | WorkspaceStatus::Deleting
                    )
                {
                    continue;
                }
                workspace.status = WorkspaceStatus::Unavailable;
                workspace.updated_at = now();
                sqlx::query("UPDATE workspaces SET workspace_json = ? WHERE workspace_id = ?")
                    .bind(serde_json::to_string(&workspace)?)
                    .bind(&workspace.workspace_id.0)
                    .execute(&mut *tx)
                    .await?;
                sqlx::query("DELETE FROM runtime_routes WHERE workspace_id = ?")
                    .bind(&workspace.workspace_id.0)
                    .execute(&mut *tx)
                    .await?;
            }
        }
        tx.commit().await?;
        Ok(())
    }

    pub async fn workspace_command(
        &self,
        command: WorkspaceCommand,
    ) -> Result<WorkspaceCommandResult> {
        let request_json = serde_json::to_string(&command)?;
        if let Some((command_id, workspace_id)) = workspace_command_identity(&command) {
            if let Some(row) = sqlx::query(
                "SELECT workspace_id, request_json, response_json FROM workspace_commands WHERE command_id = ?",
            )
            .bind(&command_id.0)
            .fetch_optional(&self.pool)
            .await?
            {
                ensure!(
                    row.get::<String, _>("workspace_id") == workspace_id.0
                        && row.get::<String, _>("request_json") == request_json,
                    "command_id was already used for a different Workspace command"
                );
                let response = row.get::<String, _>("response_json");
                return Ok(serde_json::from_str(&response)?);
            }
        }
        match command {
            WorkspaceCommand::Create(command) => {
                let mut tx = self.pool.begin_with("BEGIN IMMEDIATE").await?;
                if let Some(result) = Self::recorded_workspace_command_in_tx(
                    &mut tx,
                    &command.command_id,
                    &command.workspace_id,
                    &request_json,
                )
                .await?
                {
                    tx.commit().await?;
                    return Ok(result);
                }
                let mut spec = command.spec;
                ensure!(
                    !spec.display_name.trim().is_empty()
                        && !spec.tenant_id.trim().is_empty()
                        && !spec.owner_user_id.trim().is_empty()
                        && !spec.owner_role.trim().is_empty(),
                    "Workspace identity and display name are required"
                );
                spec.runtime.image = self.runtime_image.clone();
                let node_id = Self::select_node_in_tx(
                    &mut tx,
                    command.preferred_node_id.as_ref(),
                    spec.runtime.resources.workspace_disk_bytes > 0,
                )
                .await?;
                let now = now();
                let workspace = Workspace {
                    workspace_id: command.workspace_id.clone(),
                    spec,
                    status: WorkspaceStatus::Pending,
                    assigned_node_id: node_id,
                    active_runtime_id: None,
                    created_at: now,
                    updated_at: now,
                };
                sqlx::query("INSERT INTO workspaces (workspace_id, workspace_json) VALUES (?, ?)")
                    .bind(&workspace.workspace_id.0)
                    .bind(serde_json::to_string(&workspace)?)
                    .execute(&mut *tx)
                    .await?;
                let result = WorkspaceCommandResult::Workspace(workspace);
                Self::record_workspace_command_in_tx(
                    &mut tx,
                    &command.command_id,
                    &command.workspace_id,
                    &request_json,
                    &result,
                )
                .await?;
                tx.commit().await?;
                Ok(result)
            }
            WorkspaceCommand::Start(command) | WorkspaceCommand::Resume(command) => {
                self.start_workspace(command.command_id, &command.workspace_id, &request_json)
                    .await
            }
            WorkspaceCommand::Stop(command) => {
                self.stop_workspace(
                    command.command_id,
                    &command.workspace_id,
                    WorkspaceStatus::Stopping,
                    "workspace stopped",
                    &request_json,
                )
                .await
            }
            WorkspaceCommand::Sleep(command) => {
                self.ensure_workspace_can_sleep(&command.workspace_id)
                    .await?;
                self.stop_workspace(
                    command.command_id,
                    &command.workspace_id,
                    WorkspaceStatus::Sleeping,
                    "workspace sleeping",
                    &request_json,
                )
                .await
            }
            WorkspaceCommand::Delete(command) => {
                ensure!(
                    !command.delete_volume,
                    "volume deletion requires an explicit Node storage command"
                );
                self.delete_workspace(command.command_id, &command.workspace_id, &request_json)
                    .await
            }
            WorkspaceCommand::Get(request) => Ok(WorkspaceCommandResult::Workspace(
                self.workspace(&request.workspace_id).await?,
            )),
            WorkspaceCommand::List(request) => {
                ensure!((1..=200).contains(&request.limit), "limit must be 1-200");
                let items = self.list_workspaces(request.limit).await?;
                Ok(WorkspaceCommandResult::WorkspaceList(WorkspaceList {
                    items,
                    next_cursor: None,
                }))
            }
        }
    }

    async fn start_workspace(
        &self,
        command_id: CommandId,
        workspace_id: &WorkspaceId,
        request_json: &str,
    ) -> Result<WorkspaceCommandResult> {
        let route_workspace = self.workspace(workspace_id).await?;
        let model_route = self.model.resolve(&route_workspace).await?;
        let repository_credential_secret_id = self
            .repository_credential_secret_id(&route_workspace)
            .await?;
        let mut tx = self.pool.begin_with("BEGIN IMMEDIATE").await?;
        if let Some(result) =
            Self::recorded_workspace_command_in_tx(&mut tx, &command_id, workspace_id, request_json)
                .await?
        {
            tx.commit().await?;
            return Ok(result);
        }
        let mut workspace = Self::workspace_in_tx(&mut tx, workspace_id).await?;
        ensure!(
            matches!(
                workspace.status,
                WorkspaceStatus::Pending
                    | WorkspaceStatus::Stopped
                    | WorkspaceStatus::Sleeping
                    | WorkspaceStatus::Unavailable
                    | WorkspaceStatus::Failed
            ),
            "Workspace cannot start from its current state"
        );
        let hard_quota_required = workspace.spec.runtime.resources.workspace_disk_bytes > 0;
        let node_id = Self::select_node_in_tx(
            &mut tx,
            workspace.assigned_node_id.as_ref(),
            hard_quota_required,
        )
        .await?
        .with_context(|| {
            if hard_quota_required {
                "no online Node with a hard-quota Workspace volume driver is available"
            } else {
                "no online Node is available"
            }
        })?;
        let runtime_id = workspace
            .active_runtime_id
            .clone()
            .unwrap_or_else(|| RuntimeId(format!("runtime_{}", uuid::Uuid::now_v7())));
        workspace.spec.runtime.image = self.runtime_image.clone();
        let lease =
            Self::next_lease_in_tx(&mut tx, workspace_id, runtime_id.clone(), node_id.clone())
                .await?;
        Self::enqueue_in_tx(
            &mut tx,
            &node_id,
            NodeCommand::Runtime(RuntimeLifecycleCommand::Create(CreateRuntimeCommand {
                command_id: CommandId(format!("{}_create", command_id.0)),
                spec: workspace.spec.runtime.clone(),
                lease: lease.clone(),
            })),
        )
        .await?;
        Self::enqueue_in_tx(
            &mut tx,
            &node_id,
            NodeCommand::Runtime(RuntimeLifecycleCommand::Start(StartRuntimeCommand {
                command_id: command_id.clone(),
                lease,
                launch: RuntimeLaunchPolicy {
                    coding_agent: RuntimeCodingAgentRoute {
                        provider: workspace.spec.coding_agent_provider.clone(),
                        mode: workspace.spec.coding_agent_mode,
                    },
                    usage: RuntimeUsageScope {
                        tenant_id: workspace.spec.tenant_id.clone(),
                        organization_id: workspace.spec.organization_id.clone(),
                        user_id: workspace.spec.owner_user_id.clone(),
                        role: workspace.spec.owner_role.clone(),
                        workspace_id: workspace.workspace_id.clone(),
                        model_id: model_route.model_id.clone(),
                    },
                    model: model_route,
                    repository: workspace.spec.repository.as_ref().map(|repository| {
                        RuntimeRepositorySource {
                            clone_url: repository.clone_url.clone(),
                            revision: repository.revision.clone(),
                            credential_secret_id: repository_credential_secret_id.clone(),
                        }
                    }),
                },
            })),
        )
        .await?;
        workspace.status = WorkspaceStatus::Starting;
        workspace.assigned_node_id = Some(node_id);
        workspace.active_runtime_id = Some(runtime_id);
        workspace.updated_at = now();
        Self::save_workspace_in_tx(&mut tx, &workspace).await?;
        sqlx::query("DELETE FROM workspace_checkpoints WHERE workspace_id = ?")
            .bind(&workspace.workspace_id.0)
            .execute(&mut *tx)
            .await?;
        let result = WorkspaceCommandResult::Accepted(WorkspaceCommandAccepted {
            command_id: command_id.clone(),
            workspace_id: workspace_id.clone(),
            observed_status: workspace.status,
        });
        Self::record_workspace_command_in_tx(
            &mut tx,
            &command_id,
            workspace_id,
            request_json,
            &result,
        )
        .await?;
        tx.commit().await?;
        Ok(result)
    }

    async fn repository_credential_secret_id(
        &self,
        workspace: &Workspace,
    ) -> Result<Option<String>> {
        let Some(repository_binding_id) = workspace.spec.repository_binding_id.as_ref() else {
            return Ok(None);
        };
        let repository = self.repository_binding(repository_binding_id).await?;
        let source = workspace
            .spec
            .repository
            .as_ref()
            .context("Bound Workspace has no repository source")?;
        ensure!(
            repository.tenant_id == workspace.spec.tenant_id
                && repository.organization_id == workspace.spec.organization_id
                && repository.clone_url == source.clone_url,
            "Workspace repository no longer matches its immutable binding"
        );
        let connection = self
            .git_provider_connection(&repository.git_provider_connection_id)
            .await?;
        ensure!(
            connection.status == domainry_code_protocol::GitProviderConnectionStatus::Active
                && connection.tenant_id == workspace.spec.tenant_id
                && connection.organization_id == workspace.spec.organization_id,
            "Git provider connection is inactive or outside the Workspace scope"
        );
        Ok(connection.credential_secret_id)
    }

    pub(crate) async fn select_node_in_tx(
        tx: &mut Transaction<'_, Sqlite>,
        preferred_node_id: Option<&NodeId>,
        hard_quota_required: bool,
    ) -> Result<Option<NodeId>> {
        if let Some(node_id) = preferred_node_id {
            let registration_json = sqlx::query_scalar::<_, String>(
                "SELECT registration_json FROM nodes WHERE node_id = ?",
            )
            .bind(&node_id.0)
            .fetch_optional(&mut **tx)
            .await?
            .context("preferred Node does not exist")?;
            ensure!(
                !hard_quota_required
                    || registration_supports_hard_volume_quota(&registration_json)?,
                "preferred Node does not provide hard Workspace volume quotas"
            );
            return Ok(Some(node_id.clone()));
        }
        let rows = sqlx::query(
            "SELECT node_id, registration_json FROM nodes WHERE status IN ('online', 'busy') ORDER BY last_seen_at DESC",
        )
        .fetch_all(&mut **tx)
        .await?;
        for row in rows {
            let registration_json = row.get::<String, _>("registration_json");
            if !hard_quota_required || registration_supports_hard_volume_quota(&registration_json)?
            {
                return Ok(Some(NodeId(row.get("node_id"))));
            }
        }
        Ok(None)
    }

    pub async fn create_snapshot(
        &self,
        request: CreateWorkspaceSnapshotRequest,
    ) -> Result<SnapshotCommandAccepted> {
        let request_json = serde_json::to_string(&request)?;
        let mut tx = self.pool.begin_with("BEGIN IMMEDIATE").await?;
        if let Some(result) = Self::recorded_snapshot_command_in_tx(
            &mut tx,
            &request.command_id,
            &request.workspace_id,
            &request_json,
        )
        .await?
        {
            tx.commit().await?;
            return Ok(result);
        }
        let workspace = Self::workspace_in_tx(&mut tx, &request.workspace_id).await?;
        ensure!(
            matches!(
                workspace.status,
                WorkspaceStatus::Stopped | WorkspaceStatus::Sleeping
            ),
            "Workspace must be stopped at a safe checkpoint before creating a snapshot"
        );
        let node_id = workspace
            .assigned_node_id
            .clone()
            .context("Workspace has no Node")?;
        let runtime_id = workspace
            .active_runtime_id
            .clone()
            .context("Workspace has no Runtime")?;
        let registration_json = sqlx::query_scalar::<_, String>(
            "SELECT registration_json FROM nodes WHERE node_id = ?",
        )
        .bind(&node_id.0)
        .fetch_optional(&mut *tx)
        .await?
        .context("Workspace Node does not exist")?;
        let registration: RegisterNodeRequest = serde_json::from_str(&registration_json)?;
        ensure!(
            registration.capabilities.supports_snapshots,
            "Workspace Node does not support snapshots"
        );
        let checkpoint_json = sqlx::query_scalar::<_, String>(
            "SELECT checkpoint_json FROM workspace_checkpoints WHERE workspace_id = ?",
        )
        .bind(&request.workspace_id.0)
        .fetch_optional(&mut *tx)
        .await?
        .context("Workspace has no safe checkpoint")?;
        let checkpoint: SafeCheckpoint = serde_json::from_str(&checkpoint_json)?;
        ensure!(
            !sqlx::query_scalar::<_, bool>(
                "SELECT EXISTS(SELECT 1 FROM snapshots WHERE snapshot_id = ?)",
            )
            .bind(&request.snapshot_id.0)
            .fetch_one(&mut *tx)
            .await?,
            "snapshot_id already exists"
        );
        let lease =
            Self::next_lease_in_tx(&mut tx, &request.workspace_id, runtime_id, node_id.clone())
                .await?;
        let snapshot = Snapshot {
            snapshot_id: request.snapshot_id.clone(),
            workspace_id: request.workspace_id.clone(),
            source_node_id: node_id.clone(),
            checkpoint: checkpoint.clone(),
            status: SnapshotStatus::Creating,
            content_digest: None,
            size_bytes: None,
            created_at: now(),
        };
        sqlx::query(
            "INSERT INTO snapshots (snapshot_id, workspace_id, snapshot_json) VALUES (?, ?, ?)",
        )
        .bind(&snapshot.snapshot_id.0)
        .bind(&snapshot.workspace_id.0)
        .bind(serde_json::to_string(&snapshot)?)
        .execute(&mut *tx)
        .await?;
        Self::enqueue_in_tx(
            &mut tx,
            &node_id,
            NodeCommand::Snapshot(SnapshotCommand::Create(CreateSnapshotCommand {
                command_id: request.command_id.clone(),
                snapshot_id: request.snapshot_id.clone(),
                lease,
                checkpoint,
            })),
        )
        .await?;
        let result = SnapshotCommandAccepted {
            command_id: request.command_id.clone(),
            workspace_id: request.workspace_id.clone(),
            snapshot_id: request.snapshot_id,
            observed_status: SnapshotStatus::Creating,
        };
        Self::record_snapshot_command_in_tx(
            &mut tx,
            &request.command_id,
            &request.workspace_id,
            &request_json,
            &result,
        )
        .await?;
        tx.commit().await?;
        Ok(result)
    }

    pub async fn delete_snapshot(
        &self,
        request: DeleteWorkspaceSnapshotRequest,
    ) -> Result<SnapshotCommandAccepted> {
        let request_json = serde_json::to_string(&request)?;
        let mut tx = self.pool.begin_with("BEGIN IMMEDIATE").await?;
        if let Some(result) = Self::recorded_snapshot_command_in_tx(
            &mut tx,
            &request.command_id,
            &request.workspace_id,
            &request_json,
        )
        .await?
        {
            tx.commit().await?;
            return Ok(result);
        }
        let json = sqlx::query_scalar::<_, String>(
            "SELECT snapshot_json FROM snapshots WHERE snapshot_id = ? AND workspace_id = ?",
        )
        .bind(&request.snapshot_id.0)
        .bind(&request.workspace_id.0)
        .fetch_optional(&mut *tx)
        .await?
        .context("Snapshot does not exist")?;
        let mut snapshot: Snapshot = serde_json::from_str(&json)?;
        ensure!(
            matches!(
                snapshot.status,
                SnapshotStatus::Ready | SnapshotStatus::Failed
            ),
            "Snapshot cannot be deleted from its current state"
        );
        snapshot.status = SnapshotStatus::Deleting;
        sqlx::query("UPDATE snapshots SET snapshot_json = ? WHERE snapshot_id = ?")
            .bind(serde_json::to_string(&snapshot)?)
            .bind(&snapshot.snapshot_id.0)
            .execute(&mut *tx)
            .await?;
        Self::enqueue_in_tx(
            &mut tx,
            &snapshot.source_node_id,
            NodeCommand::Snapshot(SnapshotCommand::Delete(DeleteSnapshotCommand {
                command_id: request.command_id.clone(),
                snapshot_id: request.snapshot_id.clone(),
            })),
        )
        .await?;
        let result = SnapshotCommandAccepted {
            command_id: request.command_id.clone(),
            workspace_id: request.workspace_id.clone(),
            snapshot_id: request.snapshot_id,
            observed_status: SnapshotStatus::Deleting,
        };
        Self::record_snapshot_command_in_tx(
            &mut tx,
            &request.command_id,
            &request.workspace_id,
            &request_json,
            &result,
        )
        .await?;
        tx.commit().await?;
        Ok(result)
    }

    pub async fn snapshot(
        &self,
        workspace_id: &WorkspaceId,
        snapshot_id: &domainry_code_protocol::SnapshotId,
    ) -> Result<Snapshot> {
        let json = sqlx::query_scalar::<_, String>(
            "SELECT snapshot_json FROM snapshots WHERE workspace_id = ? AND snapshot_id = ?",
        )
        .bind(&workspace_id.0)
        .bind(&snapshot_id.0)
        .fetch_optional(&self.pool)
        .await?
        .context("Snapshot does not exist")?;
        Ok(serde_json::from_str(&json)?)
    }

    pub async fn list_snapshots(&self, workspace_id: &WorkspaceId) -> Result<SnapshotList> {
        let items = sqlx::query_scalar::<_, String>(
            "SELECT snapshot_json FROM snapshots WHERE workspace_id = ? ORDER BY snapshot_id",
        )
        .bind(&workspace_id.0)
        .fetch_all(&self.pool)
        .await?
        .into_iter()
        .map(|json| serde_json::from_str(&json).map_err(Into::into))
        .collect::<Result<Vec<_>>>()?;
        Ok(SnapshotList { items })
    }

    async fn ensure_workspace_can_sleep(&self, workspace_id: &WorkspaceId) -> Result<()> {
        let active_runs = sqlx::query_scalar::<_, Option<i64>>(
            "SELECT active_runs FROM runtime_routes WHERE workspace_id = ? AND expires_at > ?",
        )
        .bind(&workspace_id.0)
        .bind(now().0)
        .fetch_optional(&self.pool)
        .await?
        .flatten()
        .context("Runtime activity has not been reported")?;
        ensure!(
            active_runs == 0,
            "Workspace has an active Run and cannot sleep"
        );
        Ok(())
    }

    async fn stop_workspace(
        &self,
        command_id: CommandId,
        workspace_id: &WorkspaceId,
        status: WorkspaceStatus,
        reason: &str,
        request_json: &str,
    ) -> Result<WorkspaceCommandResult> {
        let mut tx = self.pool.begin_with("BEGIN IMMEDIATE").await?;
        if let Some(result) =
            Self::recorded_workspace_command_in_tx(&mut tx, &command_id, workspace_id, request_json)
                .await?
        {
            tx.commit().await?;
            return Ok(result);
        }
        let mut workspace = Self::workspace_in_tx(&mut tx, workspace_id).await?;
        ensure!(
            matches!(
                workspace.status,
                WorkspaceStatus::Starting | WorkspaceStatus::Ready | WorkspaceStatus::Unavailable
            ),
            "Workspace cannot stop from its current state"
        );
        let node_id = workspace
            .assigned_node_id
            .clone()
            .context("Workspace has no Node")?;
        let runtime_id = workspace
            .active_runtime_id
            .clone()
            .context("Workspace has no Runtime")?;
        let lease =
            Self::next_lease_in_tx(&mut tx, workspace_id, runtime_id, node_id.clone()).await?;
        Self::enqueue_in_tx(
            &mut tx,
            &node_id,
            NodeCommand::Runtime(RuntimeLifecycleCommand::Stop(StopRuntimeCommand {
                command_id: command_id.clone(),
                lease,
                reason: reason.to_string(),
                sleep: status == WorkspaceStatus::Sleeping,
            })),
        )
        .await?;
        workspace.status = status;
        workspace.updated_at = now();
        Self::save_workspace_in_tx(&mut tx, &workspace).await?;
        let result = WorkspaceCommandResult::Accepted(WorkspaceCommandAccepted {
            command_id: command_id.clone(),
            workspace_id: workspace_id.clone(),
            observed_status: status,
        });
        Self::record_workspace_command_in_tx(
            &mut tx,
            &command_id,
            workspace_id,
            request_json,
            &result,
        )
        .await?;
        tx.commit().await?;
        Ok(result)
    }

    async fn delete_workspace(
        &self,
        command_id: CommandId,
        workspace_id: &WorkspaceId,
        request_json: &str,
    ) -> Result<WorkspaceCommandResult> {
        let mut tx = self.pool.begin_with("BEGIN IMMEDIATE").await?;
        if let Some(result) =
            Self::recorded_workspace_command_in_tx(&mut tx, &command_id, workspace_id, request_json)
                .await?
        {
            tx.commit().await?;
            return Ok(result);
        }
        let mut workspace = Self::workspace_in_tx(&mut tx, workspace_id).await?;
        ensure!(
            workspace.status != WorkspaceStatus::Deleting,
            "Workspace is already being deleted"
        );
        let delete_runtime = if let (Some(node_id), Some(runtime_id)) = (
            workspace.assigned_node_id.clone(),
            workspace.active_runtime_id.clone(),
        ) {
            let lease =
                Self::next_lease_in_tx(&mut tx, workspace_id, runtime_id, node_id.clone()).await?;
            Self::enqueue_in_tx(
                &mut tx,
                &node_id,
                NodeCommand::Runtime(RuntimeLifecycleCommand::Delete(
                    domainry_code_protocol::DeleteRuntimeCommand {
                        command_id: command_id.clone(),
                        lease,
                    },
                )),
            )
            .await?;
            true
        } else {
            false
        };
        if delete_runtime {
            workspace.status = WorkspaceStatus::Deleting;
            workspace.updated_at = now();
            Self::save_workspace_in_tx(&mut tx, &workspace).await?;
        } else {
            sqlx::query("DELETE FROM workspaces WHERE workspace_id = ?")
                .bind(&workspace_id.0)
                .execute(&mut *tx)
                .await?;
        }
        let result = WorkspaceCommandResult::Accepted(WorkspaceCommandAccepted {
            command_id: command_id.clone(),
            workspace_id: workspace_id.clone(),
            observed_status: WorkspaceStatus::Deleting,
        });
        Self::record_workspace_command_in_tx(
            &mut tx,
            &command_id,
            workspace_id,
            request_json,
            &result,
        )
        .await?;
        tx.commit().await?;
        Ok(result)
    }

    async fn next_lease_in_tx(
        tx: &mut Transaction<'_, Sqlite>,
        workspace_id: &WorkspaceId,
        runtime_id: RuntimeId,
        node_id: NodeId,
    ) -> Result<RuntimeLease> {
        let token: i64 = sqlx::query_scalar(
            "UPDATE workspaces SET fencing_token = fencing_token + 1 WHERE workspace_id = ? RETURNING fencing_token",
        )
        .bind(&workspace_id.0)
        .fetch_one(&mut **tx)
        .await?;
        let issued_at = now();
        Ok(RuntimeLease {
            lease_id: LeaseId(format!("lease_{}", uuid::Uuid::now_v7())),
            workspace_id: workspace_id.clone(),
            runtime_id,
            node_id,
            fencing_token: u64::try_from(token)?,
            issued_at,
            expires_at: UnixMillis(issued_at.0 + LEASE_DURATION_MILLIS),
        })
    }

    async fn enqueue_in_tx(
        tx: &mut Transaction<'_, Sqlite>,
        node_id: &NodeId,
        command: NodeCommand,
    ) -> Result<()> {
        sqlx::query("INSERT INTO node_commands (node_id, command_json) VALUES (?, ?)")
            .bind(&node_id.0)
            .bind(serde_json::to_string(&command)?)
            .execute(&mut **tx)
            .await?;
        Ok(())
    }

    async fn workspace_in_tx(
        tx: &mut Transaction<'_, Sqlite>,
        workspace_id: &WorkspaceId,
    ) -> Result<Workspace> {
        let json = sqlx::query_scalar::<_, String>(
            "SELECT workspace_json FROM workspaces WHERE workspace_id = ?",
        )
        .bind(&workspace_id.0)
        .fetch_optional(&mut **tx)
        .await?
        .context("Workspace does not exist")?;
        Ok(serde_json::from_str(&json)?)
    }

    async fn save_workspace_in_tx(
        tx: &mut Transaction<'_, Sqlite>,
        workspace: &Workspace,
    ) -> Result<()> {
        sqlx::query("UPDATE workspaces SET workspace_json = ? WHERE workspace_id = ?")
            .bind(serde_json::to_string(workspace)?)
            .bind(&workspace.workspace_id.0)
            .execute(&mut **tx)
            .await?;
        Ok(())
    }

    async fn record_workspace_command_in_tx(
        tx: &mut Transaction<'_, Sqlite>,
        command_id: &CommandId,
        workspace_id: &WorkspaceId,
        request_json: &str,
        result: &WorkspaceCommandResult,
    ) -> Result<()> {
        sqlx::query(
            "INSERT INTO workspace_commands (command_id, workspace_id, request_json, response_json, created_at) VALUES (?, ?, ?, ?, ?)",
        )
        .bind(&command_id.0)
        .bind(&workspace_id.0)
        .bind(request_json)
        .bind(serde_json::to_string(result)?)
        .bind(now().0)
        .execute(&mut **tx)
        .await?;
        Ok(())
    }

    async fn recorded_workspace_command_in_tx(
        tx: &mut Transaction<'_, Sqlite>,
        command_id: &CommandId,
        workspace_id: &WorkspaceId,
        request_json: &str,
    ) -> Result<Option<WorkspaceCommandResult>> {
        let row = sqlx::query(
            "SELECT workspace_id, request_json, response_json FROM workspace_commands WHERE command_id = ?",
        )
        .bind(&command_id.0)
        .fetch_optional(&mut **tx)
        .await?;
        let Some(row) = row else {
            return Ok(None);
        };
        ensure!(
            row.get::<String, _>("workspace_id") == workspace_id.0
                && row.get::<String, _>("request_json") == request_json,
            "command_id was already used for a different Workspace command"
        );
        Ok(Some(serde_json::from_str(
            &row.get::<String, _>("response_json"),
        )?))
    }

    async fn record_snapshot_command_in_tx(
        tx: &mut Transaction<'_, Sqlite>,
        command_id: &CommandId,
        workspace_id: &WorkspaceId,
        request_json: &str,
        result: &SnapshotCommandAccepted,
    ) -> Result<()> {
        sqlx::query(
            "INSERT INTO snapshot_commands (command_id, workspace_id, request_json, response_json, created_at) VALUES (?, ?, ?, ?, ?)",
        )
        .bind(&command_id.0)
        .bind(&workspace_id.0)
        .bind(request_json)
        .bind(serde_json::to_string(result)?)
        .bind(now().0)
        .execute(&mut **tx)
        .await?;
        Ok(())
    }

    async fn recorded_snapshot_command_in_tx(
        tx: &mut Transaction<'_, Sqlite>,
        command_id: &CommandId,
        workspace_id: &WorkspaceId,
        request_json: &str,
    ) -> Result<Option<SnapshotCommandAccepted>> {
        let row = sqlx::query(
            "SELECT workspace_id, request_json, response_json FROM snapshot_commands WHERE command_id = ?",
        )
        .bind(&command_id.0)
        .fetch_optional(&mut **tx)
        .await?;
        let Some(row) = row else {
            return Ok(None);
        };
        ensure!(
            row.get::<String, _>("workspace_id") == workspace_id.0
                && row.get::<String, _>("request_json") == request_json,
            "command_id was already used for a different Snapshot command"
        );
        Ok(Some(serde_json::from_str(
            &row.get::<String, _>("response_json"),
        )?))
    }

    pub(crate) async fn workspace(&self, workspace_id: &WorkspaceId) -> Result<Workspace> {
        let json = sqlx::query_scalar::<_, String>(
            "SELECT workspace_json FROM workspaces WHERE workspace_id = ?",
        )
        .bind(&workspace_id.0)
        .fetch_optional(&self.pool)
        .await?
        .context("Workspace does not exist")?;
        Ok(serde_json::from_str(&json)?)
    }

    pub(crate) async fn list_workspaces(&self, limit: u32) -> Result<Vec<Workspace>> {
        sqlx::query_scalar::<_, String>(
            "SELECT workspace_json FROM workspaces ORDER BY workspace_id LIMIT ?",
        )
        .bind(i64::from(limit))
        .fetch_all(&self.pool)
        .await?
        .into_iter()
        .map(|json| serde_json::from_str(&json).map_err(Into::into))
        .collect()
    }
}

fn workspace_command_identity(command: &WorkspaceCommand) -> Option<(&CommandId, &WorkspaceId)> {
    match command {
        WorkspaceCommand::Create(command) => Some((&command.command_id, &command.workspace_id)),
        WorkspaceCommand::Start(command)
        | WorkspaceCommand::Stop(command)
        | WorkspaceCommand::Sleep(command)
        | WorkspaceCommand::Resume(command) => Some((&command.command_id, &command.workspace_id)),
        WorkspaceCommand::Delete(command) => Some((&command.command_id, &command.workspace_id)),
        WorkspaceCommand::Get(_) | WorkspaceCommand::List(_) => None,
    }
}

fn status_text(status: NodeStatus) -> &'static str {
    match status {
        NodeStatus::Online => "online",
        NodeStatus::Busy => "busy",
        NodeStatus::Sleeping => "sleeping",
        NodeStatus::Offline => "offline",
    }
}

fn parse_node_status(status: &str) -> Result<NodeStatus> {
    match status {
        "online" => Ok(NodeStatus::Online),
        "busy" => Ok(NodeStatus::Busy),
        "sleeping" => Ok(NodeStatus::Sleeping),
        "offline" => Ok(NodeStatus::Offline),
        _ => anyhow::bail!("Unknown Node status: {status}"),
    }
}

fn registration_supports_hard_volume_quota(registration_json: &str) -> Result<bool> {
    let registration: RegisterNodeRequest = serde_json::from_str(registration_json)?;
    Ok(registration
        .capabilities
        .labels
        .get(HARD_VOLUME_QUOTA_LABEL)
        .is_some_and(|value| value == "true"))
}

pub(crate) fn ensure_identity(value: &str, name: &str) -> Result<()> {
    ensure!(
        !value.is_empty()
            && value.len() <= 128
            && value
                .bytes()
                .all(|byte| byte.is_ascii_alphanumeric() || byte == b'-' || byte == b'_'),
        "{name} contains unsafe characters"
    );
    Ok(())
}

fn observed_workspace_status(current: WorkspaceStatus, runtime: RuntimeStatus) -> WorkspaceStatus {
    match runtime {
        RuntimeStatus::Requested | RuntimeStatus::Creating | RuntimeStatus::Starting => {
            WorkspaceStatus::Starting
        }
        RuntimeStatus::Ready
            if matches!(
                current,
                WorkspaceStatus::Stopping | WorkspaceStatus::Sleeping | WorkspaceStatus::Deleting
            ) =>
        {
            current
        }
        RuntimeStatus::Ready => WorkspaceStatus::Ready,
        RuntimeStatus::Stopping => current,
        RuntimeStatus::Stopped if current == WorkspaceStatus::Sleeping => WorkspaceStatus::Sleeping,
        RuntimeStatus::Stopped => WorkspaceStatus::Stopped,
        RuntimeStatus::Failed => WorkspaceStatus::Failed,
        RuntimeStatus::Deleting => WorkspaceStatus::Deleting,
    }
}

pub(crate) fn now() -> UnixMillis {
    UnixMillis(
        std::time::SystemTime::now()
            .duration_since(std::time::UNIX_EPOCH)
            .unwrap_or_default()
            .as_millis() as i64,
    )
}
