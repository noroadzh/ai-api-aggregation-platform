## ADDED Requirements

### Requirement: Production require_persist baseline

当 `deployment.require_persist` 为 true（正式生产 / Compose 基线）时，系统 MUST 在缺少 `postgres.dsn` 或 `redis.addr` 时拒绝启动（fail-fast）。开发环境可将该开关关闭以使用内存计量/限流。

#### Scenario: Missing DSN fails fast

- **WHEN** `require_persist=true` 且 Postgres DSN 或 Redis addr 为空
- **THEN** 进程启动失败并给出明确错误，不进入监听
