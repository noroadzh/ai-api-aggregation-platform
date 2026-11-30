## ADDED Requirements

### Requirement: Explainable routing debug headers

当请求带 `X-Debug-Routing: 1` 时，Chat 成功响应 MUST 包含 `X-Routing-Strategy`、`X-Routing-Channel`、`X-Routing-Candidates`（有序候选 channel id）。

#### Scenario: Debug headers on success

- **WHEN** 带调试头的非流式 Chat 成功
- **THEN** 响应含上述三个头且 Channel 为实际选用渠道
