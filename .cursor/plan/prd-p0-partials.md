# PRD P0 Partials Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development or openspec-apply-change. Checkbox tasks track progress.

**Goal:** 收口 PRD P0 PARTIAL：渠道维批价、分位 half-up、租户/模型限流、正文 TTL、Web 细角色、加权路由 + `/routing` 页。

**Architecture:** 沿现有 pricebook / ratelimit / routing / session 增量扩展；OpenSpec change `prd-p0-partials`。

**Tech Stack:** Go (`server/`)、React+TS (`web/`)、Postgres migration、内存正文 store。

**OpenSpec:** [`openspec/changes/prd-p0-partials/`](../../openspec/changes/prd-p0-partials/)（proposal / specs / design / tasks）

## Global Constraints

- 不改 F-02/F-05、租户 CRUD、审计 PG、OTel、OpenAPI 全量、`cmd/control`
- 外部供应商可 stub；单测不打真实上游
- 密钥与账单明文不进日志；正文留存遵守 redact
- 默认关闭 tenant 限流层与 body retention，避免行为突变

---

### Task 1: Billing channel price + display_minor

**Files:**
- Modify: `server/internal/domain/entity/pricing.go`, `server/internal/domain/policy/pricing.go`, `server/internal/application/chat/service.go`
- Modify: `server/internal/infrastructure/pricebook/store.go`, control price handlers
- Create: `server/migrations/012_price_channel.sql`
- Modify: `web/src/features/pricing/*`, billing/overview formatters
- Test: `server/internal/domain/policy/pricing_test.go`

**Interfaces:**
- Produces: `FindPrice(book, model, channelID)`, `MicroToDisplayMinor(micro int64) int64`

- [x] 1.1 红测 FindPrice / MicroToDisplayMinor
- [x] 1.2 绿测 + migration + chat/API/web 接线

### Task 2: Tenant/model rate limits

**Files:**
- Modify: `server/internal/infrastructure/conf/config.go`, `ratelimit/*`, `httpserver/server.go`
- Test: ratelimit 或 httpserver 测试

- [x] 2.1 多层 key Allow 红绿测
- [x] 2.2 conf 默认 0；Chat 路径叠层

### Task 3: Body retention TTL

**Files:**
- Create: `server/internal/infrastructure/reqlog/bodystore.go`（或同包）
- Modify: `reqlog/middleware.go`, `conf`, `cmd/gateway/main.go`
- Test: bodystore_test.go

- [x] 3.1 TTL 红绿测
- [x] 3.2 挂钩 middleware + purge

### Task 4: Web RBAC

**Files:**
- Modify: `web/src/features/auth/types.ts`, `session.ts`, `AuthContext.tsx`, `AppShell.tsx`, 各写操作页

- [x] 4.1 Role 枚举 + canMutate
- [x] 4.2 Nav/按钮裁剪

### Task 5: Score routing + page

**Files:**
- Modify: `server/internal/infrastructure/routing/router.go`, control routing handlers
- Create: `web/src/pages/RoutingPage.tsx`（或 features/routing）
- Modify: `App.tsx`, `AppShell.tsx`, Overview 去掉或精简策略 Select

- [x] 5.1 score 排序红绿测
- [x] 5.2 API weights + `/routing` 页

### Task 6: Verify

- [x] 6.1 `cd server && go test ./...`；`cd web && npm test`
- [x] 6.2 更新 `docs/00-文档清单.md` §五；勾选 openspec tasks
