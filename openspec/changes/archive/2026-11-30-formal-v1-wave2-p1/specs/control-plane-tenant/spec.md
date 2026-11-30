## ADDED Requirements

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
