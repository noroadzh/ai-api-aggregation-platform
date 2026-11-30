## MODIFIED Requirements

### Requirement: Emit usage record per chat

每次成功或上游失败结束的 Chat 请求，系统 MUST 产生一条 usage 记录，至少包含 `request_id`、`tenant_id`、`key_id`、`model_alias`、`channel_id`（若已选中）、`status`，以及网关观测的 `latency_ms`（非负整数毫秒）。

#### Scenario: Successful chat records usage

- **WHEN** Chat 成功完成
- **THEN** 存在一条与响应 `X-Request-Id` 相同 `request_id` 的 usage 记录，且 `status` 为成功

#### Scenario: Latency recorded

- **WHEN** Chat 成功完成
- **THEN** 对应 usage 记录的 `latency_ms` ≥ 0，并在控制台/CSV 可展示

## ADDED Requirements

### Requirement: Export includes latency

用量 CSV 导出 MUST 包含 `latency_ms` 列。

#### Scenario: CSV header has latency_ms

- **WHEN** 租户或管理员导出 usage CSV
- **THEN** 表头包含 `latency_ms`
