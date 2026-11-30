# AI API 聚合平台 — Agent 约束

商用、带多供应商结算的平台级 AI Gateway。本文件只约束本仓库。

## 权威顺序

行为冲突时按此顺序取舍，并回报差异，不要静默改口径：

1. `openspec/specs/`（及进行中的 `openspec/changes/<name>/` delta）
2. `docs/02-需求与设计/` 概要设计（若已存在）
3. `docs/02-需求与设计/` 详细设计（若已存在）
4. 当前代码与测试

用户明示指令 > 本文件 / `.cursor/rules` / OpenSpec > Superpowers 默认路径。

## 文档与落盘

| 用途 | 路径 |
|---|---|
| 人读文档（方案/PRD/手册/ADR） | `docs/`（见 `docs/00-文档清单.md`） |
| 行为契约 | `openspec/` |
| 探索草稿 | `openspec/explorations/` |
| 施工单 | `.cursor/plan/<主题短名>.md` |
| 子代理 | `.cursor/agents/` |
| 项目规则 | `.cursor/rules/` |

禁止新建 `docs/superpowers/` 作为规格或施工正文。执行 plan 必须写在 `.cursor/plan/`，不要散落到仓库根或其它路径。

## Plan 模式 × Superpowers × OpenSpec

采用 **映射接入**：过程用 Superpowers skill，契约用 OpenSpec，施工用 `.cursor/plan`；复杂取舍先用 Cursor **Plan 模式**对齐，结论必须落盘。

细则见（均 alwaysApply 或与本文件一致）：

- `.cursor/rules/dev-workflow.mdc`（三件套总览）
- `.cursor/rules/superpowers-mapping.mdc`
- `.cursor/rules/openspec-plan-workflow.mdc`
- `.cursor/rules/project-authority.mdc`
- `.cursor/rules/code-layout.mdc`

典型顺序：

```text
Plan模式 / brainstorm / openspec-explore | architect
    → openspec-propose | spec-author
    → writing-plans | plan-author（.cursor/plan）
    → openspec-apply | change-applier / impl-executor
      → golang-senior | frontend-react | test-engineer | devops
    → TDD + systematic-debugging（遇障）
    → verification-before-completion | verifier
    → code-reviewer + boundary-reviewer
    → openspec-sync / archive（change 完成时）
```

OpenSpec 项目 skills 在 `.agents/skills/openspec-*`。

## 代码布局

| 程序 | 根目录 | 默认实现代理 |
|---|---|---|
| Go 服务 | `server/`（`cmd` 组合根 + `domain`/`application`/`interfaces`/`infrastructure`） | `golang-senior` |
| React+TS 前端 | `web/`（Vite；`app/`·`pages/`·`features/`·`components/`） | `frontend-react` |

服务与页面对目录隔离：见 `.cursor/rules/code-layout.mdc`。不要在仓库根散落业务 `src/`。

## 工作流与实现子代理

定义在 `.cursor/agents/`。同一时刻只有一个代理写同一个文件。

| 代理 | 职责 | 写权限 |
|---|---|---|
| `openspec-explorer` | 澄清与探索 | `openspec/explorations/`（经确认）；不改业务代码 |
| `architect` | 架构/ADR/概设详设 | `docs/adr/`、`docs/02-需求与设计/`、`openspec/explorations/` |
| `spec-author` | 写行为契约 | `openspec/` |
| `plan-author` | 写施工单 | `.cursor/plan/` |
| `golang-senior` | Go 服务实现 | `server/**` |
| `frontend-react` | React+TS 页面 | `web/**` |
| `test-engineer` | 测试与验收脚本 | 测试文件/夹具为主；见代理正文 |
| `devops` | 部署运维与交付文档 | `docs/03`、`docs/04`、`server/configs|scripts`、`deploy/` |
| `change-applier` | 按 OpenSpec tasks 编排实现 | 可委派/限于任务列出的目录；可更新 plan checkbox |
| `impl-executor` | 按 plan 单任务实现 | plan 当前任务列出的文件（不跨 `server/`↔`web/`） |
| `code-reviewer` | 代码质量复核 | 只读 |
| `verifier` | 完成门禁（命令证据） | 可选更新 plan 验收备注 |
| `boundary-reviewer` | 流程/写权限边界审查 | 只读 |

服务端 → `golang-senior`；前端 → `frontend-react`；补测 → `test-engineer`；架构变更 → `architect` 再 `spec-author`；部署手册/Compose → `devops`。合并前建议 `code-reviewer` + `boundary-reviewer` + `verifier`。不得跨 `server/`↔`web/` 混写。

## 技术方向与硬规则

- 形态：**双形态同源**（SaaS + 私有化）；路线：**绿场** Go + React，不 fork OneAPI/NewAPI（ADR 0001）
- 服务：Go，根目录 `server/`；前端：React + TypeScript，根目录 `web/`（默认 Vite）
- 概设硬规则 R-1～R-8 见 `docs/02-需求与设计/概要设计.md`
- 外部供应商调用必须可 stub；单测默认不打真实供应商网络；前端不打包真实密钥
- 人读方案/PRD/设计：`docs/01-售前与商务/`、`docs/02-需求与设计/`

## 改代码时

- 只改任务相关文件。行为变化先对照 `openspec/`；规格未覆盖的新行为先补规格再实现
- 匹配现有命名与布局（`server/` vs `web/`）；输入在系统边界校验；密钥与客户账单明文不得入库或进日志
- 不提交密钥、`.env`、供应商凭据、覆盖率产物与构建产物
- 未要求时不提交、不推送、不改 git config
