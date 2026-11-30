## MODIFIED Requirements

### Requirement: Bearer API key validation

系统 SHALL 从 `Authorization: Bearer <api_key>` 提取密钥并校验。有效 Key MUST 使请求继续；无效或未知 Key MUST 返回 HTTP 401 与 `invalid_api_key`。轮换宽限期内，旧密钥哈希在 `grace_until` 之前 MUST 仍被接受为同一 `key_id`。

#### Scenario: Valid key accepted

- **WHEN** 请求携带已配置的有效 API Key
- **THEN** 鉴权通过并进入后续处理，上下文包含对应 `key_id` 与 `tenant_id`

#### Scenario: Invalid key rejected

- **WHEN** 请求携带未知或错误的 API Key
- **THEN** 系统返回 HTTP 401 与错误码 `invalid_api_key`，且不调用上游

#### Scenario: Previous key accepted during rotate grace

- **WHEN** Key 已轮换且当前时间未超过该 Key 的 `grace_until`
- **THEN** 使用旧明文的 Bearer 请求仍鉴权成功，且 `key_id` 不变

#### Scenario: Previous key rejected after grace

- **WHEN** Key 已轮换且宽限期已过
- **THEN** 旧明文返回 HTTP 401 `invalid_api_key`，新明文仍成功

## ADDED Requirements

### Requirement: API key rotation

租户控制面 MUST 支持对 active Key 执行轮换：生成新明文一次返回，旧哈希进入可配置宽限期（默认 24 小时，配置项 `auth.key_rotate_grace_hours`）。

#### Scenario: Rotate returns new plaintext once

- **WHEN** 已登录租户对 active Key 调用 `POST /api/tenant/keys/{id}/rotate`
- **THEN** 响应包含新 `plaintext` 与更新后的 key 视图前缀，且旧明文不再作为「当前」密钥
