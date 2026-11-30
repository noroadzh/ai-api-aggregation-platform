## ADDED Requirements

### Requirement: Persist probes when configured

当已配置 Postgres / Redis 时，`/readyz` MUST 探活失败则返回非就绪；`require_persist` 的强制检查发生在启动期，不替代 readyz 探活。

#### Scenario: Postgres probe failure

- **WHEN** 已注册 Postgres ping 且 ping 失败
- **THEN** `GET /readyz` 返回 503
