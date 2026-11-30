# api-key-persistence Specification

## Purpose
TBD - created by archiving change api-key-pg. Update Purpose after archive.

## Requirements

### Requirement: Optional API key persistence

When `postgres.dsn` is set, newly created tenant API keys SHALL be persisted as hashes in PostgreSQL and remain valid after restart.

#### Scenario: Create key with DSN

- **WHEN** a tenant creates a key while Postgres is configured
- **THEN** the plaintext is returned once and the hash is stored for subsequent authentication

### Requirement: Persist rotation grace fields

当 API Key 持久化到 Postgres 时，系统 MUST 在轮换后写入 `previous_key_hash` 与 `grace_until`，并在宽限期结束后清除。

#### Scenario: Rotate updates grace columns

- **WHEN** 已附着 DB 的 auth store 完成一次 Rotate
- **THEN** 对应 `api_keys` 行的当前 `key_hash` 为新哈希，且 `previous_key_hash`/`grace_until` 已设置
