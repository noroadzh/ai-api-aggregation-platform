## ADDED Requirements

### Requirement: Channel group and capabilities

渠道创建/更新 API 与列表视图 SHALL 支持 `group`（如 `official`|`relay`|`backup`）与 `capabilities`（字符串标签数组）。持久化时 MUST 保留这些字段（如写入 `config_json`）。

#### Scenario: Upsert channel with group

- **WHEN** 管理员 PUT/POST 渠道并指定 `group=official` 与 `capabilities=["chat"]`
- **THEN** 后续 `GET /api/admin/channels` 返回相同 group 与 capabilities
