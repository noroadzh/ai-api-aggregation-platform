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

### Requirement: Console UI respects staff role granularity

控制台会话 MUST 保留服务端角色 `admin`、`operator`、`readonly`（以及租户 `user`），不得将运营细角色折叠为单一 `admin` 后再做导航授权。`readonly` MUST 可访问只读运营页且 MUST NOT 展示或启用突变操作；`operator` MUST 可执行既有 staffWrite 允许的运营写操作；`admin` 保持最高运营权限。服务端 RBAC 仍为权威，UI 裁剪不得削弱 API 校验。

#### Scenario: Readonly cannot mutate

- **WHEN** 用户以 `readonly` 登录控制台
- **THEN** 写操作入口 MUST 不可用（隐藏或禁用），且直接调用写 API 仍返回 403

#### Scenario: Operator keeps distinct role in session

- **WHEN** 用户以 `operator` 登录
- **THEN** 会话中的 role MUST 为 `operator`（不是被规范成 `admin`）
