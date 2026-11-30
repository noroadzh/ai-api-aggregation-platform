# auth-enterprise Specification

## Purpose
TBD - created by archiving change auth-oidc-email. Update Purpose after archive.

## Requirements

### Requirement: Email verification

When `auth.require_email_verify` is true, newly registered users SHALL remain pending until `GET /api/auth/verify?token=` succeeds, and login SHALL reject pending users.

#### Scenario: Verify then login

- **WHEN** a pending user verifies with a valid token
- **THEN** their status becomes active and password login succeeds

### Requirement: OIDC login entry

When OIDC issuer and client_id are configured, `GET /api/auth/config` SHALL advertise `oidc_enabled` and `GET /api/auth/oidc/start` SHALL redirect to the IdP authorize endpoint.

#### Scenario: Start redirect

- **WHEN** OIDC is configured and a client hits `/api/auth/oidc/start`
- **THEN** the response is a redirect to the issuer authorize URL including client_id and state

#### Scenario: Dev bypass callback

- **WHEN** `allow_dev_bypass` is true and callback is invoked with `code=dev` and an email
- **THEN** the system issues a console session for that email user
