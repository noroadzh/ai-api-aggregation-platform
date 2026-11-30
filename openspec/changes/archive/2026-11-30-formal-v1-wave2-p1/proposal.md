## Why

PRD P1 能力需在 V1.0 硬保障之上补齐：渠道分组与能力标签、价目 CRUD、账单明细、项目子账号、过载排队、响应缓存与 Key 预算展示。代码已在 Wave 2 落地，本 change **回溯补齐行为契约**。

## What Changes

- 渠道 `group`（official/relay/backup）与 `capabilities` 控制台/API/持久化；同优先级调度 official→relay→backup
- 价目表 `PUT /api/admin/price-books`、items upsert/delete；控制台 `/pricing`
- 账单 `GET /api/tenant/invoices/{id}/lines` + 控制台展开
- 用户/会话 `project_id`；Key 列表与用量按项目过滤；创建 Key 强制归属
- 并发满时有界排队（`queue_timeout_ms` / `queue_size`）
- 非流式响应缓存（`cache.ttl_seconds`）；令牌页预算 Progress

## Capabilities

### New Capabilities

- （无）加厚既有能力边界

### Modified Capabilities

- `channel-model-admin`：group / capabilities
- `channel-routing`：组内优先级
- `billing-pricing`：价目热更新 CRUD
- `control-plane-tenant`：发票明细、项目作用域 Key/用量
- `control-plane-admin`：价目写接口（若与 admin 面重叠则 delta 落 admin）
- `user-auth`：project 子账号
- `quota-ratelimit`：过载排队
- `gateway-http`：响应缓存头与命中语义

## Impact

- `server`：controlstore、routing、ratelimit/queue、cache、userstore、httpserver、conf
- `web`：ChannelList、PriceBookPanel、BillingList、UserList、ApiKeyList、App 路由
- 施工单：`.cursor/plan/20261130-formal-v1-wave2-impl.md`

## Note

**Retroactive**：实现与测试已存在；tasks 标为已完成。
