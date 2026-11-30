## ADDED Requirements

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
