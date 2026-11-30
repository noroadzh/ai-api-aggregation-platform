## ADDED Requirements

### Requirement: Persist rotation grace fields

当 API Key 持久化到 Postgres 时，系统 MUST 在轮换后写入 `previous_key_hash` 与 `grace_until`，并在宽限期结束后清除。

#### Scenario: Rotate updates grace columns

- **WHEN** 已附着 DB 的 auth store 完成一次 Rotate
- **THEN** 对应 `api_keys` 行的当前 `key_hash` 为新哈希，且 `previous_key_hash`/`grace_until` 已设置
