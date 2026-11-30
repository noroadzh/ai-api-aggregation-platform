## Context

正式版 Wave 1 已在代码落地；此前仅有 `.cursor/plan` 无 OpenSpec delta。本设计记录已选方案，供主规格 sync 与后续演进。

## Goals / Non-Goals

**Goals**

- 将 S-01 轮换、S-04 泄露扫描、B-01 耗时、用量日期筛选、生产强制持久化、S-07 许可告警固化为可验收 Scenario
- 与现有 `api-key-auth` / `usage-metering` / `alert-rules` / `dual-form` 增量合并，不另起平行规格

**Non-Goals**

- Wave 2（子账号、排队、价目 CRUD、缓存）— 见 `formal-v1-wave2-p1`
- 完整证书过期探测（仅许可 `ExpiresAt`）
- 语义缓存 / Agent / MCP

## Decisions

1. **轮换宽限期**：内存 + DB 存 `previous_key_hash`/`grace_until`；鉴权时 `SweepGrace`；配置小时数默认 24。
2. **泄露扫描**：仅扫描 assistant/流式聚合文本；告警 Meta 只带 pattern kind，不带匹配明文。
3. **latency_ms**：在 chat Complete/Stream settle 用墙钟写入 `UsageRecord`；PG 列 + CSV 导出。
4. **日期筛选**：控制面 `UsageRange` 按 `CreatedAt` 的 `YYYY-MM-DD` 闭区间过滤。
5. **require_persist**：启动期 fail-fast（非仅 readyz）；dev 可关。
6. **许可告警**：启动检查 + 12h ticker；事件类型 `license_expiring_soon` / `license_expired`。

## Risks / Trade-offs

- 宽限期内新旧 Key 均有效 → 轮换窗口泄露面略增；用短默认宽限缓解
- 泄露扫描为启发式 → 可能误报；仅告警不阻断请求

## Migration Plan

- SQL `008_key_rotate_usage_latency.sql`（已交付）
- Compose 配置 `require_persist: true`

## Open Questions

- 无（回溯变更；后续增量另开 change）
