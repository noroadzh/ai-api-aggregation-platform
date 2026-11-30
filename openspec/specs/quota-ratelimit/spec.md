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
