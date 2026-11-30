# channel-routing Specification

## Purpose

将模型别名解析为候选上游渠道，按优先级与权重选择渠道，并在可重试失败时 failover 到下一候选。

## Requirements

### Requirement: Model alias to channels

系统 SHALL 将请求中的 `model` 解析为已配置的模型别名，并得到有序候选渠道列表。未知模型 MUST 返回客户端错误（HTTP 400）与明确错误码 `invalid_model`。

#### Scenario: Known alias resolves

- **WHEN** 请求 `model` 为已配置别名且至少有一个启用渠道
- **THEN** 路由产生非空候选列表并选中一个渠道发起调用

#### Scenario: Unknown model

- **WHEN** 请求 `model` 未配置
- **THEN** 系统返回 HTTP 400 与错误码 `invalid_model`，且不调用上游

### Requirement: Priority and weight selection

系统 SHALL 先按渠道 `priority` 降序分组，再在最高可用优先级组内按 `weight` 加权选择。

#### Scenario: Higher priority preferred

- **GIVEN** 两渠道均可用于同别名，priority 分别为 10 与 1
- **WHEN** 发起 Chat
- **THEN** 系统优先选用 priority=10 的渠道（在其可用时）

### Requirement: Failover on retryable upstream failure

当选中渠道返回可重试失败（如 5xx 或超时）且仍有候选时，系统 MUST 尝试下一候选；全部失败后返回上游错误映射（HTTP 502 或 `upstream_error`）。

#### Scenario: Failover to backup channel

- **GIVEN** 主渠道对 stub 返回可重试错误，备份渠道成功
- **WHEN** 发起 Chat
- **THEN** 最终对客户端返回成功响应，且用量/路由记录反映实际成功渠道

