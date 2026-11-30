## ADDED Requirements

### Requirement: Routing config includes scoped maps

`GET/PUT /api/admin/routing` SHALL 暴露 `strategy` 以及可选 `alias_strategies` / `tenant_strategies` 映射。

#### Scenario: Put alias strategy

- **WHEN** 管理员 PUT `{"strategy":"weight","alias_strategies":{"gpt-demo":"cost"}}`
- **THEN** GET 返回该 alias 映射
