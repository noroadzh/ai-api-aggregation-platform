# Proposal: persistence-postgres-redis

## Why

ADR 0004 已拍 PostgreSQL + Redis，但 Gateway 仍全内存。需把用量真源落到 PG，限流热路径落到 Redis，并提供就绪探针，以便控制台用量跨重启保留、本地 Compose 可联调。

## What Changes

- 配置可选 `postgres.dsn` / `redis.addr`；未配置时保持内存实现
- UsageMeter 的 PostgreSQL 实现（Emit/Get/List）
- Rate limiter 的 Redis 实现（固定窗口 RPM）
- 启动时对配置了的依赖做连通性检查；`GET /readyz`
- 文档：Compose 联调说明更新

## Non-goals

- 控制面渠道/Key/会话全量迁 PG（后续 change）
- 完整价目引擎、TPM/余额配额、生产级迁移工具链选型锁定以外的运维

## Capabilities

### New

- `persistence-postgres`：用量持久化
- `persistence-redis-ratelimit`：Redis RPM
- `readiness`：依赖就绪探针

## Impact

- `server/**`、`deploy/`、docs/03、configs
