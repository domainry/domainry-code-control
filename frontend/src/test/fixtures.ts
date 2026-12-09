export const runtimeWire = {
  runtime_id: "runtime-a", user_id: "user-a", execution_profile: "standard", driver: "kubernetes",
  image_reference: "registry.example.com/coding@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
  image_digest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", cpu_count: 4,
  memory_bytes: 8_589_934_592, volume_bytes: 53_687_091_200, pid_limit: 1024, idle_timeout_ms: 3_600_000,
  read_only_root_fs: true, security_profile_revision: "security-v1", network_policy_revision: "network-v1",
  fencing_revision: 4, state: "ready", observed_at_ms: 1_796_774_400_000, created_at_ms: 1_796_770_800_000, updated_at_ms: 1_796_774_400_000,
};

export const workspaceWire = {
  workspace_id: "workspace-a", runtime_id: "runtime-a", user_id: "user-a", execution_profile: "standard",
  relative_path: "/workspaces/workspace-a", state: "active", created_at_ms: 1_796_770_800_000, updated_at_ms: 1_796_774_400_000,
};
