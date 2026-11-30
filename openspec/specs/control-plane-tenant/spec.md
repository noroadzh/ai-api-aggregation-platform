# control-plane-tenant Specification

## Purpose
租户可管理 API Key、查看用量与账单列表；Key 明文仅创建时返回一次。

## Requirements

### Requirement: API key lifecycle

系统 SHALL 允许租户会话 `GET/POST /api/tenant/keys` 与吊销；创建响应 MUST 含一次性 `key` 明文；后续列表仅 prefix。

#### Scenario: Create key returns plaintext once

- **WHEN** 租户创建 Key
- **THEN** 响应含完整 key，且之后 GET 列表不再含完整 key

### Requirement: Usage and invoices read

系统 SHALL 提供 `GET /api/tenant/usage`（汇总+明细）与 `GET /api/tenant/invoices`。

#### Scenario: Usage summary available

- **WHEN** 租户会话查询用量
- **THEN** 返回 request_count 等汇总字段（可为空计数）

### Requirement: Tenant key rotate endpoint

系统 SHALL 提供 `POST /api/tenant/keys/{id}/rotate`（租户会话）。仅 `active` Key 可轮换；成功返回新明文一次。

#### Scenario: Rotate active key

- **WHEN** 租户会话对属于本租户的 active Key 调用 rotate
- **THEN** HTTP 200，body 含 `key` 与 `plaintext`

#### Scenario: Rotate inactive key rejected

- **WHEN** 对非 active Key 调用 rotate
- **THEN** 返回客户端错误（如 `key_not_active`）

### Requirement: Usage date range query

`GET /api/tenant/usage` 与 `GET /api/admin/usage` SHALL 接受可选查询参数 `from` 与 `to`（`YYYY-MM-DD`，闭区间），按记录 `created_at` 日期过滤汇总与明细行。

#### Scenario: Filter by from and to

- **WHEN** 请求 `?from=2026-11-01&to=2026-11-30`
- **THEN** 仅返回该日期范围内的 usage 行，且汇总与行集合一致

### Requirement: Invoice usage lines

系统 SHALL 提供 `GET /api/tenant/invoices/{id}/lines`，返回该账单所属租户、对应账期（`YYYY-MM`）的 usage 明细行。

#### Scenario: Expand invoice lines

- **WHEN** 租户对存在的 invoice id 请求 lines
- **THEN** HTTP 200，数组元素含 `request_id` / tokens / status 等用量字段

### Requirement: Project-scoped key and usage lists

当会话带有 `project_id`（项目子账号）时，`GET /api/tenant/keys` MUST 仅返回该项目 Key；`GET /api/tenant/usage` MUST 仅汇总这些 Key 的用量；`POST /api/tenant/keys` MUST 将新 Key 绑定到该 `project_id`。

#### Scenario: Sub-account lists only project keys

- **WHEN** 会话 `project_id=P` 的用户列出 keys
- **THEN** 结果中每条 Key 的 `project_id` 均为 `P`

### Requirement: Department CRUD and scoping

租户 SHALL 能管理部门（`GET/POST /api/tenant/departments`）；项目与用户可绑定 `department_id`。当会话带有 `department_id` 时，项目列表与 Key 列表 MUST 限定在该部门（及其下项目）。

#### Scenario: Department-scoped project list

- **WHEN** 会话 `department_id=D` 的用户列出 projects
- **THEN** 仅返回 `department_id=D` 的项目

### Requirement: Department quotas

部门可配置 `max_requests` / `max_tokens`；系统 MUST 以 `department:{id}` 作用域纳入预算校验。

#### Scenario: Department budget blocks

- **WHEN** 部门 max_requests=1 且已用满，绑定该部门项目的 Key 再请求
- **THEN** 返回 402 `insufficient_quota`
