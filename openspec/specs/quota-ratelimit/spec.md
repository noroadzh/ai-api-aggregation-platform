# quota-ratelimit Specification

## Purpose
TBD - created by archiving change quota-ratelimit-mvp. Update Purpose after archive.

## Requirements

### Requirement: Per-key RPM limit

The system SHALL reject authenticated chat requests that exceed the configured per-key requests-per-minute with HTTP 429 and error code `rate_limit_exceeded`.

#### Scenario: RPM exceeded

- **WHEN** a key has already consumed its RPM budget in the current minute window
- **THEN** the next chat request for that key is rejected with 429 `rate_limit_exceeded`

### Requirement: Per-key TPM limit

The system SHALL enforce a per-key tokens-per-minute budget using estimated tokens before the upstream call.

#### Scenario: TPM exceeded

- **WHEN** admitting the request's estimated tokens would exceed the key's TPM window
- **THEN** the request is rejected with 429 `rate_limit_exceeded` and is not forwarded upstream

### Requirement: Tenant balance fuse

When tenant balances are configured, the system SHALL reject chat requests for tenants with non-positive balance using HTTP 402 and error code `insufficient_quota`, and SHALL debit `sell_micro` after a successful priced completion.

#### Scenario: Zero balance rejected

- **WHEN** the tenant's `balance_micro` is <= 0
- **THEN** chat returns 402 `insufficient_quota`

#### Scenario: Successful debit

- **WHEN** a chat completion succeeds with a positive `sell_micro`
- **THEN** that amount is subtracted from the tenant balance (balance may go negative once)

### Requirement: Balance read API

Authenticated tenant console sessions SHALL be able to read their current balance.

#### Scenario: Tenant balance

- **WHEN** `GET /api/tenant/balance` is called with a valid tenant session
- **THEN** the response includes `balance_micro` and `currency`

### Requirement: Overload wait queue

当配置了 `rate_limit.queue_timeout_ms` > 0 时，Key 并发槽位占满后，系统 SHALL 在超时时间内等待可用槽位（等待者数量受 `queue_size` 限制）；超时仍无槽位则按既有过载策略拒绝或降级模型。

#### Scenario: Queued acquire succeeds

- **WHEN** 并发上限为 1 且已有一请求占槽，另一同 Key 请求在排队窗口内等待，前一请求释放
- **THEN** 排队中的请求获得槽位并继续处理

#### Scenario: Queue timeout

- **WHEN** 槽位在 `queue_timeout_ms` 内未释放
- **THEN** 等待失败，调用方按既有并发失败路径处理（429 或 fallback_model）

### Requirement: Tenant and model dimension rate limits

除既有 per-key RPM/TPM 外，系统 SHALL 支持按 `tenant_id` 与 `tenant_id+model` 维度的 RPM/TPM 上限（配置或控制面默认/覆盖）。鉴权后、上游调用前 MUST 校验各层；任一维超限 MUST 返回 HTTP 429 与错误码 `rate_limit_exceeded`。

#### Scenario: Tenant RPM exceeded

- **WHEN** 同一租户下多 Key 合计请求超过租户 RPM
- **THEN** 后续请求 MUST 被拒绝（429），即使单个 Key 未超限

#### Scenario: Model dimension exceeded

- **WHEN** 同一租户对某 model 的请求超过 `tenant+model` RPM/TPM
- **THEN** 该 model 的后续请求 MUST 429；其它 model 不受该条限制影响
