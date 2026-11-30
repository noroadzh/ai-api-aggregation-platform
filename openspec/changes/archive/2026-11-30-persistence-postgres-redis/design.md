# Design: persistence-postgres-redis

## Approach

- `database/sql` + `jackc/pgx/v5/stdlib`；迁移文件已有 `server/migrations/001_init.sql`，启动可选 `Migrate()` 执行（幂等 IF NOT EXISTS）。
- Meter：`INSERT ... ON CONFLICT (request_id) DO UPDATE`；List 按 tenant 过滤。
- Redis：`INCR` + `EXPIRE` 每 key 每分钟桶；失败时 fail-open 记日志或 fail-closed（MVP：**fail-open** 以免 Redis 抖动打死数据面）。
- `readyz`：未配置依赖 → 200；已配置则 Ping，失败 503。

## Config

```yaml
postgres:
  dsn: "postgres://aigw:aigw_dev_change_me@127.0.0.1:5432/aigw?sslmode=disable"
redis:
  addr: "127.0.0.1:6379"
rate_limit:
  rpm: 120
```
