# Formal V1 Wave 2 Implementation Plan

> **For agentic workers:** Implement task-by-task; checkboxes track progress.

**OpenSpec**：`openspec/changes/archive/2026-11-30-formal-v1-wave2-p1/`（已 sync 主规格并归档）。

**Goal:** 补齐 P1：渠道分组/能力标签、价目 CRUD、账单明细、项目子账号、过载排队、响应缓存与 Key 预算展示。

**Architecture:** 在现有 `controlstore` / `httpserver` / Ant Design 控制台上加厚；路由感知 `Channel.Group`；价目与缓存挂在进程内可热更新；排队扩展 `ratelimit.Concurrency`。

**Tech Stack:** Go `server/`、React+antd `web/`、既有 PG `config_json`。

## Tasks

- [x] U-03/U-01: Channel.Group + Capabilities 贯通 API/持久化/控制台；路由同优先级按 official→relay→backup
- [x] B-02: `PUT /api/admin/price-books` + items upsert/delete；控制台价目页
- [x] 账单明细：`GET /api/tenant/invoices/{id}/lines` + BillingList 展开
- [x] F-04: User/Session `project_id`；列表/用量按项目过滤；用户管理可绑项目
- [x] R-07: `AcquireWait` 有界排队 + 超时；配置 `queue_timeout_ms` / `queue_size`
- [x] E-02: 非流式响应缓存 TTL；令牌页预算进度展示
- [x] 验收：`go test ./...`、`web` build`

## 非目标

Agent/MCP、语义缓存复杂策略、完整工单。
