use anyhow::{Context, Result, ensure};
use domainry_code_protocol::{RuntimeModelRoute, Workspace};
use serde::{Deserialize, Serialize};
use serde_json::Value;
use std::collections::BTreeMap;
use std::path::{Path, PathBuf};

#[derive(Clone)]
pub struct ModelResolver {
    endpoint: String,
    token_file: PathBuf,
    http: reqwest::Client,
}

impl ModelResolver {
    pub fn new(endpoint: String, token_file: PathBuf) -> Result<Self> {
        let endpoint = endpoint.trim().trim_end_matches('/').to_string();
        ensure!(
            endpoint.starts_with("http://") || endpoint.starts_with("https://"),
            "Model endpoint must use http or https"
        );
        validate_token_file(&token_file)?;
        Ok(Self {
            endpoint,
            token_file,
            http: reqwest::Client::builder()
                .connect_timeout(std::time::Duration::from_secs(5))
                .timeout(std::time::Duration::from_secs(15))
                .build()?,
        })
    }

    pub async fn resolve(&self, workspace: &Workspace) -> Result<RuntimeModelRoute> {
        let token = read_token(&self.token_file)?;
        let response = self
            .http
            .post(format!("{}/v1/model-routes/resolve", self.endpoint))
            .bearer_auth(token)
            .json(&ResolveRequest {
                tenant_id: workspace.spec.tenant_id.clone(),
                organization_id: workspace.spec.organization_id.clone(),
                user_id: workspace.spec.owner_user_id.clone(),
                role: workspace.spec.owner_role.clone(),
                workspace_id: workspace.workspace_id.0.clone(),
                requested_model_id: workspace
                    .spec
                    .requested_model_id
                    .clone()
                    .unwrap_or_default(),
                required_capabilities: Capabilities {
                    tools: true,
                    vision: false,
                    reasoning: false,
                },
            })
            .send()
            .await?;
        let status = response.status();
        ensure!(
            status.is_success(),
            "Model route resolution failed with {status}"
        );
        let body = response.bytes().await?;
        let decision: RouteDecision = serde_json::from_slice(&body)?;
        ensure!(
            decision.decision == "allow",
            "Model route was denied: {}",
            decision.reason
        );
        let model = decision
            .model
            .context("Model route allowed without a model")?;
        ensure!(
            !decision.route_revision.trim().is_empty()
                && !model.model_id.trim().is_empty()
                && !model.provider.trim().is_empty()
                && !model.provider_model.trim().is_empty(),
            "Model route is incomplete"
        );
        let credential_secret_id = if workspace.spec.coding_agent_provider == "codex-acp" {
            None
        } else {
            let secret_id = model
                .credential
                .context("Model route has no credential for this Coding Agent")?
                .secret_id;
            ensure!(
                !secret_id.trim().is_empty(),
                "Model route credential is empty"
            );
            Some(secret_id)
        };
        Ok(RuntimeModelRoute {
            route_revision: decision.route_revision,
            model_id: model.model_id,
            provider: model.provider,
            provider_model: model.provider_model,
            params: model.params,
            credential_secret_id,
            input_micros_per_million: model.input_micros_per_million,
            output_micros_per_million: model.output_micros_per_million,
            max_output_tokens: model.max_output_tokens,
        })
    }
}

fn validate_token_file(path: &Path) -> Result<()> {
    let information = std::fs::metadata(path)
        .with_context(|| format!("Cannot stat Model token file {}", path.display()))?;
    #[cfg(unix)]
    {
        use std::os::unix::fs::PermissionsExt;
        let permissions = information.permissions().mode() & 0o777;
        ensure!(
            matches!(permissions, 0o400 | 0o600 | 0o440 | 0o640),
            "Model token file must be owner-readable or read-only to its dedicated service group"
        );
    }
    Ok(())
}

fn read_token(path: &Path) -> Result<String> {
    validate_token_file(path)?;
    let token = std::fs::read_to_string(path)?.trim().to_string();
    ensure!(
        token.len() >= 32,
        "Model token must be at least 32 characters"
    );
    Ok(token)
}

#[derive(Serialize)]
struct ResolveRequest {
    tenant_id: String,
    organization_id: String,
    user_id: String,
    role: String,
    workspace_id: String,
    requested_model_id: String,
    required_capabilities: Capabilities,
}

#[derive(Serialize)]
struct Capabilities {
    tools: bool,
    vision: bool,
    reasoning: bool,
}

#[derive(Deserialize)]
struct RouteDecision {
    decision: String,
    reason: String,
    route_revision: String,
    model: Option<CatalogEntry>,
}

#[derive(Deserialize)]
struct CatalogEntry {
    model_id: String,
    provider: String,
    provider_model: String,
    #[serde(default)]
    params: BTreeMap<String, Value>,
    credential: Option<SecretReference>,
    max_output_tokens: i64,
    input_micros_per_million: i64,
    output_micros_per_million: i64,
}

#[derive(Deserialize)]
struct SecretReference {
    secret_id: String,
}
