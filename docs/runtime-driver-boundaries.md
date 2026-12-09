# Runtime driver boundaries

Control owns desired Runtime state and scheduling facts. A driver may translate an already-authorized `RuntimeSpec` into infrastructure operations, but it cannot interpret tenant roles, issue identity, change resources, or read Workspace content.

## Driver matrix

| Driver | Trust and fault domain | Privilege | Connection | Persistent data | Failure behavior |
| --- | --- | --- | --- | --- | --- |
| Local Docker | One developer host; development only | The Control process can reach that host's Docker Engine | Runtime is published on loopback and is never advertised as a remote Node | One owner-scoped Docker volume with separate `workspaces`, `runtime`, and `home` subpaths | Docker unavailable, an unpinned image, missing isolation, or unexpected container state fails closed; no fallback to Remote Docker |
| Remote Docker | One hardened host per Node; a Node manages multiple user Runtimes | Only Node has Docker Engine access; Control has no socket or host path | Control uses the signed Node command channel; clients use a bounded direct route or Identity ticketed Relay route | Owner-scoped named volume on that Node; Runtime/container is disposable | Node loss marks observations stale; another driver is not selected implicitly; recovery must preserve owner/fencing identity |
| Kubernetes | Namespace, RuntimeClass, and isolated Runtime node pool | Control uses its narrow Kubernetes workload identity; Runtime ServiceAccount has no token or binding | ClusterIP Service through the Runtime Gateway; Relay is not required | Owner-scoped PVC plus Runtime-owned tmpfs bootstrap; Pod is disposable | API, admission, RuntimeClass, NetworkPolicy, UID receipt, or egress-policy failure rejects provisioning and cleans partial resources |

All drivers consume the same `RuntimeDriver` port and persist observations through the same typed Control repository. Driver choice cannot change authorization, owner identity, database predicates, Bootstrap claims, or Workspace commands.

## User Runtime storage

The allocation key is the verified `tenant_id + user_id + execution_profile`. One Runtime may host several Workspaces for that user. Docker and Kubernetes mount one owner volume with three `0700` subpaths:

- `/workspaces`: Workspace repository and Git state under `/workspaces/{workspace_id}`;
- `/runtime`: Runtime SQLite, Goose state, provider cache, and XDG data/config;
- `/home/praxis`: the current user's external Coding Agent login state.

Workspace deletion is a Runtime command. It first rejects active Runs, stages only `/workspaces/{workspace_id}` under a Runtime-private tombstone, commits the deletion result, then removes that tombstone. It does not delete the owner volume, sibling Workspaces, `/runtime`, or `/home/praxis`.

The current product treats Workspaces owned by the same verified user and execution profile as one trust domain. Directory boundaries prevent accidental cross-Workspace operations but are not described as a sandbox. If the product later allows mutually untrusted Workspaces for the same user, each Run must receive a child container, mount namespace, microVM, or equivalent isolation before that mode is enabled; a path-prefix check is insufficient.

## Capability boundaries

Snapshot or artifact transfer is not part of the base driver. A future upload port must accept an Identity-authorized, single-Runtime, single-object, single-purpose, short-lived capability. The driver and Node may stream bytes with that capability but may not hold an object-store account, bucket-wide credential, cloud identity, or reusable upload URL. Until that port exists, artifact upload is unavailable rather than emulated with host credentials.

The implemented Local Docker configuration and its fail-closed checks are documented in [local-docker-driver.md](./local-docker-driver.md).
