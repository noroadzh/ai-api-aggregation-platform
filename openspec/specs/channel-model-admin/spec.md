# channel-model-admin Specification

## Purpose
TBD - created by archiving change channel-model-console-crud. Update Purpose after archive.

## Requirements

### Requirement: Channel CRUD

Admins SHALL create, update, and delete channels via `/api/admin/channels`. API key plaintext SHALL be accepted on write and MUST NOT appear in list responses.

#### Scenario: Create channel

- **WHEN** an admin posts a new channel with id, provider, base_url
- **THEN** the channel appears in `GET /api/admin/channels` without an `api_key` field

#### Scenario: Delete channel

- **WHEN** an admin deletes a channel by id
- **THEN** subsequent list calls omit that channel and routing is refreshed

### Requirement: Model alias CRUD

Admins SHALL create, update, and delete model aliases via `/api/admin/model-aliases`.

#### Scenario: Upsert alias

- **WHEN** an admin posts an alias with at least one channel_id
- **THEN** the alias is listed and catalog/routing reflect the binding

### Requirement: Channel group and capabilities

渠道创建/更新 API 与列表视图 SHALL 支持 `group`（如 `official`|`relay`|`backup`）与 `capabilities`（字符串标签数组）。持久化时 MUST 保留这些字段（如写入 `config_json`）。

#### Scenario: Upsert channel with group

- **WHEN** 管理员 PUT/POST 渠道并指定 `group=official` 与 `capabilities=["chat"]`
- **THEN** 后续 `GET /api/admin/channels` 返回相同 group 与 capabilities
