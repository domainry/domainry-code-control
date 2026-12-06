mod api;
mod catalog;
mod console;
mod identity;
mod model;
mod relay;
mod store;

use anyhow::{Context, Result, ensure};
use clap::Parser;
use domainry_code_protocol::OciImage;
use std::net::SocketAddr;
use std::path::PathBuf;
use std::sync::Arc;

#[derive(Debug, Parser)]
#[command(name = "domainry-code-control")]
struct Args {
    #[arg(long, default_value = "127.0.0.1:31900")]
    listen: SocketAddr,
    #[arg(long, default_value_os_t = default_data_dir())]
    data_dir: PathBuf,
    #[arg(long, value_name = "REFERENCE@SHA256")]
    runtime_image: String,
    #[arg(long)]
    relay_public_url: Option<String>,
    #[arg(long)]
    relay_node_url: Option<String>,
    #[arg(long, default_value = "http://127.0.0.1:31940")]
    model_endpoint: String,
    #[arg(long)]
    model_token_file: Option<PathBuf>,
    #[arg(long)]
    console_context_key_file: Option<PathBuf>,
    #[arg(long)]
    runtime_conversation_signing_key_file: Option<PathBuf>,
    #[arg(long)]
    node_enrollment_key_file: Option<PathBuf>,
}

fn default_data_dir() -> PathBuf {
    std::env::var_os("HOME")
        .map(PathBuf::from)
        .unwrap_or_else(|| PathBuf::from("."))
        .join(".domainry-code-control")
}

#[tokio::main]
async fn main() -> Result<()> {
    tracing_subscriber::fmt().with_target(false).init();
    let args = Args::parse();
    let runtime_image = parse_runtime_image(&args.runtime_image)?;
    let relay = relay_issuer(args.relay_public_url, args.relay_node_url)?;
    let model_token_file = args
        .model_token_file
        .or_else(|| std::env::var_os("DOMAINRY_MODEL_TOKEN_FILE").map(PathBuf::from))
        .context("--model-token-file or DOMAINRY_MODEL_TOKEN_FILE is required")?;
    let model = model::ModelResolver::new(args.model_endpoint, model_token_file)?;
    let console_context_key_file = args
        .console_context_key_file
        .or_else(|| std::env::var_os("DOMAINRY_CODE_CONTEXT_KEY_FILE").map(PathBuf::from))
        .context("--console-context-key-file or DOMAINRY_CODE_CONTEXT_KEY_FILE is required")?;
    let console = console::ConsoleVerifier::new(console_context_key_file)?;
    let runtime_conversation_signing_key_file = args
        .runtime_conversation_signing_key_file
        .or_else(|| {
            std::env::var_os("DOMAINRY_RUNTIME_CONVERSATION_SIGNING_KEY_FILE")
                .map(PathBuf::from)
        })
        .context(
            "--runtime-conversation-signing-key-file or DOMAINRY_RUNTIME_CONVERSATION_SIGNING_KEY_FILE is required",
        )?;
    let conversation_signer =
        console::RuntimeConversationSigner::new(runtime_conversation_signing_key_file)?;
    let node_enrollment_key_file = args
        .node_enrollment_key_file
        .or_else(|| std::env::var_os("DOMAINRY_NODE_ENROLLMENT_KEY_FILE").map(PathBuf::from))
        .context("--node-enrollment-key-file or DOMAINRY_NODE_ENROLLMENT_KEY_FILE is required")?;
    let node_enrollment = identity::NodeEnrollmentVerifier::new(node_enrollment_key_file)?;
    let store = Arc::new(
        store::ControlStore::open(args.data_dir, runtime_image, relay, model, node_enrollment)
            .await?,
    );
    let offline_store = store.clone();
    tokio::spawn(async move {
        let mut interval = tokio::time::interval(std::time::Duration::from_secs(15));
        loop {
            interval.tick().await;
            if let Err(error) = offline_store.reconcile_offline_nodes().await {
                tracing::error!(%error, "Failed to reconcile offline Nodes");
            }
        }
    });
    let listener = tokio::net::TcpListener::bind(args.listen).await?;
    tracing::info!(address = %args.listen, "Domainry Code Control started");
    axum::serve(listener, api::router(store, console, conversation_signer)).await?;
    Ok(())
}

fn relay_issuer(
    public_url: Option<String>,
    node_url: Option<String>,
) -> Result<Option<relay::RelayIssuer>> {
    match (public_url, node_url) {
        (None, None) => Ok(None),
        (Some(public_url), Some(node_url)) => {
            let secret = std::env::var("DOMAINRY_RELAY_SHARED_SECRET")
                .context("DOMAINRY_RELAY_SHARED_SECRET is required when Relay is configured")?;
            Ok(Some(relay::RelayIssuer::new(public_url, node_url, secret)?))
        }
        _ => anyhow::bail!("--relay-public-url and --relay-node-url must be configured together"),
    }
}

fn parse_runtime_image(value: &str) -> Result<OciImage> {
    let (reference, digest) = value
        .rsplit_once('@')
        .context("--runtime-image must use REFERENCE@sha256:DIGEST")?;
    let hash = digest
        .strip_prefix("sha256:")
        .context("--runtime-image must be pinned by sha256 digest")?;
    ensure!(
        !reference.is_empty()
            && !reference.contains('@')
            && hash.len() == 64
            && hash
                .bytes()
                .all(|byte| byte.is_ascii_digit() || (b'a'..=b'f').contains(&byte)),
        "--runtime-image must use REFERENCE@sha256:DIGEST"
    );
    Ok(OciImage {
        reference: reference.to_string(),
        digest: digest.to_string(),
    })
}
