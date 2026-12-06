use crate::store::ControlStore;
use anyhow::{Context, Result, ensure};
use axum::extract::{Request, State};
use axum::http::StatusCode;
use axum::middleware::Next;
use axum::response::Response;
use base64::Engine;
use domainry_code_protocol::{
    CONTROL_PRINCIPAL_AUDIENCE, CONTROL_PRINCIPAL_CONTEXT_VERSION, CONTROL_PRINCIPAL_HEADER,
    ControlDataScope, ControlPrincipalContext, ControlServiceSource,
    RUNTIME_CONVERSATION_CONTEXT_AUDIENCE, RUNTIME_CONVERSATION_CONTEXT_VERSION,
    RuntimeConversationAccess, RuntimeConversationContextClaims, RuntimeConversationSource,
    UnixMillis, WorkspaceId,
};
use ed25519_dalek::{Signer, SigningKey};
use hmac::{Hmac, Mac};
use sha2::Sha256;
use std::path::PathBuf;
use std::sync::Arc;

const CONSOLE_ISSUER: &str = "domainry-console";
const MAX_CONTEXT_LIFETIME_MILLIS: i64 = 2 * 60 * 1000;
const MAX_CLOCK_SKEW_MILLIS: i64 = 30 * 1000;

#[derive(Clone)]
pub struct ConsoleVerifier {
    key: Arc<[u8]>,
}

#[derive(Clone)]
pub struct RuntimeConversationSigner {
    key: Arc<SigningKey>,
}

#[derive(Clone)]
pub struct ConsoleAuthState {
    pub store: Arc<ControlStore>,
    pub verifier: ConsoleVerifier,
    pub conversation_signer: RuntimeConversationSigner,
}

#[derive(Debug, Clone, Copy)]
pub struct ResourceScope<'a> {
    pub tenant_id: &'a str,
    pub organization_id: &'a str,
    pub owner_user_id: &'a str,
}

impl ConsoleVerifier {
    pub fn new(key_file: PathBuf) -> Result<Self> {
        Ok(Self {
            key: read_hmac_key(key_file, "Console context")?,
        })
    }

    fn verify(&self, token: &str, method: &str, target: &str) -> Result<ControlPrincipalContext> {
        let (payload, signature) = token
            .trim()
            .split_once('.')
            .context("Console context token is malformed")?;
        ensure!(
            !payload.is_empty() && !signature.is_empty() && !signature.contains('.'),
            "Console context token is malformed"
        );
        let payload_bytes = base64::engine::general_purpose::URL_SAFE_NO_PAD
            .decode(payload)
            .context("Console context payload is not base64url")?;
        let signature = base64::engine::general_purpose::URL_SAFE_NO_PAD
            .decode(signature)
            .context("Console context signature is not base64url")?;
        let mut mac = Hmac::<Sha256>::new_from_slice(&self.key)?;
        mac.update(payload.as_bytes());
        mac.verify_slice(&signature)
            .context("Console context signature is invalid")?;
        let context: ControlPrincipalContext =
            serde_json::from_slice(&payload_bytes).context("Console context payload is invalid")?;
        let observed_at = now().0;
        ensure!(
            context.contract_version == CONTROL_PRINCIPAL_CONTEXT_VERSION
                && context.issuer == CONSOLE_ISSUER
                && context.audience == CONTROL_PRINCIPAL_AUDIENCE,
            "Console context contract, issuer, or audience is invalid"
        );
        ensure!(
            context.request_method == method && context.request_target == target,
            "Console context is bound to another request"
        );
        ensure!(
            context.issued_at.0 <= observed_at + MAX_CLOCK_SKEW_MILLIS
                && context.expires_at.0 > observed_at
                && context.expires_at.0 - context.issued_at.0 <= MAX_CONTEXT_LIFETIME_MILLIS,
            "Console context is expired or outside its allowed lifetime"
        );
        for (value, name) in [
            (&context.tenant_id, "tenant_id"),
            (&context.user_id, "user_id"),
            (&context.role_key, "role_key"),
            (&context.authorization_revision, "authorization_revision"),
            (&context.request_id, "request_id"),
            (&context.grant.permission, "permission"),
        ] {
            ensure!(
                !value.trim().is_empty(),
                "Console context {name} is required"
            );
        }
        match (&context.device, &context.service) {
            (Some(device), None) => {
                ensure!(
                    !device.device_id.0.trim().is_empty() && !device.platform.trim().is_empty(),
                    "Console context device identity is required"
                );
            }
            (None, Some(service)) => {
                ensure!(
                    !service.subject_id.trim().is_empty() && service.subject_id == context.user_id,
                    "Console context service identity is invalid"
                );
            }
            _ => anyhow::bail!(
                "Console context requires exactly one device or service identity assertion"
            ),
        }
        ensure!(
            !context.grant.data_scopes.is_empty(),
            "Console context requires at least one Data Scope"
        );
        ensure!(
            !context.capabilities.is_empty()
                && context.capabilities.len() <= 512
                && context
                    .capabilities
                    .iter()
                    .all(|value| !value.trim().is_empty() && value.len() <= 256)
                && context
                    .capabilities
                    .iter()
                    .any(|value| value == &context.grant.permission),
            "Console context Capability snapshot is invalid"
        );
        Ok(context)
    }
}

impl RuntimeConversationSigner {
    pub fn new(key_file: PathBuf) -> Result<Self> {
        let encoded = std::fs::read_to_string(&key_file).with_context(|| {
            format!(
                "read Runtime Conversation signing key {}",
                key_file.display()
            )
        })?;
        let key = base64::engine::general_purpose::URL_SAFE_NO_PAD
            .decode(encoded.trim())
            .context("Runtime Conversation signing key must be base64url without padding")?;
        let key: [u8; 32] = key.try_into().map_err(|_| {
            anyhow::anyhow!("Runtime Conversation signing key must contain 32 bytes")
        })?;
        Ok(Self {
            key: Arc::new(SigningKey::from_bytes(&key)),
        })
    }

    pub fn issue(
        &self,
        principal: &ControlPrincipalContext,
        workspace_id: WorkspaceId,
        organization_id: String,
    ) -> Result<RuntimeConversationAccess> {
        let (source, sender_id) = match (&principal.device, &principal.service) {
            (Some(device), None) => {
                let source = match device.platform.as_str() {
                    "desktop" => RuntimeConversationSource::Desktop,
                    "web" => RuntimeConversationSource::Web,
                    "mobile" => RuntimeConversationSource::Mobile,
                    _ => anyhow::bail!(
                        "Console context device platform cannot send Conversation messages"
                    ),
                };
                (source, device.device_id.0.clone())
            }
            (None, Some(service)) => {
                let source = match service.source {
                    ControlServiceSource::Agent => RuntimeConversationSource::Agent,
                    ControlServiceSource::Automation => RuntimeConversationSource::Automation,
                    ControlServiceSource::Integration => RuntimeConversationSource::Integration,
                    ControlServiceSource::Runtime => anyhow::bail!(
                        "Runtime service identity cannot originate Conversation messages"
                    ),
                };
                (source, service.subject_id.clone())
            }
            _ => {
                anyhow::bail!("Console context requires exactly one Conversation sender assertion")
            }
        };
        let issued_at = now();
        let expires_at = UnixMillis(issued_at.0 + MAX_CONTEXT_LIFETIME_MILLIS);
        let claims = RuntimeConversationContextClaims {
            contract_version: RUNTIME_CONVERSATION_CONTEXT_VERSION.to_string(),
            audience: RUNTIME_CONVERSATION_CONTEXT_AUDIENCE.to_string(),
            context_id: principal.request_id.clone(),
            tenant_id: principal.tenant_id.clone(),
            organization_id,
            user_id: principal.user_id.clone(),
            role_key: principal.role_key.clone(),
            authorization_revision: principal.authorization_revision.clone(),
            capabilities: principal.capabilities.clone(),
            workspace_id,
            device_id: sender_id,
            source,
            issued_at,
            expires_at,
        };
        let payload =
            base64::engine::general_purpose::URL_SAFE_NO_PAD.encode(serde_json::to_vec(&claims)?);
        let signature = base64::engine::general_purpose::URL_SAFE_NO_PAD
            .encode(self.key.sign(payload.as_bytes()).to_bytes());
        Ok(RuntimeConversationAccess {
            token: format!("{payload}.{signature}"),
            expires_at,
        })
    }
}

pub async fn authenticate_console(
    State(state): State<ConsoleAuthState>,
    mut request: Request,
    next: Next,
) -> Result<Response, (StatusCode, String)> {
    let token = request
        .headers()
        .get(CONTROL_PRINCIPAL_HEADER)
        .and_then(|value| value.to_str().ok())
        .ok_or((
            StatusCode::UNAUTHORIZED,
            "Console context is required".to_string(),
        ))?;
    let target = request
        .uri()
        .path_and_query()
        .map(|value| value.as_str())
        .unwrap_or_else(|| request.uri().path());
    let context = state
        .verifier
        .verify(token, request.method().as_str(), target)
        .map_err(unauthorized)?;
    state
        .store
        .consume_console_request(&context.request_id, context.expires_at)
        .await
        .map_err(unauthorized)?;
    request.extensions_mut().insert(context);
    request
        .extensions_mut()
        .insert(state.conversation_signer.clone());
    Ok(next.run(request).await)
}

pub trait ControlPrincipalAuthorization {
    fn authorize(&self, permission: &str, scope: ResourceScope<'_>) -> Result<()>;
}

impl ControlPrincipalAuthorization for ControlPrincipalContext {
    fn authorize(&self, permission: &str, scope: ResourceScope<'_>) -> Result<()> {
        ensure!(
            self.grant.permission == permission,
            "Console context does not grant this operation"
        );
        ensure!(
            self.tenant_id == scope.tenant_id,
            "Resource belongs to another tenant"
        );
        let allowed = self
            .grant
            .data_scopes
            .iter()
            .any(|data_scope| match data_scope {
                ControlDataScope::All => true,
                ControlDataScope::Owner => {
                    !scope.owner_user_id.is_empty() && self.user_id == scope.owner_user_id
                }
                ControlDataScope::Org => {
                    !scope.organization_id.is_empty()
                        && self.organization_id == scope.organization_id
                }
                ControlDataScope::OrgChild | ControlDataScope::TargetOrg => {
                    !scope.organization_id.is_empty()
                        && (self.organization_id == scope.organization_id
                            || self
                                .organization_scope_ids
                                .iter()
                                .any(|value| value == scope.organization_id))
                }
            });
        ensure!(allowed, "Console context Data Scope denies this resource");
        Ok(())
    }
}

impl ControlStore {
    pub async fn consume_console_request(
        &self,
        request_id: &str,
        expires_at: UnixMillis,
    ) -> Result<()> {
        let mut tx = self.pool.begin_with("BEGIN IMMEDIATE").await?;
        sqlx::query("DELETE FROM console_request_nonces WHERE expires_at <= ?")
            .bind(now().0)
            .execute(&mut *tx)
            .await?;
        let inserted = sqlx::query(
            "INSERT OR IGNORE INTO console_request_nonces (request_id, expires_at) VALUES (?, ?)",
        )
        .bind(request_id)
        .bind(expires_at.0)
        .execute(&mut *tx)
        .await?;
        ensure!(
            inserted.rows_affected() == 1,
            "Console context request_id was already consumed"
        );
        tx.commit().await?;
        Ok(())
    }
}

fn unauthorized(error: impl std::fmt::Display) -> (StatusCode, String) {
    (StatusCode::UNAUTHORIZED, error.to_string())
}

fn read_hmac_key(key_file: PathBuf, label: &str) -> Result<Arc<[u8]>> {
    let encoded = std::fs::read_to_string(&key_file)
        .with_context(|| format!("read {label} key {}", key_file.display()))?;
    let key = base64::engine::general_purpose::URL_SAFE_NO_PAD
        .decode(encoded.trim())
        .with_context(|| format!("{label} key must be base64url without padding"))?;
    ensure!(key.len() == 32, "{label} key must contain 32 bytes");
    Ok(key.into())
}

fn now() -> UnixMillis {
    UnixMillis(
        std::time::SystemTime::now()
            .duration_since(std::time::UNIX_EPOCH)
            .unwrap_or_default()
            .as_millis() as i64,
    )
}
