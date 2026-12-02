# request-body-retention Specification

## Purpose
可选地将经 redact 的请求/响应正文摘要按 request_id 短期留存，并按 TTL 清理。

## Requirements

### Requirement: Optional body retention with TTL

系统 SHALL 支持配置 `logging.body_retention_ttl`（时长；零或未配置表示不留存正文）。当 TTL > 0 时，系统 MAY 按 `request_id` 暂存经 redact 后的请求/响应正文摘要或片段，并 MUST 在超过 TTL 后不可再被检索（purge）。正文留存 MUST 遵守既有 `redact_messages` / `max_message_chars` 约束；默认配置 MUST 不在未显式开启时长期保留明文对话。

#### Scenario: TTL expiry

- **WHEN** body retention 已开启且某条记录超过 TTL
- **THEN** 后续按 request_id 查询 MUST 得不到该正文（已 purge 或视为不存在）

#### Scenario: Disabled by default path

- **WHEN** `body_retention_ttl` 为 0 或未配置
- **THEN** 系统 MUST NOT 持久化请求/响应正文（仅可有不含正文的访问日志）
