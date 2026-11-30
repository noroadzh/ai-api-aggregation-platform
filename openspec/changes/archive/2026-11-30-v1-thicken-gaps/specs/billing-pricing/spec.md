## ADDED Requirements

### Requirement: Persist price book when Postgres configured

当 `postgres.dsn` 已配置时，价目 upsert/delete/整本替换 MUST 写入 Postgres；进程重启后加载的价目 MUST 与库中一致（优先于 YAML 种子中的同 book）。

#### Scenario: Survives restart

- **WHEN** 管理员 upsert 价目项且 Postgres 可用，随后进程按同一 DSN 重新加载
- **THEN** `GET /api/admin/price-books` 仍包含该 `model_alias` 最新价格
