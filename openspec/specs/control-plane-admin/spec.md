# control-plane-admin Specification

## Purpose
平台运营可管理上游渠道与模型别名，且渠道密钥不明文回显。

## Requirements

### Requirement: List and mutate channels

系统 SHALL 提供运营会话下的渠道列表与启停（至少 PATCH enabled）；列表 MUST NOT 包含上游 api_key 明文。

#### Scenario: List channels without secrets

- **WHEN** 有效运营会话调用 `GET /api/admin/channels`
- **THEN** 返回渠道数组且字段不含 api_key 明文

### Requirement: List model aliases

系统 SHALL 提供 `GET /api/admin/model-aliases` 返回别名与绑定渠道 id 列表。

#### Scenario: List aliases

- **WHEN** 运营会话调用该接口
- **THEN** 返回 HTTP 200 与别名列表

### Requirement: Admin routing settings endpoint

系统 SHALL 提供 `GET /api/admin/routing` 与 `PUT /api/admin/routing`（需运营写权限）以管理路由策略。

#### Scenario: Get routing

- **WHEN** 运营会话 GET `/api/admin/routing`
- **THEN** 响应包含当前 `strategy` 字段

### Requirement: Routing config includes scoped maps

`GET/PUT /api/admin/routing` SHALL 暴露 `strategy` 以及可选 `alias_strategies` / `tenant_strategies` 映射。

#### Scenario: Put alias strategy

- **WHEN** 管理员 PUT `{"strategy":"weight","alias_strategies":{"gpt-demo":"cost"}}`
- **THEN** GET 返回该 alias 映射
