# control-plane-auth Specification

## Purpose
为控制台提供演示级登录与会话鉴权，区分平台运营与租户角色，保护控制面 API。

## Requirements

### Requirement: Role-based console login

系统 SHALL 提供 `POST /api/admin/login` 与 `POST /api/tenant/login`，接受演示凭据并返回会话 token 与角色。

#### Scenario: Operator login success

- **WHEN** 客户端以有效运营演示账号调用 `POST /api/admin/login`
- **THEN** 返回 HTTP 200，body 含 `token` 与 `role=operator`

#### Scenario: Invalid credentials

- **WHEN** 凭据错误
- **THEN** 返回 HTTP 401 与错误码 `invalid_credentials`

### Requirement: Session protects control APIs

除登录外，控制面 API MUST 校验 `Authorization: Bearer <session_token>`；无效会话 MUST 返回 401。

#### Scenario: Missing session rejected

- **WHEN** 无 Bearer 调用 `GET /api/admin/channels`
- **THEN** 返回 HTTP 401
