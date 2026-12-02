## ADDED Requirements

### Requirement: Tenant and model dimension rate limits

除既有 per-key RPM/TPM 外，系统 SHALL 支持按 `tenant_id` 与 `tenant_id+model` 维度的 RPM/TPM 上限（配置或控制面默认/覆盖）。鉴权后、上游调用前 MUST 校验各层；任一维超限 MUST 返回 HTTP 429 与错误码 `rate_limit_exceeded`。

#### Scenario: Tenant RPM exceeded

- **WHEN** 同一租户下多 Key 合计请求超过租户 RPM
- **THEN** 后续请求 MUST 被拒绝（429），即使单个 Key 未超限

#### Scenario: Model dimension exceeded

- **WHEN** 同一租户对某 model 的请求超过 `tenant+model` RPM/TPM
- **THEN** 该 model 的后续请求 MUST 429；其它 model 不受该条限制影响
