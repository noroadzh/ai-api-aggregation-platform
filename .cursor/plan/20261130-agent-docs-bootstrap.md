# Agent / Docs / Workflow Bootstrap Implementation Plan

> **For agentic workers:** 本计划记录仓库基建；后续功能开发走 OpenSpec change + 新 plan。REQUIRED：实现类任务用 `subagent-driven-development` 或 `executing-plans`。

**Goal:** 建立文档目录、OpenSpec、Cursor Plan、Superpowers 映射规则、工作流子代理与 `AGENTS.md`，使后续功能开发有统一落盘与编排入口。

**Architecture:** 契约在 `openspec/`，施工在 `.cursor/plan/`，人读文档在 `docs/`，过程 skill 用 Superpowers（路径覆盖禁止 `docs/superpowers/`），复杂取舍用 Cursor Plan 模式且结论落盘。

**Tech Stack:** OpenSpec CLI 2.x、Cursor rules/agents、Markdown 文档

## Global Constraints

- 执行 plan 只写 `.cursor/plan/`
- 行为口径只写 `openspec/`
- 不创建 `docs/superpowers/`

---

### Task 1: 目录与 OpenSpec 根

**Files:**
- Create: `docs/**`、`.cursor/plan/`、`.cursor/rules/`、`.cursor/agents/`、`openspec/`（含 explorations）

- [x] **Step 1:** 创建 `docs/01`～`04`、`docs/adr`、`.cursor/{plan,rules,agents}`
- [x] **Step 2:** `openspec init --tools cursor --language zh --scope project`
- [x] **Step 3:** 写入 `docs/00-文档清单.md`

### Task 2: 串联规则

**Files:**
- Create: `.cursor/rules/project-authority.mdc`
- Create: `.cursor/rules/superpowers-mapping.mdc`
- Create: `.cursor/rules/openspec-plan-workflow.mdc`

- [x] **Step 1:** 权威顺序规则
- [x] **Step 2:** Superpowers 路径覆盖与 skill 表
- [x] **Step 3:** Plan 模式 × OpenSpec × plan 标准流程

### Task 3: 工作流子代理与 AGENTS.md

**Files:**
- Create: `.cursor/agents/*.md`（explorer / spec / plan / applier / impl / verifier / reviewer）
- Create: `AGENTS.md`
- Modify: `openspec/config.yaml`

- [x] **Step 1:** 七个工作流子代理
- [x] **Step 2:** 根目录 `AGENTS.md`
- [x] **Step 3:** 充实 OpenSpec project context 与 artifact rules

### Task 4: 验收

- [x] **Step 1:** 确认关键路径存在且无 `docs/superpowers/`
- [ ] **Step 2:**（人工）重启 IDE 或重载窗口以刷新 OpenSpec skills / agents
- [ ] **Step 3:** 下一功能用 `openspec-propose` 开第一个业务 change
