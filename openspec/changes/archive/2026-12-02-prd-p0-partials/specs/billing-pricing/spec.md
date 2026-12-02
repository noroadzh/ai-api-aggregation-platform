## ADDED Requirements

### Requirement: Channel-scoped price items

系统 SHALL 允许价目项携带可选 `channel_id`。批价时 MUST 优先匹配 `(model_alias, channel_id)` 与本次路由选中渠道一致的项；若不存在，MUST 回落匹配同 `model_alias` 且 `channel_id` 为空的项。

#### Scenario: Channel override wins

- **WHEN** 价目同时存在 model 级项与同一模型下某 `channel_id` 覆盖项，且请求成功路由到该渠道
- **THEN** `sell_micro` / `cost_micro` MUST 按覆盖项计算

#### Scenario: Fallback to model-level

- **WHEN** 选中渠道无覆盖项
- **THEN** 系统 MUST 使用 model 级项批价（行为与变更前一致）

### Requirement: Display minor half-up on money APIs

系统 SHALL 在余额与账单相关控制面响应中提供按「分」展示的整型字段（如 `balance_display_minor` / `amount_display_minor`），由内部 micro 经 half-up 换算（`display = floor((micro + 5000) / 10000)` 当 micro 为 10^-6、分为 10^-2）。控制台 MUST 优先使用这些字段展示金额，不得仅用截断的 `/1e6`。

#### Scenario: Half-up boundary

- **WHEN** `amount_micro = 15000`（1.5 分边界按实现约定）
- **THEN** API 返回的 display_minor MUST 符合 half-up 到分的规则，且与 `policy.MicroToDisplayMinor` 一致
