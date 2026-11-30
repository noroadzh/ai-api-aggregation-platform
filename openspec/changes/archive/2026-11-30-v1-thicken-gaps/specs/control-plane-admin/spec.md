## ADDED Requirements

### Requirement: Admin routing settings endpoint

系统 SHALL 提供 `GET /api/admin/routing` 与 `PUT /api/admin/routing`（需运营写权限）以管理路由策略。

#### Scenario: Get routing

- **WHEN** 运营会话 GET `/api/admin/routing`
- **THEN** 响应包含当前 `strategy` 字段
