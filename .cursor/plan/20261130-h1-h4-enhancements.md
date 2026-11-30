# H1–H4 增强 Implementation Plan

> **For agentic workers:** 按任务顺序实现；每任务结束后跑相关测试。Plan 正文在本文件（勿写到 docs/superpowers）。

状态：**已完成**（2026-11-30）

验证：`go test ./...`、`npm test`、`npm run test:e2e` 通过。

**Goal:** 补齐硬化后可选项：OIDC JWKS、会话 Redis、Grafana 样例、Playwright 冒烟。

**Architecture:**
- OIDC：`go-oidc` discovery + ID Token JWKS 校验；dev bypass 仍仅本地
- Session：可选 Redis `Store`，注入 userstore/controlstore；无 Redis 仍内存
- Observe：Compose profile `observe`（Prometheus + Grafana 仪表盘）
- E2E：web Playwright 登录页冒烟；CI 跑 build + e2e

## Tasks

### Task 1: H2 会话 Redis
- 新增 `server/internal/infrastructure/sessions/{memory,redis}.go`
- userstore / controlstore 可挂 Session Store
- main 在 `AIGW_REDIS_ADDR` 时挂载
- 单测：Put/Get + TTL

### Task 2: H1 OIDC discovery + JWKS
- 用 `go-oidc` 发现 endpoint、校验 id_token
- Keycloak Compose profile `oidc` + realm 样例 + 文档
- 单测：假 JWKS / 假 IdP HTTP server；dev bypass 回归

### Task 3: H3 Grafana
- `deploy/observe/` prometheus + grafana provisioning
- Compose profile `observe`
- 更新 `docs/04-运维与运营/可观测性.md`

### Task 4: H4 Playwright
- `web/e2e` + playwright.config；`npm run test:e2e`
- CI web job 增加 e2e
- 用例文档 FE 补一条

### Task 5: 文档/roadmap/验收
- 更新 Compose 文档、roadmap H1–H4 状态
- `go test ./...`、`npm test`、`npm run test:e2e`
