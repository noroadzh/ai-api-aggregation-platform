## ADDED Requirements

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
