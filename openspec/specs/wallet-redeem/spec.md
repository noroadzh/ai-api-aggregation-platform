# wallet-redeem Specification

## Purpose
TBD - created by archiving change wallet-redeem-mvp. Update Purpose after archive.

## Requirements

### Requirement: Redeem codes

Admins SHALL create redeem codes via `POST /api/admin/redeem-codes`. Users SHALL redeem via `POST /api/tenant/wallet/redeem`, increasing their balance.

#### Scenario: Redeem unused code

- **WHEN** a user posts a valid unused code
- **THEN** their `balance_micro` increases by the code amount and the code status becomes redeemed

### Requirement: Admin adjust

Admins SHALL adjust a user balance via `POST /api/admin/users/{id}/adjust` with `delta_micro`.

#### Scenario: Credit user

- **WHEN** an admin posts a positive delta for a user id
- **THEN** that user's balance increases by the delta and an audit entry is recorded
