## ADDED Requirements

### Requirement: Project-bound console user

控制台用户 MAY 绑定 `project_id`。登录签发的会话 MUST 携带该 `project_id`；登录 JSON MUST 暴露 `project_id` 字段（可为空）。

#### Scenario: Login returns project_id

- **WHEN** 绑定了 `project_id` 的用户登录成功
- **THEN** 响应包含相同的 `project_id`，且后续会话鉴权可见该值

#### Scenario: Admin create user with project

- **WHEN** 管理员创建用户并传入 `project_id`
- **THEN** 用户记录持久化该字段且列表 API 可见
