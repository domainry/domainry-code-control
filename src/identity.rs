use anyhow::{Context, Result, ensure};
use base64::Engine;
use domainry_code_protocol::{
    NodeHeartbeatRequest, RegisterNodeRequest, TrustedApprovalRequest, UnixMillis,
    node_heartbeat_signing_payload, register_node_enrollment_payload,
    register_node_signing_payload, trusted_approval_signing_payload,
};
use ed25519_dalek::{Signature, Verifier, VerifyingKey};
use hmac::{Hmac, Mac};
use sha2::Sha256;
use std::path::PathBuf;
use std::sync::Arc;

const MAX_PROOF_CLOCK_SKEW_MILLIS: u64 = 2 * 60 * 1000;

#[derive(Clone)]
pub struct NodeEnrollmentVerifier {
    key: Arc<[u8]>,
}

impl NodeEnrollmentVerifier {
    pub fn new(key_file: PathBuf) -> Result<Self> {
        let encoded = std::fs::read_to_string(&key_file)
            .with_context(|| format!("read Node enrollment key {}", key_file.display()))?;
        let key = base64::engine::general_purpose::URL_SAFE_NO_PAD
            .decode(encoded.trim())
            .context("Node enrollment key must be base64url without padding")?;
        ensure!(key.len() == 32, "Node enrollment key must contain 32 bytes");
        Ok(Self { key: key.into() })
    }

    fn verify(&self, request: &RegisterNodeRequest, observed_at: UnixMillis) -> Result<()> {
        let enrollment = request
            .enrollment
            .as_ref()
            .context("Node enrollment authentication is required for first registration")?;
        let authentication = request
            .authentication
            .as_ref()
            .context("Node registration authentication is required")?;
        ensure!(
            enrollment.issued_at == authentication.issued_at,
            "Node enrollment timestamp does not match registration proof"
        );
        ensure_fresh(enrollment.issued_at, observed_at)?;
        let supplied = base64::engine::general_purpose::URL_SAFE_NO_PAD
            .decode(&enrollment.mac)
            .context("Node enrollment MAC is not valid base64url")?;
        let payload = register_node_enrollment_payload(request, enrollment.issued_at)?;
        let mut mac = Hmac::<Sha256>::new_from_slice(&self.key)?;
        mac.update(&payload);
        mac.verify_slice(&supplied)
            .context("Node enrollment authentication is invalid")
    }
}

pub fn verify_registration(
    request: &RegisterNodeRequest,
    registered_public_key: Option<&str>,
    registered_issued_at: Option<UnixMillis>,
    observed_at: UnixMillis,
    enrollment: &NodeEnrollmentVerifier,
) -> Result<UnixMillis> {
    let authentication = request
        .authentication
        .as_ref()
        .context("Node registration authentication is required")?;
    ensure_fresh(authentication.issued_at, observed_at)?;
    if let Some(registered_public_key) = registered_public_key {
        ensure!(
            registered_public_key == request.public_key,
            "Node public key does not match its registered identity"
        );
        ensure!(
            registered_issued_at.is_some_and(|value| authentication.issued_at.0 > value.0),
            "Node registration proof is stale or already consumed"
        );
    } else {
        enrollment.verify(request, observed_at)?;
    }
    verify(
        &request.public_key,
        &register_node_signing_payload(request, authentication.issued_at)?,
        &authentication.signature,
    )?;
    Ok(authentication.issued_at)
}

pub fn verify_heartbeat(
    request: &NodeHeartbeatRequest,
    registered_public_key: &str,
    observed_at: UnixMillis,
) -> Result<()> {
    let authentication = request
        .authentication
        .as_ref()
        .context("Node heartbeat authentication is required")?;
    ensure!(
        authentication.issued_at == request.sent_at,
        "Node heartbeat proof timestamp does not match sent_at"
    );
    ensure_fresh(authentication.issued_at, observed_at)?;
    verify(
        registered_public_key,
        &node_heartbeat_signing_payload(request, authentication.issued_at)?,
        &authentication.signature,
    )
}

pub fn verify_trusted_approval(
    request: &TrustedApprovalRequest,
    public_key: &str,
    observed_at: UnixMillis,
) -> Result<()> {
    ensure_fresh(request.authentication.issued_at, observed_at)?;
    verify(
        public_key,
        &trusted_approval_signing_payload(
            &request.workspace_id,
            &request.command,
            request.authentication.issued_at,
        )?,
        &request.authentication.signature,
    )
}

fn verify(public_key: &str, payload: &[u8], signature: &str) -> Result<()> {
    let public_key = base64::engine::general_purpose::URL_SAFE_NO_PAD
        .decode(public_key)
        .context("Public key is not valid base64url")?;
    let public_key: [u8; 32] = public_key
        .try_into()
        .map_err(|_| anyhow::anyhow!("Ed25519 public key must contain 32 bytes"))?;
    let signature = base64::engine::general_purpose::URL_SAFE_NO_PAD
        .decode(signature)
        .context("Signature is not valid base64url")?;
    let signature = Signature::from_slice(&signature).context("Ed25519 signature is invalid")?;
    VerifyingKey::from_bytes(&public_key)?
        .verify(payload, &signature)
        .context("Ed25519 signature verification failed")
}

fn ensure_fresh(issued_at: UnixMillis, observed_at: UnixMillis) -> Result<()> {
    ensure!(
        issued_at.0.abs_diff(observed_at.0) <= MAX_PROOF_CLOCK_SKEW_MILLIS,
        "Authentication proof is outside the allowed clock window"
    );
    Ok(())
}
