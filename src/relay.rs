use anyhow::{Result, ensure};
use base64::Engine;
use domainry_code_protocol::{
    NodeId, RelayAccess, RelayAudience, RelayTicketClaims, RuntimeId, UnixMillis, WorkspaceId,
};
use hmac::{Hmac, Mac};
use sha2::Sha256;

const NODE_TICKET_MILLIS: i64 = 24 * 60 * 60 * 1000;

#[derive(Clone)]
pub struct RelayIssuer {
    public_endpoint: String,
    node_endpoint: String,
    key: Vec<u8>,
}

impl RelayIssuer {
    pub fn new(public_endpoint: String, node_endpoint: String, secret: String) -> Result<Self> {
        ensure!(
            matches!(
                public_endpoint.split_once("://"),
                Some(("http" | "https", _))
            ),
            "Relay public endpoint must use http or https"
        );
        ensure!(
            matches!(node_endpoint.split_once("://"), Some(("http" | "https", _))),
            "Relay Node endpoint must use http or https"
        );
        ensure!(
            secret.as_bytes().len() >= 32,
            "Relay shared secret must be at least 32 bytes"
        );
        Ok(Self {
            public_endpoint: public_endpoint.trim_end_matches('/').to_string(),
            node_endpoint: node_endpoint.trim_end_matches('/').to_string(),
            key: secret.into_bytes(),
        })
    }

    pub fn issue_node(&self, node_id: &NodeId, issued_at: UnixMillis) -> Result<RelayAccess> {
        let expires_at = UnixMillis(issued_at.0.saturating_add(NODE_TICKET_MILLIS));
        Ok(RelayAccess {
            endpoint: self.node_endpoint.clone(),
            ticket: self.issue(RelayTicketClaims {
                audience: RelayAudience::Node,
                node_id: node_id.clone(),
                workspace_id: None,
                runtime_id: None,
                expires_at,
                nonce: uuid::Uuid::now_v7().to_string(),
            })?,
            expires_at,
        })
    }

    pub fn issue_client(
        &self,
        node_id: &NodeId,
        workspace_id: &WorkspaceId,
        runtime_id: &RuntimeId,
        expires_at: UnixMillis,
    ) -> Result<RelayAccess> {
        Ok(RelayAccess {
            endpoint: self.public_endpoint.clone(),
            ticket: self.issue(RelayTicketClaims {
                audience: RelayAudience::Client,
                node_id: node_id.clone(),
                workspace_id: Some(workspace_id.clone()),
                runtime_id: Some(runtime_id.clone()),
                expires_at,
                nonce: uuid::Uuid::now_v7().to_string(),
            })?,
            expires_at,
        })
    }

    fn issue(&self, claims: RelayTicketClaims) -> Result<String> {
        let payload = serde_json::to_vec(&claims)?;
        let payload = base64::engine::general_purpose::URL_SAFE_NO_PAD.encode(payload);
        let mut mac = Hmac::<Sha256>::new_from_slice(&self.key)?;
        mac.update(payload.as_bytes());
        let signature =
            base64::engine::general_purpose::URL_SAFE_NO_PAD.encode(mac.finalize().into_bytes());
        Ok(format!("{payload}.{signature}"))
    }
}
