# control-plane-tenant Specification

## Purpose
租户可管理 API Key、查看用量与账单列表；Key 明文仅创建时返回一次。

## Requirements

### Requirement: API key lifecycle

系统 SHALL 允许租户会话 `GET/POST /api/tenant/keys` 与吊销；创建响应 MUST 含一次性 `key` 明文；后续列表仅 prefix。

#### Scenario: Create key returns plaintext once

- **WHEN** 租户创建 Key
- **THEN** 响应含完整 key，且之后 GET 列表不再含完整 key

### Requirement: Usage and invoices read

系统 SHALL 提供 `GET /api/tenant/usage`（汇总+明细）与 `GET /api/tenant/invoices`。

#### Scenario: Usage summary available

- **WHEN** 租户会话查询用量
- **THEN** 返回 request_count 等汇总字段（可为空计数）
