# 全量产品推进路线（建议序）

> 用户授权：按建议顺序做完功能与页面。本文件为总路线；每片另有 OpenSpec change + 本目录子 plan。

## 顺序

| 片 | Change（拟） | 交付 | 状态 |
|---|---|---|---|
| P1 | `control-plane-console-mvp` | `/api/admin|tenant` 最小集 + 控制台脱 mock 接线 + 会话登录 | **已完成（待归档）** |
| P2 | `persistence-postgres-redis` | PG schema/迁移、用量落库、Redis 限流骨架、Compose | **运行时已接线（可选 DSN/addr）；控制面仍内存** |
| P3 | `billing-pricebook-mvp` | 价目、micro 批价、账单生成、控制台账单真数据 | **已完成**：`price_book` 配置 + chat 批价写 `sell_micro`；`GET /api/admin/price-books`；`POST /api/tenant/invoices/rebuild`；账单页可重建 |
| P4 | `quota-ratelimit-mvp` | RPM/TPM/余额拒绝、错误码对齐 | **已完成**：RPM+TPM；租户余额熔断；402/429；`GET /api/tenant/balance` |
| P5 | `dual-form-deploy` | `deployment.mode`、租户隔离验收、Compose 手册 | **已完成**：Key/账单/用量租户谓词；saas 硬隔离；private/saas 样例配置 + 双形态手册 |
| P6 | `ops-observability` | 审计、告警 webhook、对账导出 | **已完成**：audit-logs；webhook；usage CSV；控制台审计页 |
| — | `user-console-auth` | 统一登录/注册/用户管理 | **已完成（内存用户）** |
| P7+ | 见 [`20261130-remaining-roadmap.md`](./20261130-remaining-roadmap.md) | 用户落库、渠道模型 CRUD、钱包… | **进行中** |

## P1 范围（本轮）

- Admin：channels CRUD（脱敏）、model-aliases CRUD  
- Tenant：API keys 创建/列表/吊销（明文一次）、usage 汇总+明细、invoices 列表（可先空/占位）  
- Auth：`POST /api/admin/login`、`POST /api/tenant/login`（演示账号，签发会话 token）  
- `web/`：Auth 调真实登录；features 调真实 API；保留降级提示  
- 存储：进程内可写仓储（为 P2 换 PG 留 port）

## 非本轮

PG/Redis 真落库、完整出账引擎、SaaS 注册、M4 风控。
