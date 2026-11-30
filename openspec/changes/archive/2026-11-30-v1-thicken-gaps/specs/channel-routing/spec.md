## ADDED Requirements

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
