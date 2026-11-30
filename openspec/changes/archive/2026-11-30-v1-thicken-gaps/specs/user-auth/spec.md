## ADDED Requirements

### Requirement: Department on console user session

控制台用户 MAY 绑定 `department_id`。登录会话与登录 JSON MUST 携带该字段（可空）。

#### Scenario: Login returns department_id

- **WHEN** 绑定了部门的用户登录成功
- **THEN** 响应包含相同 `department_id`
