# usage-metering Specification

## Purpose

为每次 Chat 请求采集可审计的用量记录（request_id、租户、key、模型、渠道、tokens、耗时），作为后续计费批价的输入钩子。

## Requirements

### Requirement: Emit usage record per chat

每次成功或上游失败结束的 Chat 请求，系统 MUST 产生一条 usage 记录，至少包含 `request_id`、`tenant_id`、`key_id`、`model_alias`、`channel_id`（若已选中）、`status`，以及网关观测的 `latency_ms`（非负整数毫秒）。

#### Scenario: Successful chat records usage

- **WHEN** Chat 成功完成
- **THEN** 存在一条与响应 `X-Request-Id` 相同 `request_id` 的 usage 记录，且 `status` 为成功

#### Scenario: Latency recorded

- **WHEN** Chat 成功完成
- **THEN** 对应 usage 记录的 `latency_ms` ≥ 0，并在控制台/CSV 可展示

### Requirement: Prefer upstream token usage

若上游响应提供 token usage，系统 MUST 采用该值写入记录；若无 usage，系统 MAY 记 0 并标记 `usage_source=estimated` 或 `missing`（本 change 允许 missing）。

#### Scenario: Upstream usage copied

- **WHEN** stub 上游返回 `usage.prompt_tokens` 与 `completion_tokens`
- **THEN** usage 记录中对应字段与上游一致，且 `usage_source` 表明来自上游

### Requirement: Export includes latency

用量 CSV 导出 MUST 包含 `latency_ms` 列。

#### Scenario: CSV header has latency_ms

- **WHEN** 租户或管理员导出 usage CSV
- **THEN** 表头包含 `latency_ms`
