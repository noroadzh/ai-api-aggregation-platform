# Design: control-plane-console-mvp

## Approach

- 在现有 `httpserver.Server` 注册控制面路由；会话与 API Key 鉴权分离（`Authorization: Bearer <session|api_key>` 按路径分流）。
- `application/control` 用例 + `domain/port` 仓储；`infrastructure/controlstore` 内存实现，可从 YAML 种子初始化。
- 会话：随机 token → 内存 map（role, tenant_id, exp）；演示用户硬编码于配置。
- 前端：`AuthContext` 调 login API；`api.client` 带 session token；失败时展示错误而非静默 mock（开发可保留 mock 开关，默认关）。

## Decisions

- 私有化 MVP：单进程数据面+控制面（详设允许）。
- Key 创建返回一次性 plaintext；存储仅 hash+prefix。
- 账单：种子 invoices；无批价引擎。

## Risks

- 内存会话重启丢失 — 可接受至 P2。
- 会话与数据面 Key 共用 Bearer 头 — 控制面路由不走 API Key authenticator。
