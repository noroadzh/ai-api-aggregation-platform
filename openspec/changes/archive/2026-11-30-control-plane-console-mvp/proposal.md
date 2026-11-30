# Proposal: control-plane-console-mvp

## Why

数据面已可运行，控制台仍为 mock。需要最小控制面 API 与真实会话，使运营/租户页面可对接后端，并为后续 PG 持久化留仓储端口。

## What Changes

- 同进程暴露 `/api/admin/*` 与 `/api/tenant/*`（与数据面共用 `cmd/gateway`）
- 演示登录签发会话 token（Bearer）；按角色鉴权
- 渠道、模型别名、API Key、用量查询、账单列表（可种子数据）
- `web/` 脱 mock：登录与各 feature 调用真实 API
- 进程内可写仓储实现（P2 换 PG）

## Non-goals

- PostgreSQL/Redis 真落库、完整价目引擎、SaaS 自助注册、审计完备、限流产品化

## Capabilities

### New

- `control-plane-auth`：管理/租户登录与会话
- `control-plane-admin`：渠道与模型别名管理
- `control-plane-tenant`：Key / 用量 / 账单只读列表

## Impact

- `server/**`、`web/**`、OpenSpec specs
