# domainry-code-control

Domainry 编码环境控制面。它只保存 Workspace、Node 和待执行命令等编码域元数据：

- 不读取 Workspace Volume 或用户代码。
- 不持有 Docker/宿主机权限。
- 不运行 Goose Agent 推理。
- 本地开发只使用一个 SQLite 数据库。

第一版 API 提供 Node 注册/心跳、Workspace 生命周期调度、离线 Node 指令队列和 Runtime 连接路由。Control 还唯一拥有 GitProviderConnection、RepositoryBinding、不可变版本的 EnvironmentBlueprint、Environment 和 SessionIndex：组织级 GitProviderConnection 保存 Provider Endpoint 与 Secret Reference，RepositoryBinding 只引用连接并冻结仓库路径、默认分支和每用户环境上限。Environment 创建在同一个 SQLite `BEGIN IMMEDIATE` 事务内校验上限并生成稳定 Workspace；SessionIndex 只保存归属、状态、时间和用量引用，不接收消息、代码、Diff 或 Event Log。Control 只保存 Node 定期刷新的短期访问票据；超过三个心跳周期未上报时，本地 Node 进入 `sleeping`，云端和企业 Node 进入 `offline`，对应 Workspace 进入 `unavailable`。恢复心跳后状态自动回到 `online` 或 `busy`。

私有仓库只允许无凭据 HTTPS Clone URL，并且必须与 GitProviderConnection Endpoint 同源。Control 只把 `credential_secret_id` 放进 Node 启动策略，不签发租约、不读取 Secret Value，也不把凭据写入命令队列、Workspace 或 Runtime API。

Node 通过能力标签声明是否配置了硬配额 Workspace Volume Driver。`workspaceDiskBytes>0` 的 Workspace 只会分配到这类 Node；指定不支持配额的首选 Node 会被明确拒绝。`workspaceDiskBytes=0` 表示本地开发不要求硬配额，不会被 Control 偷换成软配额。

Heartbeat 同时携带 Runtime 的活跃 Run 数、安全检查点和本地快照状态。Control 在下发休眠前必须看到新鲜的 `active_runs = 0`；Node 随后通过 Runtime quiesce 原子禁止新 Run，生成安全检查点后才停止容器，避免“检查完成到停机之间又进入新 Run”的竞态。

Workspace 进入安全休眠且 Node 回报检查点后，Control 提供以下快照接口：

- `POST /v1/workspaces/{workspace_id}/snapshots`
- `GET /v1/workspaces/{workspace_id}/snapshots`
- `GET /v1/workspaces/{workspace_id}/snapshots/{snapshot_id}`
- `DELETE /v1/workspaces/{workspace_id}/snapshots/{snapshot_id}`

快照内容留在源 Node，Control 只保存状态、摘要和大小。当前没有跨 Node 传输或恢复，所以这不是自动迁移。

Control 必须使用一次发布产生的不可变 Runtime 镜像启动；Workspace 创建请求中的镜像字段会被服务端发布配置覆盖，浏览器不能选择任意 Runtime：

```bash
domainry-code-control \
  --runtime-image registry.example.com/domainry/code-runtime:0.1.0@sha256:<64位摘要>
```

Control 启动时还必须通过 `--model-token-file`（或 `DOMAINRY_MODEL_TOKEN_FILE`）配置权限为 `0600` 的 `domainry-model` resolve Token；模型服务默认地址为 `http://127.0.0.1:31940`，可用 `--model-endpoint` 修改。Environment Blueprint 以不可变版本冻结现成外部 Coding Agent Provider 与执行模式，Workspace 启动前由 Control 再解析一次企业模型策略；命令队列分别保存 Coding Agent 路由和模型路由事实及 Secret ID，不保存 API Key 或临时租约。

Node 首次登记 Ed25519 公钥，之后注册和每次 Heartbeat 都必须携带新鲜签名；同一个 `node_id` 不能静默替换公钥。生产网络仍需使用 TLS，并限制首次登记入口，因为首次公钥信任属于部署时的 enrollment 边界。

客户端先调用 `GET /v1/workspaces/{workspace_id}/connection` 获取 Runtime Endpoint 和普通短期 Token，再直接连接 Workspace Runtime。发送 Prompt/Steer 前另调用 `GET /v1/workspaces/{workspace_id}/conversation-context` 取得一次性消息上下文。Node 还会通过签名 Heartbeat 单独刷新一份 Control 专用短期 Token；该 Token 不返回客户端，只用于 Control 代理可信设备审批。

配置 `--relay-public-url`、`--relay-node-url` 和环境变量 `DOMAINRY_RELAY_SHARED_SECRET` 后，Control 还会分别给 Node 和 Client 签发短期 Relay 票据。Control 不转发 Relay 流量，也拿不到 Client/Node 之间的 AES-GCM 明文；共享签名密钥只存在于 Control 和独立 `domainry-code-relay` 服务。

除 Node 注册和 Heartbeat 外，Control HTTP 接口只接受 `domainry-console` 签发的两分钟短期主体上下文。用户入口由 Console 完成登录态、Capability、Data Scope 和设备所有权检查；服务入口由 Console 先验证 Identity 短期应用服务 Token，并按 Agent、Automation、Integration 三条独立 grant 派生不可伪造的来源。两类入口都使用 `DOMAINRY_CODE_CONTEXT_KEY_FILE` 指向的 32 字节 base64url HMAC 密钥签名；Control 使用同一 Secret 校验 issuer、audience、请求方法、完整 target、有效期和一次性 request ID，并要求设备断言与服务断言严格互斥。普通连接票据只要求 `code.connections.get`；Conversation Context 必须从独立端点以 `code.agent.prompt` 再授权。Control 用 `DOMAINRY_RUNTIME_CONVERSATION_SIGNING_KEY_FILE` 指向的 Ed25519 私钥签发该上下文；私钥只挂载给 Control，Node/Runtime 只得到公钥，且不能与 Console 身份密钥复用。浏览器不能直接访问 Control，也不存在 Control admin Token。

设备登记、公钥、所有权和可信级别唯一归 Console 的 `DeviceRegistration` 管理。高风险批准仍由设备 Ed25519 私钥签名；Console 把已核验的短期设备断言绑定进用户上下文，Control 校验设备为 `trusted`、签名公钥与断言一致，并按 Workspace 归属/Data Scope 授权后才转发给 Runtime。Control 不维护第二套设备库。

