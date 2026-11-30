# 剩余功能开发计划（接 P1–P6 + 统一用户）

> 基于 2026-11-30 现状盘点。已完成片：Gateway MVP、控制面接线、可选 PG/Redis 用量限流、价目账单、配额、双形态、审计/导出、统一登录用户管理（内存）。

## 建议实施顺序

| 序 | Change（拟） | 目标 | 优先级 | 状态 |
|---|---|---|---|---|
| **P7** | `control-plane-postgres` | 用户（及会话相关）落 PostgreSQL；重启不丢注册用户；DSN 可选，无 DSN 仍内存 | P0 | **已完成** |
| **P8** | `channel-model-console-crud` | 控制台渠道/模型别名完整 CRUD（不仅启停）；密钥创建/更新时写一次、列表脱敏 | P0 | **已完成** |
| P9 | `wallet-redeem-mvp` | 充值码/调账流水、余额变动审计（对齐 NewAPI 钱包） | P1 | **已完成** |
| P10 | `api-key-pg` | API Key 元数据与哈希落库；控制面与数据面同源 | P1 | **已完成** |
| P11 | `channel-secret-kms` | 渠道上游 Key 加密落库（`channel_secrets`），禁明文 YAML 长期存 | P1 | **已完成** |
| P12 | `invoice-ledger-pg` | 账单/账本行落 PG；对账导出读库 | P1 | **已完成** |
| P13 | `observability-metrics` | Prometheus 指标 + 基础 Grafana 说明；可选 OTel | P2 | **已完成**（`/metrics`；OTel 文档说明未内置 SDK） |
| P14 | `alert-rules-engine` | 错误率/渠道连续失败规则（不止事件 webhook） | P2 | **已完成**（连续失败） |
| P15 | `auth-oidc-email` | OIDC/邮箱验证（企业项） | P2 | **已完成**（邮箱验证 + OIDC 换票/dev bypass） |
| P16 | `openspec-archive-sync` | 归档 P1–P6 + user-console-auth，同步主规格 | P0（穿插） | **已完成** |
| P17 | `docs-readme-sync` | README 账号/进度与实现一致 | P0（穿插） | **已完成** |

## 本轮（P7+P8+P17）— 已完成

### P7 用户落 PG
- [x] 迁移 `002_users_extend.sql`
- [x] `userstore.AttachDB` 写穿；`main` 用 `MigrateDir`
- [x] 无 DSN 仍内存；库空则种子配置用户

### P8 渠道/模型 CRUD
- [x] Admin API POST/PUT/DELETE 渠道与别名
- [x] 控制台表单 + 编辑/删除
- [x] `notify`/`refreshCatalog` + 审计；单测覆盖

### P17
- [x] README 进度与账号、指向本计划

## 硬化轮（2026-11-30）

| 项 | 状态 |
|---|---|
| Compose 全栈 Gateway+PG+Redis | 已做（`deploy/`） |
| CI GitHub Actions | 已做 |
| env 覆盖 DSN/KEK + 安全开关 | 已做 |
| 渠道/别名元数据落 PG | 已做 |
| 验收脚本 register→login | 已做（`scripts/acceptance-persist.sh`） |

## H1–H4（2026-11-30）

| 序 | 目标 | 状态 |
|---|---|---|
| H1 | OIDC discovery + JWKS + Keycloak profile | **已完成** |
| H2 | 会话 Redis 化 | **已完成** |
| H3 | Grafana / Prometheus Compose profile | **已完成** |
| H4 | Playwright 登录冒烟 | **已完成** |

## PRD P0 深化（2026-11-30）

| ID | 目标 | 状态 |
|---|---|---|
| B-02b | 汇兑表 + usage.`fx_rate_id` | **已完成** |
| A-07 | 访问日志 + 消息脱敏 | **已完成** |
| R-03/R-04 | 渠道熔断 + 多 Key 轮询 | **已完成** |
| S-06/S-07 | 延迟直方图 + 余额不足告警 | **已完成** |
| X-02 | 接入指南 | **已完成** |

## PRD 剩余（P1/P2 MVP，2026-11-30）

| ID | 状态 |
|---|---|
| A-05 多上游适配 | **已完成** |
| A-06 Embeddings | **已完成** |
| R-05/R-06/R-07 评分/并发/降级 | **已完成** |
| S-02/S-03 Key 约束 + RBAC | **已完成** |
| B-05 结算 CSV | **已完成** |
| F-05 许可校验 | **已完成** |
| X-05 OpenAPI / X-04 支持路径 / E-01 竞品表 | **已完成** |

## 浅实现加厚（2026-11-30）

| ID | 状态 |
|---|---|
| B-03 请求/Token 预算强拦截 | **已完成** |
| S-04 异常错误率 / QPS 告警 | **已完成** |
| S-05 内容安全 webhook | **已完成** |
| A-06 Images generations | **已完成** |

### P9 验收要点
- 管理员生成充值码；用户兑换后 `balance_micro` 增加且有审计
- 无 PG 时可用内存表；有 PG 时重启不丢码与余额

## 验收（本轮）
- `go test ./...`、`web` test/build
- 有 DSN：注册用户重启仍在；无 DSN：行为与现网一致
- 控制台可新增渠道/别名并启停影响路由

## 后续依赖
P9 依赖用户余额模型（已有）；P10/P11 依赖 P7/P8 控制面写路径稳定。
