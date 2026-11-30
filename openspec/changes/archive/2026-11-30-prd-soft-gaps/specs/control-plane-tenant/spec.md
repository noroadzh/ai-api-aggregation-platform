## ADDED Requirements

### Requirement: Department quotas

部门可配置 `max_requests` / `max_tokens`；系统 MUST 以 `department:{id}` 作用域纳入预算校验。

#### Scenario: Department budget blocks

- **WHEN** 部门 max_requests=1 且已用满，绑定该部门项目的 Key 再请求
- **THEN** 返回 402 `insufficient_quota`
