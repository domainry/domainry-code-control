# Local Docker Runtime Driver

The Local Docker Driver is a development-only adapter owned by `praxis-control`. It talks to the Docker CLI on the same host and does not use the remote Node command protocol.

## Security contract

- `PRAXIS_CONTROL_DEVELOPMENT` must be `true`; production startup rejects `local_docker`.
- Runtime and Egress Broker images must already exist locally and must be pinned by `sha256` digest. The Driver never falls back to a mutable tag.
- Every user owns one labeled volume. The `workspaces`, `runtime`, and `home` subpaths are mounted separately. A quota-capable volume driver and an exact byte quota option are mandatory.
- Every Runtime gets a dedicated internal Docker network. It has no host gateway, Docker socket, host path, host namespace, device, added capability, or cloud credential environment.
- The Runtime port is dynamically allocated on `127.0.0.1` only. Connection registration rejects every other host and rejects Local Docker outside development mode.
- Public HTTPS leaves through the pinned Praxis Egress Broker. Its policy binds a short-lived destination allowlist to the Runtime container IP and rejects IP destinations such as cloud metadata addresses.
- The one-time Runtime Bootstrap is delivered only over Docker stdin. Output and errors from that sensitive command are cleared and never returned to logs.
- Every reconciliation re-inspects labels, image digest, resource limits, security options, mounts, environment, loopback port binding, and network peers. Drift stops the Runtime and fails closed.

## Required configuration

Set `driver` to `local_docker` in the Control Runtime configuration and set:

| Environment | Meaning |
| --- | --- |
| `PRAXIS_CONTROL_LOCAL_DOCKER_DATA_DIR` | Absolute private directory for the Egress policy |
| `PRAXIS_CONTROL_LOCAL_DOCKER_EGRESS_BROKER_IMAGE` | Pinned `praxis-node` image used with the `egress` command |
| `PRAXIS_CONTROL_LOCAL_DOCKER_EGRESS_DESTINATIONS` | Comma-separated HTTPS DNS destinations |
| `PRAXIS_CONTROL_LOCAL_DOCKER_VOLUME_DRIVER` | Quota-capable Docker volume driver |
| `PRAXIS_CONTROL_LOCAL_DOCKER_VOLUME_QUOTA_OPTION` | One `key=value` option containing exactly one `{bytes}` placeholder |
| `PRAXIS_CONTROL_LOCAL_DOCKER_VOLUME_OPTIONS` | JSON array of fixed `key=value` driver options |
| `PRAXIS_CONTROL_LOCAL_DOCKER_ADMISSION_TRUST_BUNDLE_FILE` | Optional absolute Guard admission trust bundle |
| `PRAXIS_CONTROL_LOCAL_DOCKER_DEVELOPMENT_IDENTITY_CONTAINER` | Optional trusted Identity container attached as `praxis-identity` |
| `PRAXIS_CONTROL_LOCAL_DOCKER_DEVELOPMENT_GATEWAY_CONTAINER` | Optional trusted Model Gateway container attached as `praxis-model` |
| `PRAXIS_CONTROL_LOCAL_DOCKER_DEVELOPMENT_GIT_BROKER_CONTAINER` | Optional trusted Git Broker container attached as `praxis-git-broker` |

If any configured trusted container, quota capability, pinned image, Docker security capability, or expected network topology is absent, Control refuses to start or provision a Runtime.
