# dual-form Specification

## Purpose
TBD - created by archiving change dual-form-deploy. Update Purpose after archive.

## Requirements

### Requirement: Deployment mode is exposed

The system SHALL expose the configured `deployment.mode` (`saas` | `private`) to authenticated operators.

#### Scenario: Operator reads mode

- **WHEN** an operator calls `GET /api/admin/deployment`
- **THEN** the response includes `mode` equal to the configured deployment mode

### Requirement: Tenant-scoped keys

Tenant console APIs SHALL only list and revoke API keys belonging to the session tenant.

#### Scenario: Cross-tenant revoke denied

- **WHEN** tenant A attempts to revoke a key owned by tenant B
- **THEN** the API returns 404 and the key remains active

#### Scenario: List is scoped

- **WHEN** tenant A lists keys
- **THEN** only keys with `tenant_id=A` are returned

### Requirement: Tenant-scoped invoices and usage

Tenant usage and invoice reads SHALL be filtered by session `tenant_id`.

#### Scenario: Usage isolation

- **WHEN** tenant A requests usage
- **THEN** records for tenant B are not included

### Requirement: SaaS requires tenant identity

When `deployment.mode` is `saas`, the system SHALL reject tenant console users or key creation without a non-empty `tenant_id`.

#### Scenario: Private default tenant

- **WHEN** mode is `private` and a tenant id is empty at create time
- **THEN** the system uses `tenant_default`

### Requirement: Production require_persist baseline

当 `deployment.require_persist` 为 true（正式生产 / Compose 基线）时，系统 MUST 在缺少 `postgres.dsn` 或 `redis.addr` 时拒绝启动（fail-fast）。开发环境可将该开关关闭以使用内存计量/限流。

#### Scenario: Missing DSN fails fast

- **WHEN** `require_persist=true` 且 Postgres DSN 或 Redis addr 为空
- **THEN** 进程启动失败并给出明确错误，不进入监听
