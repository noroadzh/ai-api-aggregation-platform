# readiness Specification

## Purpose
提供依赖就绪探针，便于编排与本地 Compose 判断 Gateway 是否可接流量。

## Requirements

### Requirement: Readyz endpoint

系统 SHALL 提供 `GET /readyz`。未配置外部依赖时返回 200；已配置的 Postgres/Redis 任一 Ping 失败 MUST 返回 503。

#### Scenario: Healthy dependencies

- **WHEN** 已配置依赖且均可 Ping
- **THEN** `/readyz` 返回 HTTP 200

#### Scenario: Postgres down

- **WHEN** 已配置 Postgres 但不可达
- **THEN** `/readyz` 返回 HTTP 503
