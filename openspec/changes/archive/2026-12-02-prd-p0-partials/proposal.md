# Proposal

## Why

PRD 审计显示 Formal V1 主体已齐，但仍有一批 **P0 PARTIAL**（渠道维批价、分位展示舍入、租户/模型限流、正文留存 TTL、控制台细角色、加权路由）未对齐 PRD/概设/详设，影响可售口径一致性。本变更只收口该批产品行为缺口。

## What Changes

- 价目支持可选 `channel_id` 覆盖；批价优先 `(model, channel)`，否则回落 model 级
- 余额/账单 API 增加 half-up 的 `*_display_minor`（分）；控制台统一按该字段展示
- 限流在 Key 维之外增加 tenant、tenant+model 层；任一维超限返回 429
- 可配置请求/响应正文留存 TTL（默认短或关闭），到期 purge，遵守 redact
- 控制台 session 保留 `admin|operator|readonly|user`；导航与写操作按角色裁剪
- 路由支持加权评分策略（概设公式）与独立 `/routing` 设置页（全局 + 作用域策略）

## Non-goals / 非目标

- F-02 上游归属/出账旋钮、F-05 SaaS SKU / MaxNodes 强制
- SaaS 租户 CRUD、审计落 PG、OpenAPI 全量、OTel、独立 `cmd/control`
- 语义缓存、Agent/MCP、工单系统（PRD §6）
- 不引入新上游供应商协议

## Capabilities

### New Capabilities

- `request-body-retention`: 数据面可选正文留存与 TTL 清理

### Modified Capabilities

- `billing-pricing`: 渠道维价目匹配；展示层分位舍入字段
- `quota-ratelimit`: tenant / tenant+model 限流层
- `channel-routing`: 加权 score 策略与 weights 配置
- `control-plane-auth`: 控制台细角色在会话与 UI 权限中的行为（API 已有 staff 分级则对齐前端）

## Impact

- `server/`：entity/policy 价目、chat 批价、ratelimit、routing、logging/reqlog、控制面路由/余额账单 JSON、可选 migration
- `web/`：价目编辑、金额展示、RBAC nav、Routing 页
- OpenSpec 主规格上述 capabilities；施工单 `.cursor/plan/prd-p0-partials.md`
