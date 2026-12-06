use crate::store::{ControlStore, ensure_identity, now};
use anyhow::{Context, Result, ensure};
use domainry_code_protocol::{
    CatalogScope, CreateEnvironmentBlueprintRequest, CreateEnvironmentRequest,
    CreateGitProviderConnectionRequest, CreateRepositoryBindingRequest, Environment,
    EnvironmentBlueprint, EnvironmentBlueprintList, EnvironmentId, EnvironmentList,
    GitProviderConnection, GitProviderConnectionId, GitProviderConnectionList,
    GitProviderConnectionStatus, RepositoryBinding, RepositoryBindingId, RepositoryBindingList,
    RepositorySource, RuntimeDriverKind, RuntimeSpec, SessionIndex, SessionIndexList,
    UpsertSessionIndexRequest, Workspace, WorkspaceId, WorkspaceSpec, WorkspaceStatus,
};
use sqlx::Row;
use std::collections::BTreeSet;

impl ControlStore {
    pub async fn create_git_provider_connection(
        &self,
        request: &CreateGitProviderConnectionRequest,
    ) -> Result<GitProviderConnection> {
        validate_git_provider_connection(request)?;
        if let Some(existing) = sqlx::query_scalar::<_, String>(
            "SELECT connection_json FROM git_provider_connections WHERE git_provider_connection_id = ?",
        )
        .bind(&request.git_provider_connection_id.0)
        .fetch_optional(&self.pool)
        .await?
        {
            let existing: GitProviderConnection = serde_json::from_str(&existing)?;
            ensure!(
                existing.tenant_id == request.tenant_id
                    && existing.organization_id == request.organization_id
                    && existing.display_name == request.display_name
                    && existing.provider == request.provider
                    && existing.endpoint == request.endpoint
                    && existing.credential_secret_id == request.credential_secret_id,
                "git_provider_connection_id already belongs to another connection"
            );
            return Ok(existing);
        }
        let observed_at = now();
        let connection = GitProviderConnection {
            git_provider_connection_id: request.git_provider_connection_id.clone(),
            tenant_id: request.tenant_id.trim().to_string(),
            organization_id: request.organization_id.trim().to_string(),
            display_name: request.display_name.trim().to_string(),
            provider: request.provider,
            endpoint: request.endpoint.trim().trim_end_matches('/').to_string(),
            credential_secret_id: request.credential_secret_id.clone(),
            status: GitProviderConnectionStatus::Active,
            created_at: observed_at,
            updated_at: observed_at,
        };
        sqlx::query(
            "INSERT INTO git_provider_connections (git_provider_connection_id, tenant_id, organization_id, connection_json) VALUES (?, ?, ?, ?)",
        )
        .bind(&connection.git_provider_connection_id.0)
        .bind(&connection.tenant_id)
        .bind(&connection.organization_id)
        .bind(serde_json::to_string(&connection)?)
        .execute(&self.pool)
        .await?;
        Ok(connection)
    }

    pub async fn git_provider_connection(
        &self,
        git_provider_connection_id: &GitProviderConnectionId,
    ) -> Result<GitProviderConnection> {
        ensure_identity(&git_provider_connection_id.0, "git_provider_connection_id")?;
        let json = sqlx::query_scalar::<_, String>(
            "SELECT connection_json FROM git_provider_connections WHERE git_provider_connection_id = ?",
        )
        .bind(&git_provider_connection_id.0)
        .fetch_optional(&self.pool)
        .await?
        .context("Git provider connection does not exist")?;
        Ok(serde_json::from_str(&json)?)
    }

    pub async fn list_git_provider_connections(
        &self,
        scope: &CatalogScope,
    ) -> Result<GitProviderConnectionList> {
        validate_scope(scope)?;
        let rows = if let Some(organization_id) = &scope.organization_id {
            sqlx::query(
                "SELECT connection_json FROM git_provider_connections WHERE tenant_id = ? AND organization_id = ? ORDER BY git_provider_connection_id",
            )
            .bind(scope.tenant_id.trim())
            .bind(organization_id.trim())
            .fetch_all(&self.pool)
            .await?
        } else {
            sqlx::query(
                "SELECT connection_json FROM git_provider_connections WHERE tenant_id = ? ORDER BY organization_id, git_provider_connection_id",
            )
            .bind(scope.tenant_id.trim())
            .fetch_all(&self.pool)
            .await?
        };
        Ok(GitProviderConnectionList {
            items: rows
                .into_iter()
                .map(|row| serde_json::from_str(&row.get::<String, _>("connection_json")))
                .collect::<std::result::Result<Vec<_>, _>>()?,
        })
    }

    pub async fn create_repository_binding(
        &self,
        request: &CreateRepositoryBindingRequest,
    ) -> Result<RepositoryBinding> {
        validate_repository_binding(request)?;
        if let Some(existing) = sqlx::query_scalar::<_, String>(
            "SELECT binding_json FROM repository_bindings WHERE repository_binding_id = ?",
        )
        .bind(&request.repository_binding_id.0)
        .fetch_optional(&self.pool)
        .await?
        {
            let existing: RepositoryBinding = serde_json::from_str(&existing)?;
            ensure!(
                existing.tenant_id == request.tenant_id
                    && existing.organization_id == request.organization_id
                    && existing.display_name == request.display_name
                    && existing.git_provider_connection_id == request.git_provider_connection_id
                    && existing.repository_path == request.repository_path
                    && existing.clone_url == request.clone_url
                    && existing.default_branch == request.default_branch
                    && existing.workspace_policy == request.workspace_policy,
                "repository_binding_id already belongs to another repository binding"
            );
            return Ok(existing);
        }
        let connection = self
            .git_provider_connection(&request.git_provider_connection_id)
            .await?;
        ensure!(
            connection.tenant_id == request.tenant_id.trim()
                && connection.organization_id == request.organization_id.trim()
                && connection.status == GitProviderConnectionStatus::Active,
            "Git provider connection is inactive or outside the repository scope"
        );
        ensure!(
            same_git_origin(&connection.endpoint, &request.clone_url),
            "Repository clone URL must use the Git provider connection origin"
        );
        if connection.credential_secret_id.is_some() {
            ensure!(
                reqwest::Url::parse(request.clone_url.trim())?.scheme() == "https",
                "Private repository clone URL must use HTTPS"
            );
        }
        let observed_at = now();
        let binding = RepositoryBinding {
            repository_binding_id: request.repository_binding_id.clone(),
            tenant_id: request.tenant_id.trim().to_string(),
            organization_id: request.organization_id.trim().to_string(),
            display_name: request.display_name.trim().to_string(),
            git_provider_connection_id: request.git_provider_connection_id.clone(),
            repository_path: request.repository_path.trim().to_string(),
            clone_url: request.clone_url.trim().to_string(),
            default_branch: request.default_branch.trim().to_string(),
            workspace_policy: request.workspace_policy.clone(),
            created_at: observed_at,
            updated_at: observed_at,
        };
        sqlx::query(
            "INSERT INTO repository_bindings (repository_binding_id, tenant_id, organization_id, binding_json) VALUES (?, ?, ?, ?)",
        )
        .bind(&binding.repository_binding_id.0)
        .bind(&binding.tenant_id)
        .bind(&binding.organization_id)
        .bind(serde_json::to_string(&binding)?)
        .execute(&self.pool)
        .await?;
        Ok(binding)
    }

    pub async fn repository_binding(
        &self,
        repository_binding_id: &RepositoryBindingId,
    ) -> Result<RepositoryBinding> {
        ensure_identity(&repository_binding_id.0, "repository_binding_id")?;
        let json = sqlx::query_scalar::<_, String>(
            "SELECT binding_json FROM repository_bindings WHERE repository_binding_id = ?",
        )
        .bind(&repository_binding_id.0)
        .fetch_optional(&self.pool)
        .await?
        .context("Repository binding does not exist")?;
        Ok(serde_json::from_str(&json)?)
    }

    pub async fn list_repository_bindings(
        &self,
        scope: &CatalogScope,
    ) -> Result<RepositoryBindingList> {
        validate_scope(scope)?;
        let rows = if let Some(organization_id) = &scope.organization_id {
            sqlx::query(
                "SELECT binding_json FROM repository_bindings WHERE tenant_id = ? AND organization_id = ? ORDER BY repository_binding_id",
            )
            .bind(scope.tenant_id.trim())
            .bind(organization_id.trim())
            .fetch_all(&self.pool)
            .await?
        } else {
            sqlx::query(
                "SELECT binding_json FROM repository_bindings WHERE tenant_id = ? ORDER BY organization_id, repository_binding_id",
            )
            .bind(scope.tenant_id.trim())
            .fetch_all(&self.pool)
            .await?
        };
        Ok(RepositoryBindingList {
            items: rows
                .into_iter()
                .map(|row| serde_json::from_str(&row.get::<String, _>("binding_json")))
                .collect::<std::result::Result<Vec<_>, _>>()?,
        })
    }

    pub async fn create_environment_blueprint(
        &self,
        request: &CreateEnvironmentBlueprintRequest,
    ) -> Result<EnvironmentBlueprint> {
        validate_blueprint(request)?;
        let repository = self
            .repository_binding(&request.repository_binding_id)
            .await?;
        ensure!(
            repository.tenant_id == request.tenant_id.trim()
                && repository.organization_id == request.organization_id.trim(),
            "Repository binding is outside the blueprint scope"
        );
        let blueprint = EnvironmentBlueprint {
            environment_blueprint_id: request.environment_blueprint_id.clone(),
            version: request.version,
            tenant_id: request.tenant_id.trim().to_string(),
            organization_id: request.organization_id.trim().to_string(),
            display_name: request.display_name.trim().to_string(),
            repository_binding_id: request.repository_binding_id.clone(),
            runtime: RuntimeSpec {
                driver: RuntimeDriverKind::Docker,
                image: self.runtime_image.clone(),
                resources: request.resources.clone(),
            },
            coding_agent_provider: request.coding_agent_provider.trim().to_string(),
            coding_agent_mode: request.coding_agent_mode,
            requested_model_id: request.requested_model_id.clone(),
            tool_ids: request.tool_ids.clone(),
            network_policy: request.network_policy,
            persistence_policy: request.persistence_policy,
            auto_sleep_after_seconds: request.auto_sleep_after_seconds,
            created_by_user_id: request.created_by_user_id.trim().to_string(),
            created_at: now(),
        };
        if let Some(existing) = sqlx::query_scalar::<_, String>(
            "SELECT blueprint_json FROM environment_blueprints WHERE environment_blueprint_id = ? AND version = ?",
        )
        .bind(&request.environment_blueprint_id.0)
        .bind(i64::from(request.version))
        .fetch_optional(&self.pool)
        .await?
        {
            let existing: EnvironmentBlueprint = serde_json::from_str(&existing)?;
            let mut comparable = blueprint.clone();
            comparable.created_at = existing.created_at;
            ensure!(
                existing == comparable,
                "Blueprint version is immutable and already has different content"
            );
            return Ok(existing);
        }
        sqlx::query(
            "INSERT INTO environment_blueprints (environment_blueprint_id, version, tenant_id, organization_id, blueprint_json) VALUES (?, ?, ?, ?, ?)",
        )
        .bind(&blueprint.environment_blueprint_id.0)
        .bind(i64::from(blueprint.version))
        .bind(&blueprint.tenant_id)
        .bind(&blueprint.organization_id)
        .bind(serde_json::to_string(&blueprint)?)
        .execute(&self.pool)
        .await?;
        Ok(blueprint)
    }

    pub async fn environment_blueprint(
        &self,
        environment_blueprint_id: &domainry_code_protocol::EnvironmentBlueprintId,
        version: u32,
    ) -> Result<EnvironmentBlueprint> {
        ensure_identity(&environment_blueprint_id.0, "environment_blueprint_id")?;
        ensure!(version > 0, "Blueprint version must be greater than zero");
        let json = sqlx::query_scalar::<_, String>(
            "SELECT blueprint_json FROM environment_blueprints WHERE environment_blueprint_id = ? AND version = ?",
        )
        .bind(&environment_blueprint_id.0)
        .bind(i64::from(version))
        .fetch_optional(&self.pool)
        .await?
        .context("Environment blueprint version does not exist")?;
        Ok(serde_json::from_str(&json)?)
    }

    pub async fn list_environment_blueprints(
        &self,
        scope: &CatalogScope,
    ) -> Result<EnvironmentBlueprintList> {
        validate_scope(scope)?;
        let rows = if let Some(organization_id) = &scope.organization_id {
            sqlx::query(
                "SELECT blueprint_json FROM environment_blueprints WHERE tenant_id = ? AND organization_id = ? ORDER BY environment_blueprint_id, version DESC",
            )
            .bind(scope.tenant_id.trim())
            .bind(organization_id.trim())
            .fetch_all(&self.pool)
            .await?
        } else {
            sqlx::query(
                "SELECT blueprint_json FROM environment_blueprints WHERE tenant_id = ? ORDER BY organization_id, environment_blueprint_id, version DESC",
            )
            .bind(scope.tenant_id.trim())
            .fetch_all(&self.pool)
            .await?
        };
        Ok(EnvironmentBlueprintList {
            items: rows
                .into_iter()
                .map(|row| serde_json::from_str(&row.get::<String, _>("blueprint_json")))
                .collect::<std::result::Result<Vec<_>, _>>()?,
        })
    }

    pub async fn create_environment(
        &self,
        request: &CreateEnvironmentRequest,
    ) -> Result<Environment> {
        validate_environment(request)?;
        let existing = sqlx::query(
            "SELECT e.environment_json, w.workspace_json FROM environments e JOIN workspaces w ON w.workspace_id = e.workspace_id WHERE e.environment_id = ?",
        )
        .bind(&request.environment_id.0)
        .fetch_optional(&self.pool)
        .await?;
        if let Some(existing) = existing {
            let existing = hydrate_environment(&existing)?;
            ensure!(
                existing.tenant_id == request.tenant_id.trim()
                    && existing.organization_id == request.organization_id.trim()
                    && existing.owner_user_id == request.owner_user_id.trim()
                    && existing.owner_role == request.owner_role.trim()
                    && existing.display_name == request.display_name.trim()
                    && existing.environment_blueprint_id == request.environment_blueprint_id
                    && existing.blueprint_version == request.blueprint_version
                    && existing.budget_id == request.budget_id,
                "environment_id already belongs to another Environment"
            );
            return Ok(existing);
        }
        let blueprint = self
            .environment_blueprint(&request.environment_blueprint_id, request.blueprint_version)
            .await?;
        ensure!(
            blueprint.tenant_id == request.tenant_id.trim()
                && blueprint.organization_id == request.organization_id.trim(),
            "Environment blueprint is outside the Environment scope"
        );
        let repository = self
            .repository_binding(&blueprint.repository_binding_id)
            .await?;
        let connection = self
            .git_provider_connection(&repository.git_provider_connection_id)
            .await?;
        ensure!(
            connection.status == GitProviderConnectionStatus::Active
                && connection.tenant_id == request.tenant_id.trim()
                && connection.organization_id == request.organization_id.trim(),
            "Git provider connection is inactive or outside the Environment scope"
        );
        let mut tx = self.pool.begin_with("BEGIN IMMEDIATE").await?;
        let existing_environment_count = sqlx::query_scalar::<_, i64>(
            "SELECT COUNT(*) FROM environments WHERE repository_binding_id = ? AND owner_user_id = ?",
        )
        .bind(&repository.repository_binding_id.0)
        .bind(request.owner_user_id.trim())
        .fetch_one(&mut *tx)
        .await?;
        ensure!(
            existing_environment_count
                < i64::from(repository.workspace_policy.max_environments_per_user),
            "Repository workspace policy limit has been reached"
        );
        let node_id = Self::select_node_in_tx(
            &mut tx,
            request.preferred_node_id.as_ref(),
            blueprint.runtime.resources.workspace_disk_bytes > 0,
        )
        .await?;
        let workspace_id = WorkspaceId(format!("workspace_{}", uuid::Uuid::now_v7()));
        let observed_at = now();
        let workspace = Workspace {
            workspace_id: workspace_id.clone(),
            spec: WorkspaceSpec {
                display_name: request.display_name.trim().to_string(),
                tenant_id: request.tenant_id.trim().to_string(),
                organization_id: request.organization_id.trim().to_string(),
                owner_user_id: request.owner_user_id.trim().to_string(),
                owner_role: request.owner_role.trim().to_string(),
                coding_agent_provider: blueprint.coding_agent_provider.clone(),
                coding_agent_mode: blueprint.coding_agent_mode,
                requested_model_id: blueprint.requested_model_id.clone(),
                repository_binding_id: Some(repository.repository_binding_id.clone()),
                environment_id: Some(request.environment_id.clone()),
                budget_id: request.budget_id.clone(),
                repository: Some(RepositorySource {
                    clone_url: repository.clone_url.clone(),
                    revision: Some(repository.default_branch.clone()),
                }),
                runtime: blueprint.runtime.clone(),
                auto_sleep_after_seconds: blueprint.auto_sleep_after_seconds,
            },
            status: WorkspaceStatus::Pending,
            assigned_node_id: node_id.clone(),
            active_runtime_id: None,
            created_at: observed_at,
            updated_at: observed_at,
        };
        let environment = Environment {
            environment_id: request.environment_id.clone(),
            tenant_id: request.tenant_id.trim().to_string(),
            organization_id: request.organization_id.trim().to_string(),
            owner_user_id: request.owner_user_id.trim().to_string(),
            owner_role: request.owner_role.trim().to_string(),
            display_name: request.display_name.trim().to_string(),
            repository_binding_id: blueprint.repository_binding_id,
            environment_blueprint_id: blueprint.environment_blueprint_id,
            blueprint_version: blueprint.version,
            budget_id: request.budget_id.clone(),
            workspace_id: workspace_id.clone(),
            workspace_status: workspace.status,
            assigned_node_id: node_id,
            active_runtime_id: None,
            created_at: observed_at,
            updated_at: observed_at,
        };
        sqlx::query("INSERT INTO workspaces (workspace_id, workspace_json) VALUES (?, ?)")
            .bind(&workspace_id.0)
            .bind(serde_json::to_string(&workspace)?)
            .execute(&mut *tx)
            .await?;
        sqlx::query(
            "INSERT INTO environments (environment_id, workspace_id, tenant_id, organization_id, repository_binding_id, owner_user_id, environment_json) VALUES (?, ?, ?, ?, ?, ?, ?)",
        )
        .bind(&environment.environment_id.0)
        .bind(&workspace_id.0)
        .bind(&environment.tenant_id)
        .bind(&environment.organization_id)
        .bind(&environment.repository_binding_id.0)
        .bind(&environment.owner_user_id)
        .bind(serde_json::to_string(&environment)?)
        .execute(&mut *tx)
        .await?;
        tx.commit().await?;
        Ok(environment)
    }

    pub async fn environment(&self, environment_id: &EnvironmentId) -> Result<Environment> {
        ensure_identity(&environment_id.0, "environment_id")?;
        let row = sqlx::query(
            "SELECT e.environment_json, w.workspace_json FROM environments e JOIN workspaces w ON w.workspace_id = e.workspace_id WHERE e.environment_id = ?",
        )
        .bind(&environment_id.0)
        .fetch_optional(&self.pool)
        .await?
        .context("Environment does not exist")?;
        hydrate_environment(&row)
    }

    pub async fn list_environments(&self, scope: &CatalogScope) -> Result<EnvironmentList> {
        validate_scope(scope)?;
        let rows = if let Some(organization_id) = &scope.organization_id {
            sqlx::query(
                "SELECT e.environment_json, w.workspace_json FROM environments e JOIN workspaces w ON w.workspace_id = e.workspace_id WHERE e.tenant_id = ? AND e.organization_id = ? ORDER BY e.environment_id",
            )
            .bind(scope.tenant_id.trim())
            .bind(organization_id.trim())
            .fetch_all(&self.pool)
            .await?
        } else {
            sqlx::query(
                "SELECT e.environment_json, w.workspace_json FROM environments e JOIN workspaces w ON w.workspace_id = e.workspace_id WHERE e.tenant_id = ? ORDER BY e.organization_id, e.environment_id",
            )
            .bind(scope.tenant_id.trim())
            .fetch_all(&self.pool)
            .await?
        };
        Ok(EnvironmentList {
            items: rows
                .iter()
                .map(hydrate_environment)
                .collect::<Result<Vec<_>>>()?,
        })
    }

    pub async fn upsert_session_index(
        &self,
        request: &UpsertSessionIndexRequest,
    ) -> Result<SessionIndex> {
        ensure_identity(&request.session_id.0, "session_id")?;
        ensure_identity(&request.workspace_id.0, "workspace_id")?;
        validate_optional_reference(request.usage_reference.as_deref(), "usage_reference")?;
        let workspace_json = sqlx::query_scalar::<_, String>(
            "SELECT workspace_json FROM workspaces WHERE workspace_id = ?",
        )
        .bind(&request.workspace_id.0)
        .fetch_optional(&self.pool)
        .await?
        .context("Workspace does not exist")?;
        let workspace: Workspace = serde_json::from_str(&workspace_json)?;
        let existing = sqlx::query_scalar::<_, String>(
            "SELECT index_json FROM session_index WHERE session_id = ?",
        )
        .bind(&request.session_id.0)
        .fetch_optional(&self.pool)
        .await?;
        let observed_at = now();
        let existing = existing
            .as_deref()
            .map(serde_json::from_str::<SessionIndex>)
            .transpose()?;
        let created_at = if let Some(existing) = &existing {
            ensure!(
                existing.workspace_id == request.workspace_id,
                "session_id already belongs to another Workspace"
            );
            if existing.last_run_at > request.last_run_at {
                return Ok(existing.clone());
            }
            if existing.status == request.status
                && existing.last_run_id == request.last_run_id
                && existing.usage_reference == request.usage_reference
                && existing.last_run_at == request.last_run_at
            {
                return Ok(existing.clone());
            }
            existing.created_at
        } else {
            observed_at
        };
        let index = SessionIndex {
            session_id: request.session_id.clone(),
            tenant_id: workspace.spec.tenant_id.clone(),
            organization_id: workspace.spec.organization_id.clone(),
            owner_user_id: workspace.spec.owner_user_id.clone(),
            owner_role: workspace.spec.owner_role.clone(),
            workspace_id: request.workspace_id.clone(),
            environment_id: workspace.spec.environment_id.clone(),
            status: request.status,
            last_run_id: request.last_run_id.clone(),
            usage_reference: request.usage_reference.clone(),
            created_at,
            updated_at: observed_at,
            last_run_at: request.last_run_at,
        };
        sqlx::query(
            r#"
            INSERT INTO session_index (session_id, workspace_id, tenant_id, organization_id, index_json)
            VALUES (?, ?, ?, ?, ?)
            ON CONFLICT(session_id) DO UPDATE SET index_json = excluded.index_json
            "#,
        )
        .bind(&index.session_id.0)
        .bind(&index.workspace_id.0)
        .bind(&index.tenant_id)
        .bind(&index.organization_id)
        .bind(serde_json::to_string(&index)?)
        .execute(&self.pool)
        .await?;
        Ok(index)
    }

    pub async fn session_index(
        &self,
        session_id: &domainry_code_protocol::SessionId,
    ) -> Result<SessionIndex> {
        ensure_identity(&session_id.0, "session_id")?;
        let json = sqlx::query_scalar::<_, String>(
            "SELECT index_json FROM session_index WHERE session_id = ?",
        )
        .bind(&session_id.0)
        .fetch_optional(&self.pool)
        .await?
        .context("Session index does not exist")?;
        Ok(serde_json::from_str(&json)?)
    }

    pub async fn list_session_index(&self, scope: &CatalogScope) -> Result<SessionIndexList> {
        validate_scope(scope)?;
        let rows = if let Some(organization_id) = &scope.organization_id {
            sqlx::query(
                "SELECT index_json FROM session_index WHERE tenant_id = ? AND organization_id = ? ORDER BY session_id",
            )
            .bind(scope.tenant_id.trim())
            .bind(organization_id.trim())
            .fetch_all(&self.pool)
            .await?
        } else {
            sqlx::query(
                "SELECT index_json FROM session_index WHERE tenant_id = ? ORDER BY organization_id, session_id",
            )
            .bind(scope.tenant_id.trim())
            .fetch_all(&self.pool)
            .await?
        };
        Ok(SessionIndexList {
            items: rows
                .into_iter()
                .map(|row| serde_json::from_str(&row.get::<String, _>("index_json")))
                .collect::<std::result::Result<Vec<_>, _>>()?,
        })
    }
}

fn hydrate_environment(row: &sqlx::sqlite::SqliteRow) -> Result<Environment> {
    let mut environment: Environment =
        serde_json::from_str(&row.get::<String, _>("environment_json"))?;
    let workspace: Workspace = serde_json::from_str(&row.get::<String, _>("workspace_json"))?;
    environment.workspace_status = workspace.status;
    environment.assigned_node_id = workspace.assigned_node_id;
    environment.active_runtime_id = workspace.active_runtime_id;
    environment.updated_at = workspace.updated_at;
    Ok(environment)
}

fn validate_repository_binding(request: &CreateRepositoryBindingRequest) -> Result<()> {
    ensure_identity(&request.repository_binding_id.0, "repository_binding_id")?;
    validate_required(&request.tenant_id, "tenant_id", 160)?;
    validate_required(&request.organization_id, "organization_id", 160)?;
    validate_required(&request.display_name, "display_name", 160)?;
    ensure_identity(
        &request.git_provider_connection_id.0,
        "git_provider_connection_id",
    )?;
    validate_required(&request.repository_path, "repository_path", 1024)?;
    validate_required(&request.default_branch, "default_branch", 255)?;
    validate_clone_url(&request.clone_url)?;
    ensure!(
        request.workspace_policy.max_environments_per_user > 0
            && request.workspace_policy.max_environments_per_user <= 100,
        "max_environments_per_user must be between 1 and 100"
    );
    Ok(())
}

fn validate_git_provider_connection(request: &CreateGitProviderConnectionRequest) -> Result<()> {
    ensure_identity(
        &request.git_provider_connection_id.0,
        "git_provider_connection_id",
    )?;
    validate_required(&request.tenant_id, "tenant_id", 160)?;
    validate_required(&request.organization_id, "organization_id", 160)?;
    validate_required(&request.display_name, "display_name", 160)?;
    validate_optional_reference(
        request.credential_secret_id.as_deref(),
        "credential_secret_id",
    )?;
    let endpoint =
        reqwest::Url::parse(request.endpoint.trim()).context("Git provider endpoint is invalid")?;
    ensure!(
        endpoint.scheme() == "https"
            && endpoint.host_str().is_some()
            && endpoint.username().is_empty()
            && endpoint.password().is_none()
            && endpoint.query().is_none()
            && endpoint.fragment().is_none(),
        "Git provider endpoint must be credential-free HTTPS"
    );
    Ok(())
}

fn validate_blueprint(request: &CreateEnvironmentBlueprintRequest) -> Result<()> {
    ensure_identity(
        &request.environment_blueprint_id.0,
        "environment_blueprint_id",
    )?;
    ensure!(
        request.version > 0,
        "Blueprint version must be greater than zero"
    );
    validate_required(&request.tenant_id, "tenant_id", 160)?;
    validate_required(&request.organization_id, "organization_id", 160)?;
    validate_required(&request.display_name, "display_name", 160)?;
    validate_required(&request.created_by_user_id, "created_by_user_id", 160)?;
    validate_required(&request.coding_agent_provider, "coding_agent_provider", 160)?;
    ensure!(
        matches!(
            request.coding_agent_provider.trim(),
            "codex-acp" | "claude-acp" | "copilot-acp" | "amp-acp" | "pi-acp"
        ),
        "coding_agent_provider is not packaged by the Domainry Runtime image"
    );
    ensure!(
        request.resources.cpu_millis > 0
            && request.resources.memory_bytes >= 128 * 1024 * 1024
            && request.resources.pids_limit > 0,
        "Blueprint resources require CPU, at least 128 MiB memory, and a PID limit"
    );
    if let Some(seconds) = request.auto_sleep_after_seconds {
        ensure!(seconds >= 60, "Auto-sleep must be at least 60 seconds");
    }
    let mut tool_ids = BTreeSet::new();
    for tool_id in &request.tool_ids {
        validate_required(tool_id, "tool_id", 200)?;
        ensure!(
            tool_ids.insert(tool_id),
            "Blueprint tool_ids must be unique"
        );
    }
    validate_optional_reference(request.requested_model_id.as_deref(), "requested_model_id")
}

fn validate_environment(request: &CreateEnvironmentRequest) -> Result<()> {
    ensure_identity(&request.environment_id.0, "environment_id")?;
    validate_required(&request.tenant_id, "tenant_id", 160)?;
    validate_required(&request.organization_id, "organization_id", 160)?;
    validate_required(&request.owner_user_id, "owner_user_id", 160)?;
    validate_required(&request.owner_role, "owner_role", 160)?;
    validate_required(&request.display_name, "display_name", 160)?;
    ensure!(
        request.blueprint_version > 0,
        "Blueprint version must be greater than zero"
    );
    validate_optional_reference(request.budget_id.as_deref(), "budget_id")
}

fn validate_scope(scope: &CatalogScope) -> Result<()> {
    validate_required(&scope.tenant_id, "tenant_id", 160)?;
    if let Some(organization_id) = &scope.organization_id {
        validate_required(organization_id, "organization_id", 160)?;
    }
    Ok(())
}

fn validate_required(value: &str, name: &str, max: usize) -> Result<()> {
    let value = value.trim();
    ensure!(
        !value.is_empty() && value.len() <= max && !value.chars().any(char::is_control),
        "{name} must contain 1-{max} printable bytes"
    );
    Ok(())
}

fn validate_optional_reference(value: Option<&str>, name: &str) -> Result<()> {
    if let Some(value) = value {
        validate_required(value, name, 255)?;
    }
    Ok(())
}

fn validate_clone_url(value: &str) -> Result<()> {
    validate_required(value, "clone_url", 2048)?;
    let url = reqwest::Url::parse(value).context("clone_url is invalid")?;
    ensure!(
        matches!(url.scheme(), "https" | "http")
            && url.host_str().is_some()
            && url.username().is_empty()
            && url.password().is_none()
            && url.query().is_none()
            && url.fragment().is_none(),
        "clone_url must be a credential-free HTTP(S) URL without query or fragment"
    );
    Ok(())
}

fn same_git_origin(endpoint: &str, clone_url: &str) -> bool {
    let Ok(endpoint) = reqwest::Url::parse(endpoint.trim()) else {
        return false;
    };
    let Ok(clone_url) = reqwest::Url::parse(clone_url.trim()) else {
        return false;
    };
    endpoint.scheme() == clone_url.scheme()
        && endpoint.host_str() == clone_url.host_str()
        && endpoint.port_or_known_default() == clone_url.port_or_known_default()
}
