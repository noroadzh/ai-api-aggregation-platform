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

### Requirement: Project-bound console user

控制台用户 MAY 绑定 `project_id`。登录签发的会话 MUST 携带该 `project_id`；登录 JSON MUST 暴露 `project_id` 字段（可为空）。

#### Scenario: Login returns project_id

- **WHEN** 绑定了 `project_id` 的用户登录成功
- **THEN** 响应包含相同的 `project_id`，且后续会话鉴权可见该值

#### Scenario: Admin create user with project

- **WHEN** 管理员创建用户并传入 `project_id`
- **THEN** 用户记录持久化该字段且列表 API 可见

### Requirement: Department on console user session

控制台用户 MAY 绑定 `department_id`。登录会话与登录 JSON MUST 携带该字段（可空）。

#### Scenario: Login returns department_id

- **WHEN** 绑定了部门的用户登录成功
- **THEN** 响应包含相同 `department_id`
