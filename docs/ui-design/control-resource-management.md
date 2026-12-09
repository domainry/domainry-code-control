# Control 资源管理设计

状态：`Read-only source module and embedded distribution implemented / Go binary activation pending`

最后调研：2026-12-09

## 1. 产品目标

这个功能帮助租户运维管理员回答四个问题：

1. 当前租户有哪些用户 Runtime，它们是否可用；
2. 每个 Runtime 由谁使用、采用什么执行规格、关联哪些 Workspace；
3. Workspace 是否仍绑定正确的用户 Runtime，删除或异常状态是否正在收敛；
4. 发生问题时，应该查看哪一个 Source Owner 的详情，而不是直接取得容器、主机或 Secret 权限。

Source Owner 是 `praxis-control`。Console 只提供登录后的 Shell、菜单、Locale 和受限 Fetch，不持有本页 DTO、表格状态或业务操作。

### 目标用户与频率

| 用户 | 主要任务 | 频率 | 风险 |
| --- | --- | --- | --- |
| Tenant 运维管理员 | 查看本租户全部 Runtime/Workspace，识别失败、漂移或资源异常 | 每日、故障时高频 | 高：可见用户级资源归属 |
| Tenant 只读审计员 | 核对运行规格、镜像 Digest、策略 Revision 和生命周期时间 | 周期性 | 中：只读但数据范围较大 |
| 普通开发者 | 不使用租户级页面；从 Coding 工作流查看自己的 Workspace | 高频 | 本页面默认拒绝 |
| Praxis 平台运维 | 通过独立显式 Delegation 查看目标租户，不使用伪造 Tenant Query | 故障时 | 极高，后续单独设计 |

当前后端只发布 Tenant-wide `code.control_resources.read`。Owner/Org Data Scope 不会被提升为全租户读取；普通开发者自己的 Coding 入口不复用这个管理页。

### Job to Be Done

> 当租户内的编码环境不可用、资源异常或归属不清时，我希望在一个稳定的工作面中筛选 Runtime 和 Workspace，打开详情核对状态与配置事实，从而确定影响范围和下一步处理对象，而不用进入容器、数据库或宿主机。

### 成功判据

- 首屏在一次请求内给出当前资源列表和服务端总量，不由浏览器遍历分页计算；
- 用户在 30 秒内能定位指定 User、Runtime ID 或 Workspace ID；
- 从列表到完整非敏感详情不发生页面跳转；
- 跨 Tenant、自报 Tenant、缺少 Tenant-wide Data Scope 的请求没有任何资源行泄漏；
- 任何页面、DOM 属性、URL、日志和埋点都不存在 Runtime Endpoint、Owner Key、Token、Secret、Prompt、代码或 Tool Output；
- 键盘用户可以完成筛选、分页、打开/关闭详情并回到原行；
- `en-US`、`zh-CN`、`ja-JP` 三种语言在 1280px 和窄屏下均不产生操作遮挡。

## 2. 调研证据与设计取舍

| 来源 | 可借鉴点 | 不适用点 | 本设计取舍 |
| --- | --- | --- | --- |
| [Docker Desktop Containers view](https://docs.docker.com/desktop/use-desktop/container/) | 统一 Toolbar + Grid；搜索、运行态筛选、自定义列；行详情承载 Inspect/Stats 等次级信息；生命周期操作与状态紧邻 | Docker UI 面向本机操作者，允许 Exec、文件浏览、端口打开和底层路径，这些能力会越过 Praxis 租户与 Runtime 安全边界 | 保留紧凑表格、列选择和详情渐进披露；明确删除 Exec、文件、日志正文、内部 Endpoint、Mount 和端口入口 |
| [GitHub Codespaces：打开现有 Codespace](https://docs.github.com/en/codespaces/developing-in-a-codespace/opening-an-existing-codespace?tool=webui) | 列表同时呈现 Owner、规格和状态；停止与删除有不同生命周期语义；只允许用户打开自己的环境 | GitHub 把一个 Codespace 近似成一个工作环境；Praxis 是一个用户 Runtime 承载多个 Workspace | Runtime 是一级资源，Workspace 作为同一 Owner 下的逻辑项目；界面不能暗示“一 Workspace 一容器” |
| [GitHub Codespaces：停止与启动](https://docs.github.com/en/codespaces/developing-in-a-codespace/stopping-and-starting-a-codespace) | 清楚区分关闭客户端、停止计算和删除数据；停止保留持久数据，删除不可恢复 | Praxis 的停止还必须考虑 Active Run、Quiesce、Fencing 和多个 Workspace，不能照搬单环境按钮 | 文案必须说明“关闭页面不会停止 Runtime”；Stop 是受权操作且先检查 Active Run，Delete Workspace 与 Stop Runtime 分开设计 |
| [Carbon Data table](https://www.carbondesignsystem.com/building-blocks/core/components/data-table/guidelines) | Toolbar 放搜索、筛选、列设置；表格占据主内容宽度；排序和分页语义稳定；详情过多时使用 Side Panel；加载使用 Skeleton | Carbon 的通用 Batch Action 不代表本功能应该批量停止或删除 Runtime | 使用 TanStack Table 的服务端筛选/排序/分页和列显示；第一版不提供批量危险操作，避免扩大故障半径 |
| [WAI-ARIA Modal Dialog](https://www.w3.org/WAI/ARIA/apg/patterns/dialog-modal/) | Dialog 打开后焦点进入内部并被圈定，Escape 关闭，关闭后恢复到触发点；不可逆步骤初始焦点放在最安全操作 | 普通详情不是阻断式任务，不应全部做 Modal | 新增流程使用 Dialog；详情使用右侧 Sheet；危险操作使用 AlertDialog，默认焦点在取消按钮 |

## 3. 信息架构

模块导航只新增一个入口：`Code / Resources`。进入后保持一个主工作面，通过同级 Tab 切换两种权威投影：

- `Runtimes`：默认 Tab，面向运行主体、状态、资源和安全策略；
- `Workspaces`：面向逻辑项目、归属 Runtime、路径状态和生命周期。

`Nodes`、`Environments`、`Repositories`、`Sessions` 以后各自完成设计和 API 后才能加入；本页不使用空卡片或禁用菜单伪装已实现功能。

### 入口与出口

- 入口：Console 左侧 `Code → Resources`，需要模块描述和 `code.control_resources.read`；
- 详情出口：关闭 Sheet 回到原表格行与原筛选位置；
- 诊断出口：未来跳转到 Monitoring 的固定目标详情，不拼接任意 Grafana/Log 查询；
- Coding 出口：未来通过受限 Shell Navigation 打开用户自己的 Coding 工作流，不暴露 Runtime Endpoint；
- 无权限出口：展示固定无权限边界，不显示表格列、总量或筛选候选值。

## 4. 主工作面

### Desktop（≥ 1100px）

```text
┌──────────────────────────────────────────────────────────────────────────┐
│ Code / Resources                                           Refresh      │
│ Inspect tenant-owned coding runtimes and workspaces.                    │
│                                                                          │
│ [Runtimes] [Workspaces]                                                  │
│ ┌──────────────────────────────────────────────────────────────────────┐ │
│ │ Search ID or user   State ▾  Driver ▾  Profile ▾       Columns ▾    │ │
│ ├────────────┬──────────┬─────────┬──────────┬──────────┬─────────────┤ │
│ │ Runtime    │ User     │ Status  │ Driver   │ Resources│ Updated     │ │
│ ├────────────┼──────────┼─────────┼──────────┼──────────┼─────────────┤ │
│ │ runtime-a  │ user-a   │ Ready   │ K8s      │ 4 / 8 GB │ 2 min ago   │ │
│ └────────────┴──────────┴─────────┴──────────┴──────────┴─────────────┘ │
│ 1–25 of 84                                      Rows 25  ‹  1  2  3 › │
└──────────────────────────────────────────────────────────────────────────┘
                                              ┌────────────────────────────┐
                                              │ Runtime detail          × │
                                              │ status + identity facts   │
                                              │ resources                 │
                                              │ image + policy revisions  │
                                              │ related workspaces        │
                                              └────────────────────────────┘
```

- 页面 Header 不放业务危险操作；`Refresh` 是唯一全局动作；
- Tab 下方只有一个全宽 Table Panel，不叠加 KPI 卡片墙、说明卡和内联表单；
- 行点击打开宽度约 `480–560px` 的右侧 Sheet；行内只保留状态和最多一个明确的打开详情按钮，其他未来操作进 Overflow Menu；
- 表格使用紧凑 `sm` 密度，Toolbar、Row 和 Pagination 高度保持一致；
- 列设置是前端偏好，不改变后端授权字段集合。

### Narrow（< 900px）

```text
┌─────────────────────────────┐
│ Code / Resources            │
│ [Runtimes] [Workspaces]     │
│ [Search..................]  │
│ [State ▾] [More filters ▾] │
│ ┌─────────────────────────┐ │
│ │ Ready      runtime-a  › │ │
│ │ user-a · Kubernetes     │ │
│ │ 4 CPU · 8 GB · 2m ago  │ │
│ └─────────────────────────┘ │
│ ‹ Previous       Next ›     │
└─────────────────────────────┘
```

- 不把桌面表格横向压缩成不可读网格；切换为同一数据模型的紧凑列表；
- Sheet 在窄屏占满可用宽度，但保留标题、关闭按钮、焦点圈定和返回原行；
- 筛选使用 Popover/Sheet，不把所有 Select 从上到下平铺。

## 5. 字段与权限边界

### Runtime 列表默认列

| 列 | 来源 | 默认 | 说明 |
| --- | --- | --- | --- |
| Runtime | `runtime_id` | 显示 | 可复制非敏感 ID；不把 ID 放进第三方埋点 |
| User | `user_id` | 显示 | 仅当前 Tenant-wide Scope 可见 |
| Status | `state` | 显示 | 状态文字 + 图标，不只依赖颜色 |
| Driver | `driver` | 显示 | Kubernetes / Remote Docker / Local Docker |
| Profile | `execution_profile` | 可选 | 用户执行规格，不是企业角色 |
| Resources | CPU/Memory/Volume/PID | 显示 | 使用 `Intl.NumberFormat` 和 IEC 单位 |
| Updated | `updated_at_ms` | 显示 | 使用用户时区；Tooltip 显示完整时间 |
| Image | Reference + Digest | 仅详情 | Digest 默认截断，复制完整值 |
| Policy revisions | Security/Network Revision | 仅详情 | 不展示策略正文 |
| Fencing revision | `fencing_revision` | 仅详情 | 只读并解释为代际，不作为手工输入 |

明确禁止：内部 Runtime Endpoint、Owner Key、Container/Pod ID、HostPath、Node Token、Runtime Principal、Secret/Grant、Prompt、代码、Diff、Tool Output、日志正文。

### Workspace 列表默认列

`workspace_id`、User、Runtime ID、State、Execution Profile、Updated。`relative_path` 只在详情中显示固定 `/workspaces/{workspace_id}`；它不是宿主机路径，也不能变成可编辑字段。

### 筛选和排序

- 所有筛选、排序和分页都请求 Source Owner API；浏览器不下载全量数据再聚合；
- 切换 Tab、Filter、Sort 或 Page Size 后回到第一页；删除造成空页时回退到上一有效页；
- 当前 API 支持 State、Driver、User、Execution Profile、排序和分页；搜索 ID 尚未实现，UI 在 API 支持前不得伪造客户端搜索；
- URL 只保存非敏感表格状态，不保存 Tenant、Token、Endpoint 或授权 Revision。

## 6. 详情与未来操作

### Runtime Sheet

分为四个紧凑 Section，不使用卡片套卡片：

1. Identity：Runtime ID、User、Execution Profile、Driver、Node ID（仅 Remote Docker）；
2. Health：状态、最后观察时间、最后更新时间；
3. Immutable launch facts：Image Digest、Security/Network Policy Revision、Read-only Root FS、Fencing Revision；
4. Capacity：CPU、Memory、Volume、PID、Idle Timeout，以及关联 Workspace 列表。

### Workspace Sheet

显示 Workspace ID、User、Runtime ID、固定相对路径、状态、创建/更新时间。不存在文件浏览、代码预览、终端或 Secret 页面。

### 危险操作（后端尚未发布，UI 不显示占位按钮）

- `Stop Runtime`：普通确认 Dialog，说明会中止进程但保留用户 Volume；有 Active Run 时必须由后端拒绝并显示可行动原因；
- `Rebuild Runtime`：AlertDialog，展示 Image/Policy/Fencing 变化摘要，默认焦点为 Cancel；
- `Delete Workspace`：AlertDialog，必须显示影响范围、不可恢复事实和审计反馈；若同一 Runtime 仍有兄弟 Workspace，不得暗示 Runtime 会被删除；
- `Remove Runtime`：只有用户无 Workspace、无 Active Run 且空闲策略满足时才可出现，不能作为列表批量动作。

所有未来写动作必须具有精确 Endpoint Policy、唯一 Bearer、Exact Origin、Idempotency Key、在线 Reauthorization、Reason、Audit Feedback 和并发冲突处理。没有这些后端合同，不实现前端按钮。

## 7. 交互状态矩阵

| 状态 | 表格/页面表现 | 用户动作 | 安全要求 |
| --- | --- | --- | --- |
| 首次进入 | Header + Tab + 表格 Skeleton，保留最终列宽 | 等待、离开 | Skeleton 不伪造数量 |
| 加载 | 只替换主工作面，不遮挡整个 Shell | 可取消筛选请求 | 新请求取消旧请求，旧响应不能覆盖新状态 |
| 空态 | “No runtimes/workspaces in this tenant” + 刷新 | 刷新 | 不建议创建不存在的管理资源 |
| 部分数据 | 正常显示已有行，缺失 observation 显示 `Not reported` | 打开详情 | 缺测不是 Ready/Healthy |
| 成功 | 更新时间更新；保持筛选、页码和焦点 | 继续浏览 | 不在 Toast 中输出内部对象 |
| 字段错误 | Toolbar 对应筛选旁显示固定错误 | 修正筛选 | 不反射原始服务错误或 SQL |
| 服务错误 | 表格内 Error State + Retry | 重试 | 不清空已授权的旧数据前先标记 stale；不跨 Tenant 缓存 |
| 无权限 | 独立 Forbidden State | 返回 Shell | 不展示列名、总量、筛选候选值 |
| 跨 Tenant 拒绝 | 与无权限同级固定文案 | 返回 Shell | 不提示目标 Tenant 是否存在 |
| 并发冲突 | 未来写 Dialog 保留输入并提示重新加载 | Reload | 不自动覆盖新 Fencing Revision |
| 过期身份 | Shell 统一重新认证 | Re-authenticate | 模块不读取 Refresh Token |
| Rate limited | 表格内显示可重试倒计时 | 到期重试 | 遵守 `Retry-After`，不自动洪泛 |
| Offline/Timeout | 显示最后成功时间和 Offline | 手工重试 | 不把缓存数据标为实时 |
| 空页 | 自动请求上一有效页 | 无 | 不在浏览器猜测总量 |
| Drawer 数据已变化 | 显示 Stale Banner | Refresh detail | 不把旧详情用于写操作 |
| 危险操作中 | AlertDialog 锁定重复提交 | Cancel/等待 | Idempotency Key 只在内存，结果后清除 |

## 8. 可访问性

- Tab、筛选、表头排序、分页和 Sheet 全部可键盘操作，并有可见 Focus Ring；
- Sheet 打开时焦点移到标题或第一个有效控件，关闭后回到原表格行；
- Dialog/AlertDialog 使用 Radix/Shadcn 行为原语，Tab/Shift+Tab 圈定，Escape 关闭；危险操作初始焦点在 Cancel；
- 状态必须有文字；图标标记 `aria-hidden` 或提供准确 Label；
- 表格排序使用 `aria-sort`，加载使用 `aria-busy`，总量变化通过克制的 Live Region 通知；
- Motion 遵守 `prefers-reduced-motion`；Sheet 不使用大幅滑动或背景视差。

## 9. 国际化

前端模块必须分别维护：

```text
frontend/src/locales/en-US.ts
frontend/src/locales/zh-CN.ts
frontend/src/locales/ja-JP.ts
```

- 三个文件使用同一个类型化 Key 集；缺 Key、额外 Key和可见硬编码文案在测试中失败；
- 日期、持续时间、数量和字节数使用 `Intl.DateTimeFormat`、`Intl.RelativeTimeFormat`、`Intl.NumberFormat`；
- 英文 `Execution profile`、日文 `実行プロファイル` 等长标签进入列宽和窄屏回归；
- 未知 Locale 回退 `en-US`，模块不自行覆盖 Shell 注入的 Locale；
- 后端只返回稳定状态码和值，不按 Locale 返回翻译消息。

## 10. 实现合同

- React + TypeScript + Tailwind CSS + themed Shadcn/Radix；
- TanStack Table 使用服务端 Pagination/Filter/Sort；
- 当前没有时间序列 API，不安装 ECharts、不伪造趋势图；
- 前端 API Client 只接收 `/api/control-management/v1` 的显式 DTO；
- Console Module Descriptor 只能来自部署签名目录，Entry/Digest/API Audience 不允许 Tenant 自报；
- 模块 Fetch 只取得 `praxis-control` Audience 的短期 Human Token；模块不能读取 Refresh Token、Service Token 或 Runtime Principal；
- React 默认转义服务端文本；禁止 `dangerouslySetInnerHTML`，CSP 保持 `default-src 'none'` 的 API 响应和统一 Shell 的严格 Script Policy；
- 不使用 iframe，不跳转 Control 内部端口，不把 Node/Relay 做成独立空壳页面。

## 11. 实现前 Design Review Gate

| 门禁 | 结论 |
| --- | --- |
| 产品目标 | 通过：主任务是定位和核对租户资源，不是直接操纵容器 |
| 交互合理性 | 通过：单主工作面，Runtime/Workspace Tab，详情 Sheet |
| 视觉层级 | 通过：Header + Toolbar + Table + Sheet，无卡片墙和纵向堆砌 |
| 组件语义 | 通过：详情 Sheet、新增 Dialog、危险 AlertDialog；当前无新增入口 |
| 可访问性 | 设计通过，待实现键盘/Screen Reader 验收 |
| 国际化 | 设计通过，待三语言资源和长文案截图验收 |
| 安全最小披露 | 后端读取合同通过；写操作与模块签名合同未完成 |

结论：只读列表、详情原型和 Go 同端口发布已经完成；正式可用仍须接入真实 Praxis Identity、生产签名目录与统一 Edge。写操作 Endpoint Policy 完成前，不实现 Stop/Rebuild/Delete 按钮。

## 12. 实现与验证记录（2026-12-09）

### 已实现

- `frontend/` 由 `praxis-control` 自己维护 React/TypeScript 源码、API Contract、Scoped Tailwind Styles、Radix Sheet、TanStack Table、测试和可复现 Production Build；Console 不持有本页 DTO 或业务状态。
- 模块只导出 `mountPraxisControlResourcesModule`，只声明 `/code/resources`、`code.control_resources.read`、`praxis-control` Audience 和 `GET /api/control-management/v1/` Binding。浏览器请求中没有 Bearer、Cookie、Tenant/User Header 或 Tenant Query；认证凭据只能由 Shell Fetch Broker 注入。
- Runtime 与 Workspace 使用同一主工作面和两个同级 Tab。筛选、排序、分页均发给 Source Owner；桌面展示紧凑表格，窄屏切换为紧凑列表，详情使用 Radix 右侧 Sheet。
- 前端分别维护 `locales/en-US.ts`、`locales/zh-CN.ts`、`locales/ja-JP.ts`，使用类型化 Key 集和 `Intl` 格式化日期、数字、字节及持续时间；未知 Locale 固定回退英文。
- 响应 Parser 使用精确字段白名单。出现额外 `tenant_id`、Owner Key、内部 Endpoint、Runtime Token、Secret、Tool Output、错误 Relative Path 或不一致 Driver/Node/Observation 时，响应整体按 `invalid_response` 拒绝。
- 当前页面没有新增、Stop、Rebuild、Delete、Exec、文件、日志正文、复制凭据或跳转内部端口的入口；这不是用隐藏按钮代替授权，而是后端尚无安全写合同前不创建动作。

### 自动化状态矩阵结果

| 项目 | 结果 | 证据 |
| --- | --- | --- |
| 正常 Runtime/Workspace | 通过 | 两类严格 DTO 解析、列表渲染和详情 Sheet 测试 |
| 租户身份来源 | 通过 | Broker 请求不含 Tenant Query/Header；Go API 只从已验证 Principal 派生 |
| 敏感字段最小披露 | 通过 | `tenant_id`、Owner Key、Endpoint、Token、Secret、Tool Output 注入均使 Parser fail closed |
| 错误与旧数据 | 通过 | 401/403 清除旧数据；普通依赖错误只显示固定错误码映射并标记旧结果 stale |
| 空态、加载、重试、分页 | 代码完成 | UI 分支和服务端参数已实现；真实浏览器几何仍待验收 |
| Keyboard/Sheet | 部分通过 | Row 支持 Enter/Space；Radix 提供 Focus Trap、Escape 和 Focus Restore，组件测试覆盖 Escape 关闭；真实浏览器焦点路径仍待截图 |
| 国际化 | 代码通过 | 三个独立语言文件、类型检查和中/日/英文回退测试通过；真实 CJK 换行仍待截图 |
| Production Build | 通过 | Typecheck、9 项前端测试、Vite Build、连续构建 SHA-256 一致、模块安全扫描、npm 官方 Registry Audit 0 |
| Go API | 通过 | Test、Race、Vet、Build 和 `govulncheck` 可达漏洞 0 |

### 与 Design Brief 的偏差

1. 当前不提供 ID 模糊搜索和列显示偏好。后端只支持精确 User/Profile/Runtime 过滤，浏览器不能下载全量数据伪造搜索；列偏好也不得写入跨租户缓存或未经 Shell 约束的 Storage。
2. Module Descriptor 已随构建生成并绑定 Digest/SRI，Go Embed、单一 HTTP Router、Go 镜像入口和 Compose/Helm 配置均已完成；统一 Edge、真实 Identity 与生产签名目录尚未接入，所以不能把开发目录中的菜单合同当成生产可用。
3. 浏览器工具返回 `Local browser access is unavailable for this chat`。没有伪造桌面、窄屏或三语言截图；实际几何、CJK 换行、横向滚动、Focus Restore 和截图仍按 `UI-025/UI-037` 保持待验收。

Runtime 关联 Workspace 已按设计改为服务端过滤：`GET /workspaces?runtime_id=...` 仍从 Human Principal 派生 Tenant，SQL 同时约束 `w.tenant_id` 与关联 Runtime ID；同名/猜测的其他 Tenant Runtime 得到空结果。Sheet 最多读取服务端前 100 条并显示真实 Total，不遍历分页计算总量。
