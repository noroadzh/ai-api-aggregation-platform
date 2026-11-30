# Proposal: control-plane-postgres

## Why

统一用户仍在内存，重启丢失注册账号；与 ADR 0004 及商用演示不符。

## What Changes

- 扩展 PG `users`/`tenants` 迁移
- `userstore.Postgres`；有 `postgres.dsn` 时启用
- 启动空库种子配置用户

## Non-goals

渠道/Key 全量迁库（P8/P10）、会话 Redis 化
