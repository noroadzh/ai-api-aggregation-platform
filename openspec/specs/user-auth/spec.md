# user-auth Specification

## Purpose
TBD - created by archiving change user-console-auth. Update Purpose after archive.

## Requirements

### Requirement: Unified login

The system SHALL authenticate console users via `POST /api/auth/login` with username and password and return a session token with role `admin` or `user`.

#### Scenario: Admin login

- **WHEN** valid admin credentials are posted to `/api/auth/login`
- **THEN** the response includes a token and `role=admin`

### Requirement: Configurable registration

When `auth.allow_register` is true, the system SHALL accept `POST /api/auth/register` creating a `user` with its own tenant_id. When false, register returns 403.

#### Scenario: Register when enabled

- **WHEN** `allow_register` is true and a new username registers
- **THEN** the system creates a user role account and returns a session (unless email verification is required)

#### Scenario: Register when disabled

- **WHEN** `allow_register` is false
- **THEN** `POST /api/auth/register` returns 403 `register_disabled`

### Requirement: Current user profile

Authenticated sessions SHALL read and update their profile via `/api/auth/me` without exposing password hashes.

#### Scenario: Read profile

- **WHEN** an authenticated user calls `GET /api/auth/me`
- **THEN** the response includes username, role, balance fields and omits password hashes

### Requirement: Admin user management

Admins SHALL list, create, and patch users (status, role, balance_micro, display_name) via `/api/admin/users`.

#### Scenario: Admin lists users

- **WHEN** an admin session calls `GET /api/admin/users`
- **THEN** the response is a list of console users without password hashes
