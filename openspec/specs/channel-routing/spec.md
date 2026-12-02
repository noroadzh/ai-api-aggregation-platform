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


### Requirement: Prefer official group within priority

在相同 `priority` 的候选渠道集合内，系统 SHALL 先按渠道分组排序：`official` 先于 `relay`，再先于 `backup`，再先于未分组；同一分组内再应用配置的路由策略（weight/cost/stability/hybrid）。

#### Scenario: Official before relay

- **WHEN** 模型绑定两个同 priority 渠道，分别为 `group=relay` 与 `group=official`
- **THEN** `OrderForAttempt` 结果中 official 渠道排在 relay 之前

### Requirement: Configurable routing strategy via admin API

运营会话 SHALL 可通过 `GET/PUT /api/admin/routing` 读取与更新路由 `strategy`（`weight`|`cost`|`stability`|`hybrid`）；更新后后续 Chat 路由 MUST 使用新策略。

#### Scenario: Put strategy hybrid

- **WHEN** 管理员 PUT `{"strategy":"hybrid"}`
- **THEN** GET 返回 `strategy=hybrid`，且路由组件采用 hybrid 排序

### Requirement: Latency influences stability scoring

系统 SHALL 记录渠道成功请求的延迟观测，并在 `stability`/`hybrid` 策略中偏好更低延迟的健康渠道（在相同优先级与分组约束内）。

#### Scenario: Faster channel preferred under stability

- **WHEN** 两渠道同 priority/group，A 的观测延迟显著低于 B，策略为 stability
- **THEN** OrderForAttempt 中 A 排在 B 之前（在权重随机关闭或确定性排序路径下可验证）

### Requirement: Scoped routing strategy

系统 SHALL 支持模型别名与租户级 `strategy` 覆盖；解析顺序 MUST 为 alias → tenant → global。

#### Scenario: Alias overrides global

- **WHEN** 全局 strategy=weight，别名 `m` 配置 cost
- **THEN** `OrderForAttempt("m", tenant)` 使用 cost 排序

### Requirement: Success rate in stability scoring

Health SHALL 记录成功/失败样本；`stability`/`hybrid` MUST 偏好更高成功率的健康渠道（同 priority/group 内）。

#### Scenario: Higher success preferred

- **WHEN** 两渠道同 priority/group，A 成功率显著高于 B，策略 stability
- **THEN** A 排在 B 之前

### Requirement: Weighted multi-key pool

渠道多 Key 池 MUST 支持可选权重；缺省等权轮询。

#### Scenario: Heavier key more often

- **WHEN** 渠道 APIKeys=[k1,k2]、KeyWeights=[9,1]
- **THEN** Credential 选择按权重分布（确定性测试用固定 rand）

### Requirement: Weighted score routing strategy

系统 SHALL 支持路由策略 `score`（或等价配置），按概设公式在同 priority/分组约束内排序候选：

`score = w_cost * costScore + w_latency * latencyScore + w_success * successScore + w_priority`

权重可通过 `GET/PUT /api/admin/routing` 的 `weights` 读写；缺省权重 MUST 有文档化默认值且非全零。

#### Scenario: Score prefers cheaper healthy channel

- **WHEN** strategy 为 `score`，两渠道同 priority/分组，成本与成功率不同
- **THEN** 更高综合 score 的渠道 MUST 优先被选中（在既有健康/熔断过滤之后）

#### Scenario: Weights update applies

- **WHEN** 运营更新 `weights`
- **THEN** 后续 Chat 路由 MUST 使用新权重计算 score
