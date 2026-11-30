# AI API 聚合平台

对外商用、带多供应商结算的平台级 **AI Gateway**。对标 OneAPI / NewAPI / LiteLLM / OpenRouter 等公开能力，**自研绿场**（不 fork），同一代码基支持 **SaaS 多租户** 与 **私有化单租户**（部署配置切换）。

| 拍板项 | 结论 | 出处 |
|---|---|---|
| 形态 | SaaS + 私有化双形态同源 | [ADR 0001](./docs/adr/0001-dual-form-greenfield.md) |
| 技术栈 | Go 服务 + React/TS 控制台 | 同上 |
| 上游 | OpenAI / Anthropic（首发）+ Azure / Gemini / Bedrock / OpenAI 兼容 | [PRD](./docs/02-需求与设计/PRD-AI-API聚合平台.md) |
| 计费货币 | USD + CNY；内部 micro，对客到分 | [计费货币与汇兑口径](./docs/01-售前与商务/计费货币与汇兑口径.md) |
| 私有化许可 | 软件许可（非 LLM 转售牌照） | [私有化许可模型说明](./docs/01-售前与商务/私有化许可模型说明.md) |
| 存储 | PostgreSQL + Redis | [ADR 0004](./docs/adr/0004-postgres-redis.md) |
| 正式版 | Formal V1 可售基线已齐 | 见下方进度 |

## 当前进度

| 里程碑 | 状态 | 说明 |
|---|---|---|
| 售前 / 需求 / 概设详设 / ADR | 已落地 | [`docs/00-文档清单.md`](./docs/00-文档清单.md) |
| M1 数据面 Gateway | 已完成 | Chat 流式、多适配器、路由 failover、Key/限流/计量 |
| M2 控制台 + 控制面 API | 已完成 | 渠道 / 模型 / 价目 / Keys / 项目·部门 / 用量 / 账单 / 审计；`web/` 已接线 |
| M3 双形态 + PG/Redis | 已完成 | `configs/private\|saas.example.yaml`；Compose；`require_persist` 生产强制 |
| M4 / Formal V1 | 已完成 | Key 轮换宽限期、泄露扫描、许可/证书告警、正式版文档口径 |
| Wave 2 + 加厚 | 已完成 | 渠道分组、排队/缓存、价目 CRUD+PG、部门配额、edits/speech、作用域路由策略 |
| PRD soft gaps | 已收口 | 成功率健康、Key 权重、可解释路由头、结算/部门成本导出 |

**归档 OpenSpec：** [`openspec/changes/archive/`](./openspec/changes/archive/)（含 `formal-v1-*`、`v1-thicken-gaps`、`prd-soft-gaps`）。主规格：[`openspec/specs/`](./openspec/specs/)。

**数据面：** `/v1/chat/completions`（流式）、`/v1/models`、embeddings / images（含 edits）/ audio（transcriptions + speech）、`/healthz` `/readyz` `/metrics`。

**控制台：** 总览、渠道、模型、价目、令牌、项目/部门、用量（含结算/部门成本 CSV）、账单、用户、钱包、审计、个人中心。演示账号：`admin` / `admin-demo`，`user` / `user-demo`。

**测试：** [`docs/05-测试/`](./docs/05-测试/)；`cd server && go test ./...`；`cd web && npm test` / `npm run test:e2e`；CI：`.github/workflows/ci.yml`。

**一键本地栈：** `cd deploy && docker compose up -d --build` → `http://localhost:8080`；可选 `--profile oidc` / `--profile observe`；持久化验收 `./scripts/acceptance-persist.sh`。

## 仓库结构

```text
.
├── server/                 # Go：数据面 Gateway（企业分层）
│   ├── cmd/gateway/        # 组合根
│   ├── configs/            # 示例配置（勿提交真实密钥）
│   ├── migrations/         # PostgreSQL 迁移
│   └── internal/
│       ├── domain/         # 实体 / 端口 / 策略
│       ├── application/    # 用例
│       ├── interfaces/     # HTTP
│       └── infrastructure/ # 鉴权、路由、Provider、计量、告警…
├── web/                    # Vite + React + TS + Ant Design 控制台
│   └── src/
│       ├── app/ pages/ features/
│       ├── components/{ui,layout}
│       └── api/ types/ styles/
├── deploy/                 # Compose 全栈（Gateway + PG + Redis，可选 OIDC/Observe）
├── docs/                   # 人读文档（售前 / 设计 / 交付 / 运维 / 测试）
├── openspec/               # 行为契约（specs + archived changes）
├── .cursor/plan/           # 施工单
├── .cursor/agents/         # 子代理定义
└── AGENTS.md               # Agent 总约束
```

跨端边界：`server/` 与 `web/` 不得混写；共享 API 形状先 OpenSpec / 详设，再改两端。

## 快速开始

### 前置

- Go（建议 1.22+；本机可用 `~/.local/go`）
- Node.js 20+（前端）
- 可选：Docker Compose（PG/Redis 全栈）

### 1. 启动 Gateway（含控制台）

先构建前端静态资源：

```bash
cd web && npm install && npm run build && cd ..
```

```bash
export PATH="$HOME/.local/go/bin:$PATH"   # 若 Go 装在用户目录
cd server
cp configs/private.example.yaml configs/gateway.local.yaml   # 或 saas.example.yaml；本地改密钥，勿提交
# 编辑 gateway.local.yaml：替换 demo API Key 与上游 api_key
go test ./...
go run ./cmd/gateway -config configs/gateway.local.yaml -web ../web/dist
# 默认监听 :8080 —— 浏览器打开 http://127.0.0.1:8080/
```

开发态可用 `cd web && npm run dev`（:5173，API 代理到 :8080）。

示例请求（示例配置中的 demo Key）：

```bash
curl -s http://127.0.0.1:8080/healthz

curl -s http://127.0.0.1:8080/v1/models \
  -H 'Authorization: Bearer sk-demo-local-change-me'

curl -s http://127.0.0.1:8080/v1/chat/completions \
  -H 'Authorization: Bearer sk-demo-local-change-me' \
  -H 'Content-Type: application/json' \
  -d '{"model":"gpt-demo","messages":[{"role":"user","content":"ping"}]}'
```

上游真实调用需在配置里填入有效供应商密钥；**单测默认不打外网**，Provider 可 stub。

### 2. 启动控制台（开发）

```bash
cd web
npm install
npm run dev          # http://127.0.0.1:5173
# 开发代理：/healthz /v1 /api → :8080
npm run typecheck && npm test && npm run build
```

结构约定见 [`web/README.md`](./web/README.md)。

### 数据面与控制面 API（摘要）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/healthz` `/readyz` | 存活 / 就绪（可探 PG·Redis） |
| GET | `/metrics` | Prometheus |
| GET | `/v1/models` | 模型别名（Bearer） |
| POST | `/v1/chat/completions` | Chat（含 stream；Bearer） |
| POST | `/v1/embeddings` | Embeddings |
| POST | `/v1/images/generations` `/v1/images/edits` | 图像 |
| POST | `/v1/audio/transcriptions` `/v1/audio/speech` | 音频 |
| `*` | `/api/admin/*` `/api/tenant/*` | 控制面（渠道、别名、价目、Key、用量、账单、审计等） |

OpenAPI：[`docs/03-交付实施/openapi-v1.yaml`](./docs/03-交付实施/openapi-v1.yaml)。详设：[`docs/02-需求与设计/详细设计.md`](./docs/02-需求与设计/详细设计.md)。

路由调试：请求头 `X-Debug-Routing: 1` 可返回 `X-Routing-Strategy` / `X-Routing-Channel` / `X-Routing-Candidates`。

## 文档怎么读

完整索引：[`docs/00-文档清单.md`](./docs/00-文档清单.md)。

| 你想… | 先看 |
|---|---|
| 对外讲清产品 / 商务 | [`docs/01-售前与商务/`](./docs/01-售前与商务/) |
| 做功能与验收 | [PRD](./docs/02-需求与设计/PRD-AI-API聚合平台.md) → [概要设计](./docs/02-需求与设计/概要设计.md) → [详细设计](./docs/02-需求与设计/详细设计.md) |
| 部署 / 接入 | [`docs/03-交付实施/`](./docs/03-交付实施/)（[双形态部署](./docs/03-交付实施/双形态部署.md)、[Compose](./docs/03-交付实施/本地依赖-Compose.md)、[接入指南](./docs/03-交付实施/接入指南.md)） |
| 告警与可观测 | [`docs/04-运维与运营/`](./docs/04-运维与运营/) |
| 测试用例 | [`docs/05-测试/`](./docs/05-测试/) |
| 理解为何不 fork | [ADR 0001](./docs/adr/0001-dual-form-greenfield.md) |
| 实现行为是否合规 | [`openspec/specs/`](./openspec/specs/) |

`docs/01` 可对外；概设 / 详设 / ADR 默认内部。

## 开发流程（Agent / 人工）

```text
Plan 模式对齐（复杂取舍）
  → Superpowers 过程 skill（brainstorm / TDD / debug / verify…）
  → OpenSpec 写/改行为契约（openspec/）
  → .cursor/plan 写施工单
  → 子代理实现（golang-senior | frontend-react | …）
  → 验收（verifier）与复核（code-reviewer / boundary-reviewer）
```

| 入口 | 路径 |
|---|---|
| Agent 总约束 | [`AGENTS.md`](./AGENTS.md) |
| 统一开发流 | [`.cursor/rules/dev-workflow.mdc`](./.cursor/rules/dev-workflow.mdc) |
| 施工单 | [`.cursor/plan/`](./.cursor/plan/) |
| 子代理 | [`.cursor/agents/`](./.cursor/agents/) |

落盘约定：人读文档 → `docs/`；行为契约 → `openspec/`；施工 → `.cursor/plan/`（**禁止** `docs/superpowers/`）。

## 安全与提交注意

- 不要提交真实 `.env`、供应商密钥、客户账单明文；示例配置里的 key 仅本地 demo
- Key 仅存哈希；明文只在创建/轮换时返回一次
- `web/node_modules/`、`web/dist/` 已由 `.gitignore` 排除
- 上游调用必须可 stub；CI/单测默认不打真实供应商网络
- 生产建议：`deployment.require_persist: true` + 配置 `postgres.dsn` / `redis.addr`；关闭 OIDC dev bypass 与 `expose_verify_token`

## 明确非目标（V1）

自研模型训练、完整工单系统、AGPL 竞品 fork、Agent/MCP 全量、语义缓存等更深演进——见 PRD §6。后续可选：部门树形组织、控制台延迟图表、科目级分摊账等体验加厚。
