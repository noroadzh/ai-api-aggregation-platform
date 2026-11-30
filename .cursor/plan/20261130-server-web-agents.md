# server/web 分目录与实现子代理

**Goal:** 服务与前端分目录，并增加 Go / React+TS 实现子代理。

**Architecture:** `server/` 归 `golang-senior`，`web/` 归 `frontend-react`；工作流代理编排时不得跨端混写。

---

### Task 1: 目录

- [x] 创建 `server/{cmd,internal,pkg,configs,scripts}` 与 README
- [x] 创建 `web/{src,public}` 与 README

### Task 2: 子代理与约束

- [x] `.cursor/agents/golang-senior.md`
- [x] `.cursor/agents/frontend-react.md`
- [x] `code-layout.mdc` + 更新 `AGENTS.md` / reviewer / openspec config / README / 文档清单

### Task 3: 后续（未做）

- [ ] 首个 Go module / 入口 change（`golang-senior`）
- [ ] 首个 Vite+React+TS 脚手架 change（`frontend-react`）
