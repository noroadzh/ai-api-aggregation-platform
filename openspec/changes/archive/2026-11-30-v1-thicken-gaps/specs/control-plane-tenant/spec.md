## ADDED Requirements

### Requirement: Department CRUD and scoping

租户 SHALL 能管理部门（`GET/POST /api/tenant/departments`）；项目与用户可绑定 `department_id`。当会话带有 `department_id` 时，项目列表与 Key 列表 MUST 限定在该部门（及其下项目）。

#### Scenario: Department-scoped project list

- **WHEN** 会话 `department_id=D` 的用户列出 projects
- **THEN** 仅返回 `department_id=D` 的项目
