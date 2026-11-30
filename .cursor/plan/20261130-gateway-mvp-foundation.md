# Gateway MVP Foundation Implementation Plan

> **For agentic workers:** Use `openspec-apply-change` / `golang-senior`. Change: `openspec/changes/gateway-mvp-foundation/`.

**Goal:** 可运行 Go Gateway：OpenAI 兼容 Chat、API Key、渠道路由、OpenAI/Anthropic 适配、内存 usage。

**Architecture:** 标准库 HTTP；配置内存仓储；adapter 唯一上游出口；httptest stub 测。

**Tech Stack:** Go 1.22+，yaml.v3

**OpenSpec:** `openspec/changes/gateway-mvp-foundation/`（tasks.md）

---

按 `tasks.md` 1.1→7.2 执行；验收：`cd server && go test ./...`
