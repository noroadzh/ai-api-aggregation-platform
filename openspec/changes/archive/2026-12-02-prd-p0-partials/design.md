# Design

## Context

Formal V1 已可售；本变更仅补齐 PRD P0 PARTIAL，沿用现有 `server/` 四层与 `web/` 控制台模式，不新开进程、不改双形态主干。

## Goals / Non-Goals

**Goals:** 渠道维批价、分位 half-up API、租户/模型限流、正文 TTL、Web 细角色、加权路由 + `/routing` 页。

**Non-Goals:** 租户 CRUD、审计 PG、F-02/F-05、OTel、OpenAPI 全量、`cmd/control`。

## Decisions

1. **价目匹配** — `PriceItem.ChannelID` 可选；`FindPrice(book, model, channelID)` 精确优先再回落。PG：`price_book_items` 增加可空 `channel_id`（migration），唯一键改为 `(book_id, model_alias, channel_id)`。
2. **分位** — `policy.MicroToDisplayMinor(micro int64) int64`；余额/账单 JSON 增字段；web `formatDisplayMinor`。
3. **限流** — 复用现有 limiter，key 字符串：`key:{id}`、`tenant:{tid}`、`tenant:{tid}:model:{m}`；配置 `rate_limit.tenant_rpm/tpm`、`tenant_model_rpm/tpm`（0=不启用该层）。
4. **正文 TTL** — 内存 ring/map + 过期清理即可（与审计内存同级）；配置项进 `logging`；不强制 PG。
5. **RBAC** — 去掉 `session.ts` 折叠；`Role` 扩枚举；`canAccessPath` / `canMutate`；AppShell 按角色显隐。
6. **路由** — `strategy` 增加 `score`；`Router` 持有 `Weights`；`hybrid` 保持现状以免破坏既有行为。新页 `RoutingPage` 调既有 GET/PUT `/api/admin/routing`。

## Risks / Trade-offs

- 价目唯一键变更需迁移兼容旧行（`channel_id` 空串）。
- 多层限流增加 Redis key；默认 0 关闭租户层以免行为突变。
- 正文留存在内存，多副本不共享——文档注明单实例语义。

## Migration Plan

- 新增 SQL migration（price_book channel_id）。
- 配置示例 YAML 增加注释项；默认不开启 body retention / tenant limits。

## Open Questions

无（已拍板：本轮仅 A 批）。
