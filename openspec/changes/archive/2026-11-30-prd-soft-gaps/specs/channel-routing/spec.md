## ADDED Requirements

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
