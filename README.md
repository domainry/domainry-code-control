# praxis-control

Praxis 编码环境控制面。当前镜像和 Compose/Helm 部署的唯一入口是 `cmd/praxis-control` Go Binary，固定监听 `31900`，同一进程提供：

- `GET /live` 与 `GET /ready`；
- `/api/control-management/v1/runtimes` 与 `/api/control-management/v1/workspaces` Human 管理读取 API；
- Source Owner 自持的前端 Module Descriptor 与不可变静态制品。

Control 只保存 Runtime、Workspace、Owner、Fencing 和命令等编码域元数据，不读取 Workspace Volume 或用户代码，不持有 Docker Socket/宿主机权限，也不运行 Goose Agent 推理。本地开发固定使用一个 SQLite 数据库；生产绑定支持 PostgreSQL、MySQL 和 TiDB。

Tenant 只从 Praxis Identity 验证后的 Human Principal 派生。管理 API 不接受请求自报 Tenant/User、Cookie 或 Console HMAC，且返回值物理省略 Runtime 内部 Endpoint、Owner Key、Secret、Token、Prompt、代码和工具输出。Console 只加载模块和通过精确 Audience Fetch Broker 转发浏览器请求，不拥有 Control DTO、页面或授权事实。

当前 Go 入口尚未接入 Node 注册、Runtime Driver、Environment/Repository/Session、Runtime Bootstrap 和 Connection Ticket。协议 v4 正式发布并完成 Identity/Node/Runtime 消费链之前，这些能力保持不可用，不恢复旧 HMAC、静态 Service Token 或跨仓源码依赖。旧 Rust/SQLite Control 已物理删除，Go Binary 是仓库唯一服务实现和部署入口。

## Go Control 当前状态

- Runtime 以 `tenant_id + user_id + execution_profile` 唯一分配，Workspace 只是用户 Runtime Volume 下的 `/workspaces/{workspace_id}` 目录；同一用户可以拥有多个 Workspace，但不再因此创建多个 Runtime。
- SQLite、PostgreSQL、MySQL、TiDB 共用同一套 typed SQL binding；开发环境固定使用单个 `data/control.db`，不使用 `go.work`、`replace`、vendor 或跨仓源码依赖。
- 管理读取 API 固定为 `/api/control-management/v1/runtimes` 和 `/api/control-management/v1/workspaces`。Tenant 只从已验证 Human Principal 派生，请求自报 Tenant/User Header 或 `tenant_id` Query 会被拒绝；当前页面要求显式 Tenant-wide `code.control_resources.read` Data Scope。
- 返回值不包含 Runtime 内部 Endpoint、Owner Key、Secret、Token、Prompt、代码或工具输出。管理 API 通过正式 `praxis-protocol/go/v9/managementhttp` 包执行唯一 Bearer、精确 Origin/Preflight、无 Cookie Credential、严格 JSON 和字段语义边界；Control 自己负责 Identity 验签/在线重鉴权、Tenant-wide Data Scope、数据库共享限流、幂等收据和低敏 Security Event。SQLite 集成测试及四方言 Query Contract 覆盖跨 Tenant、分页和敏感列缺失。
- Human Identity 客户端只用每次请求的用户 Bearer Token完成 Principal 解析与授权，不读取长期 Identity Service Token，并在发现相关长期 Token 环境变量时拒绝启动。已发布 Identity SDK 还不支持动态 Token Provider，因此 Control Workload Service Principal、Permission Reconcile、Runtime Bootstrap 和连接票据继续保持未接线，不能退回静态 Token。
- `frontend/` 已提供 Source Owner 自持的只读资源模块：Runtime/Workspace 两个 Tab、服务端筛选/排序/分页、Runtime-bound Workspace 关联查询、右侧详情 Sheet、桌面表格与窄屏紧凑列表，以及 `en-US`、`zh-CN`、`ja-JP` 三套独立语言文件。浏览器只通过 Console Fetch Broker 请求 `praxis-control` Audience，不读取 Bearer、不提交 Tenant，也不提供 Stop/Rebuild/Delete、终端、文件、内部 Endpoint 或凭据入口。构建制品由 Go Embed 固定并在初始化时核对 Descriptor、Route、Capability、Audience、Digest 与 SRI；同一个 HTTP Router 发布管理 API 和不可变前端制品，不增加第二端口。Go Router 已成为镜像和部署入口；真实 Praxis Identity、生产签名目录、统一 Edge 与浏览器验收仍是上线门槛。
- 前端响应解析采用精确字段白名单；若后端意外返回 `tenant_id`、Owner Key、内部 Endpoint、Runtime Token、Secret 或 Tool Output，整份响应会 fail closed。生产依赖经 npm 官方 Registry Audit 为 0；Go 依赖已提升到修复版 OpenTelemetry、`x/net` 与 gRPC，`govulncheck` 可达漏洞为 0。

