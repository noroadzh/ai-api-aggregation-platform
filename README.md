# AI API 聚合平台

对外商用、带多供应商结算的平台级 **AI Gateway**。对标 OneAPI / NewAPI / LiteLLM / OpenRouter 等公开能力，**自研绿场**（不 fork），同一代码基支持 **SaaS 多租户** 与 **私有化单租户**（部署配置切换）。

| 拍板项 | 结论 | 出处 |
|---|---|---|
| 形态 | SaaS + 私有化双形态同源 | [ADR 0001](./docs/adr/0001-dual-form-greenfield.md) |
| 技术栈 | Go 服务 + React/TS 控制台 | 同上 |
| MVP 上游 | OpenAI + Anthropic | [PRD](./docs/02-需求与设计/PRD-AI-API聚合平台.md) |
| 计费货币 | USD + CNY；内部 micro，对客到分 | [计费货币与汇兑口径](./docs/01-售前与商务/计费货币与汇兑口径.md) |
| 私有化许可 | 软件许可（非 LLM 转售牌照） | [私有化许可模型说明](./docs/01-售前与商务/私有化许可模型说明.md) |
| 存储 | PostgreSQL + Redis | [ADR 0004](./docs/adr/0004-postgres-redis.md) |

## 当前进度

| 里程碑 | 状态 | 说明 |
|---|---|---|
| 售前 / 需求 / 概设详设 / ADR | 已落地 | 见 [`docs/00-文档清单.md`](./docs/00-文档清单.md) |
| M1 数据面 Gateway MVP | 已落地并归档 | 主规格 [`openspec/specs/`](./openspec/specs/)；归档 [`openspec/changes/archive/2026-11-30-gateway-mvp-foundation/`](./openspec/changes/archive/2026-11-30-gateway-mvp-foundation/) |
| 企业分层（Go） | 已落地 | [ADR 0002](./docs/adr/0002-enterprise-go-layers.md) |
| 控制台 M2 + 控制面 API | P1 已接线 | 登录/渠道/别名/Keys/用量/账单调 `/api/*`；change：`openspec/changes/control-plane-console-mvp/` |
| PG/Redis | 可选接线 | Compose + 迁移；配置 `postgres.dsn` / `redis.addr` 后用量落库、RPM 走 Redis；见 [`docs/03-交付实施/本地依赖-Compose.md`](./docs/03-交付实施/本地依赖-Compose.md) |
| 价目批价 / 配额限流 / 双形态 | 已做 MVP | P3–P5；见 roadmap；形态样例 `configs/private|saas.example.yaml`，手册 [`docs/03-交付实施/双形态部署.md`](./docs/03-交付实施/双形态部署.md) |
| 运营可观测（审计/告警/对账） | 已做 MVP | 审计页 + webhook + usage CSV；见 [`docs/04-运维与运营/告警与对账.md`](./docs/04-运维与运营/告警与对账.md) |
| 统一用户登录 / 用户管理 | 已做 MVP | NewAPI 式账号密码 + 可配置注册；见 [`docs/02-需求与设计/统一用户登录与用户管理.md`](./docs/02-需求与设计/统一用户登录与用户管理.md) |
| 用户落 PG（可选） | 已做 | 配置 `postgres.dsn` 后用户写穿 PG（迁移含 `002_users_extend`）；无 DSN 仍内存 |
| 渠道 / 模型别名 CRUD | 已做 | 控制台可创建/编辑/删除；密钥列表不回显；变更刷新路由 |
| P9–P15 | 已做 MVP | 钱包充值码、Key/账单/渠道密文可选落库、`/metrics`、连续失败告警、邮箱验证 + OIDC 入口 |
| PRD 补齐 | 已做 MVP | 多上游适配、Embeddings、评分路由/并发/降级、RBAC、Key 约束、许可校验、结算 CSV、OpenAPI |

**数据面已具备：** Chat（含流式）、`/v1/models`、`/healthz`、`/metrics`、API Key、路由 failover、用量与控制面 CRUD/钱包。

**控制台演示账号：** `admin` / `admin-demo`，`user` / `user-demo`。

**规格：** 主规格见 [`openspec/specs/`](./openspec/specs/)；已实现 change 均已归档。可观测说明 [`docs/04-运维与运营/可观测性.md`](./docs/04-运维与运营/可观测性.md)。OIDC 本地可用 `auth.oidc.allow_dev_bypass`（`code=dev&email=`）。

**测试：** 用例编写说明与用例文档见 [`docs/05-测试/`](./docs/05-测试/)；自动化：`cd server && go test ./...`（含 `tests/integration`），`cd web && npm test`，`cd web && npm run test:e2e`；CI：`.github/workflows/ci.yml`。

**一键本地栈：** `cd deploy && docker compose up -d --build` → `http://localhost:8080`；可选 `--profile oidc` / `--profile observe`；持久化验收 `./scripts/acceptance-persist.sh`；接入见 [`docs/03-交付实施/接入指南.md`](./docs/03-交付实施/接入指南.md)；安全见 [`docs/03-交付实施/安全配置要点.md`](./docs/03-交付实施/安全配置要点.md)。

## 仓库结构

```text
.
├── server/                 # Go：数据面 Gateway（企业分层）
│   ├── cmd/gateway/        # 组合根
│   ├── configs/            # 示例配置（勿提交真实密钥）
│   └── internal/
│       ├── domain/         # 实体 / 端口 / 策略
│       ├── application/    # 用例
│       ├── interfaces/     # HTTP
│       └── infrastructure/ # 鉴权、路由、Provider、计量
├── web/                    # Vite + React + TS 控制台
│   └── src/
│       ├── app/ pages/ features/
│       ├── components/{ui,layout}
│       └── api/ types/ styles/
├── docs/                   # 人读文档（售前 / 设计 / ADR）
├── openspec/               # 行为契约（change / specs）
├── .cursor/plan/           # 施工单
├── .cursor/agents/         # 子代理定义
└── AGENTS.md               # Agent 总约束
```

跨端边界：`server/` 与 `web/` 不得混写；共享 API 形状先 OpenSpec / 详设，再改两端。

## 快速开始

### 前置

- Go（建议 1.22+；本机可用 `~/.local/go`）
- Node.js 20+（前端）

### 1. 启动 Gateway（含控制台）

先构建前端静态资源（否则打开 `http://127.0.0.1:8080/` 只会看到搭建提示页，旧进程则是裸 404）：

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
# 默认监听 :8080 —— 浏览器打开 http://127.0.0.1:8080/ 即控制台
```

开发态也可用 `cd web && npm run dev`（:5173，API 代理到 :8080）；**不要只开 Gateway 却把前端路由当成 API 路径访问。**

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

### 2. 启动控制台

```bash
cd web
npm install
npm run dev          # http://127.0.0.1:5173
# 开发代理：/healthz /v1 /api → :8080
npm run typecheck && npm test && npm run build
```

当前页面：总览（健康检查）、渠道 / API Keys / 用量（管理 API 未就绪时降级提示）。结构约定见 [`web/README.md`](./web/README.md)。

### 数据面 API（MVP）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/healthz` | 存活 |
| GET | `/v1/models` | 租户可见模型别名（需 Bearer） |
| POST | `/v1/chat/completions` | OpenAI 兼容 Chat（需 Bearer） |

控制面草图（后续）：`/api/admin/*`、`/api/tenant/*`，见 [详细设计](./docs/02-需求与设计/详细设计.md) §4。

## 文档怎么读

完整索引：[`docs/00-文档清单.md`](./docs/00-文档清单.md)。

| 你想… | 先看 |
|---|---|
| 对外讲清产品 / 商务 | [`docs/01-售前与商务/`](./docs/01-售前与商务/)（建议书 → 竞品 → 口径 / 许可 / 汇兑 → 报价） |
| 做功能与验收 | [PRD](./docs/02-需求与设计/PRD-AI-API聚合平台.md) → [概要设计](./docs/02-需求与设计/概要设计.md) → [详细设计](./docs/02-需求与设计/详细设计.md) |
| 理解为何不 fork | [ADR 0001](./docs/adr/0001-dual-form-greenfield.md) |
| 改 Go 分层 | [ADR 0002](./docs/adr/0002-enterprise-go-layers.md) + [`server/README.md`](./server/README.md) |
| 改前端结构 | [ADR 0003](./docs/adr/0003-web-component-architecture.md) + [`web/README.md`](./web/README.md) |
| 实现行为是否合规 | [`openspec/`](./openspec/) 当前 change 的 specs / tasks |

`docs/01` 可对外；概设 / 详设 / ADR 默认内部。

## 开发流程（Agent / 人工）

统一顺序：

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
| Superpowers 映射 | [`.cursor/rules/superpowers-mapping.mdc`](./.cursor/rules/superpowers-mapping.mdc) |
| OpenSpec × Plan | [`.cursor/rules/openspec-plan-workflow.mdc`](./.cursor/rules/openspec-plan-workflow.mdc) |
| 代码布局 | [`.cursor/rules/code-layout.mdc`](./.cursor/rules/code-layout.mdc) |
| 施工单 | [`.cursor/plan/`](./.cursor/plan/) |
| 子代理 | [`.cursor/agents/`](./.cursor/agents/) |

落盘约定：人读文档 → `docs/`；行为契约 → `openspec/`；施工 → `.cursor/plan/`（**禁止** `docs/superpowers/`）。

## 安全与提交注意

- 不要提交真实 `.env`、供应商密钥、客户账单明文；示例配置里的 key 仅本地 demo
- Key 仅存哈希；明文只在创建时返回一次（设计约束）
- `web/node_modules/`、`web/dist/` 已由 `.gitignore` 排除
- 上游调用必须可 stub；CI/单测默认不打真实供应商网络

## 下一步（建议）

1. 控制面 API（渠道 / Key / 用量）并接到 `web/` features  
2. PostgreSQL / Redis 持久化与用量落库  
3. 价目与 USD/CNY 出账最小闭环  
4. 部署手册（`docs/03`）与运维告警（`docs/04`）
