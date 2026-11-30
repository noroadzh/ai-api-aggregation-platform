# control-plane-admin Specification

## Purpose
平台运营可管理上游渠道与模型别名，且渠道密钥不明文回显。

## Requirements

### Requirement: List and mutate channels

系统 SHALL 提供运营会话下的渠道列表与启停（至少 PATCH enabled）；列表 MUST NOT 包含上游 api_key 明文。

#### Scenario: List channels without secrets

- **WHEN** 有效运营会话调用 `GET /api/admin/channels`
- **THEN** 返回渠道数组且字段不含 api_key 明文

### Requirement: List model aliases

系统 SHALL 提供 `GET /api/admin/model-aliases` 返回别名与绑定渠道 id 列表。

#### Scenario: List aliases

- **WHEN** 运营会话调用该接口
- **THEN** 返回 HTTP 200 与别名列表
