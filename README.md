# ai-api-aggregation-platform

对外商用、带多供应商结算的平台级 AI Gateway。

## 代码目录

| 程序 | 路径 | 技术 |
|---|---|---|
| 服务 | [`server/`](./server/) | Go |
| 前端 | [`web/`](./web/) | React + TypeScript |

## Agent / 文档入口

| 入口 | 路径 |
|---|---|
| Agent 约束 | [`AGENTS.md`](./AGENTS.md) |
| 统一开发流 | [`.cursor/rules/dev-workflow.mdc`](./.cursor/rules/dev-workflow.mdc) |
| 文档清单 | [`docs/00-文档清单.md`](./docs/00-文档清单.md) |
| 行为契约 | [`openspec/`](./openspec/) |
| 施工单 | [`.cursor/plan/`](./.cursor/plan/) |
| 子代理 | [`.cursor/agents/`](./.cursor/agents/) |

**形态**：SaaS + 私有化同源。**路线**：绿场自研（对标 OneAPI/LiteLLM/OpenRouter/NewAPI 能力，不 fork）。

方案与需求文档见 [`docs/00-文档清单.md`](./docs/00-文档清单.md)。

开发流程：Cursor **Plan 模式**对齐 → **Superpowers** 过程 skill → **OpenSpec** 写契约 → **`.cursor/plan`** 写施工单 → 子代理实现与验收。  
落盘：规格 → `openspec/`；施工 → `.cursor/plan/`（禁止 `docs/superpowers/`）。  
详见 [`AGENTS.md`](./AGENTS.md)、[`dev-workflow.mdc`](./.cursor/rules/dev-workflow.mdc)、[`superpowers-mapping.mdc`](./.cursor/rules/superpowers-mapping.mdc)、[`openspec-plan-workflow.mdc`](./.cursor/rules/openspec-plan-workflow.mdc)。
