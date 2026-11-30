# 平台方案与文档包 Implementation Plan

> **For agentic workers:** 本计划为文档落盘；实现代码另开 OpenSpec change。REQUIRED：后续实现用 `subagent-driven-development` / `openspec-propose`。

**Goal:** 在已确认「双形态交付 + 绿场 Go/React」前提下，产出售前商务与需求设计文档包，作为后续 OpenSpec 与工程实现的口径源。

**Architecture:** 同源代码支撑 SaaS 多租户与私有化单租户；数据面 OpenAI 兼容 Gateway；控制面负责渠道、路由、计费结算、Key/风控与运营台。

**Tech Stack:** 文档 Markdown；工程约定 Go(`server/`) + React+TS(`web/`)；契约后续进 `openspec/`。

## Global Constraints

- 产品形态：双形态同源（SaaS + 私有化）
- 技术路线：绿场自研，不 fork OneAPI/NewAPI；可对标能力、可参考协议设计，不引入 AGPL 代码
- 人读文档在 `docs/`；施工单在 `.cursor/plan/`；禁止 `docs/superpowers/`

---

### Task 1: 售前与商务

**Files:**
- Create: `docs/01-售前与商务/解决方案建议书.md`
- Create: `docs/01-售前与商务/产品能力与商务口径.md`

- [x] 方案建议书（对外）
- [x] 能力对照竞品与商务分册口径

### Task 2: 需求与设计

**Files:**
- Create: `docs/02-需求与设计/PRD-AI-API聚合平台.md`
- Create: `docs/02-需求与设计/概要设计.md`
- Create: `docs/02-需求与设计/详细设计.md`
- Create: `docs/adr/0001-dual-form-greenfield.md`
- Modify: `docs/00-文档清单.md`

- [x] PRD / 概设 / 详设 / ADR / 清单更新

### Task 3: 后续工程（不在本次）

- [ ] `openspec-propose`：首个能力 change（建议：OpenAI 兼容 chat + 渠道抽象）
- [ ] `server/` Go module 与 `web/` Vite 脚手架
