## ADDED Requirements

### Requirement: Prefer official group within priority

在相同 `priority` 的候选渠道集合内，系统 SHALL 先按渠道分组排序：`official` 先于 `relay`，再先于 `backup`，再先于未分组；同一分组内再应用配置的路由策略（weight/cost/stability/hybrid）。

#### Scenario: Official before relay

- **WHEN** 模型绑定两个同 priority 渠道，分别为 `group=relay` 与 `group=official`
- **THEN** `OrderForAttempt` 结果中 official 渠道排在 relay 之前
