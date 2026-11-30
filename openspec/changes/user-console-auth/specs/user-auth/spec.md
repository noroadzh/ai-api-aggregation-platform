# Spec: user-auth

## ADDED Requirements

### Requirement: Unified login

The system SHALL authenticate console users via `POST /api/auth/login` with username and password and return a session token with role `admin` or `user`.

#### Scenario: Admin login

- **WHEN** a valid admin credentials are posted to `/api/auth/login`
- **THEN** the response includes a token and `role=admin`

### Requirement: Configurable registration

When `auth.allow_register` is true, the system SHALL accept `POST /api/auth/register` creating a `user` with its own tenant_id. When false, register returns 403.

### Requirement: Current user profile

Authenticated sessions SHALL read and update their profile via `/api/auth/me` without exposing password hashes.

### Requirement: Admin user management

Admins SHALL list, create, and patch users (status, role, balance_micro, display_name) via `/api/admin/users`.
