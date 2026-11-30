## ADDED Requirements

### Requirement: Suspected key leak alert

当 Chat 成功响应（含流式聚合文本）匹配硬编码供应商 Key 启发式模式（如 `sk-`、`sk-ant-`）时，系统 SHALL 发出告警事件 `key_leak_suspected`；告警与日志 MUST NOT 包含匹配到的密钥明文。

#### Scenario: Leak pattern triggers alert

- **WHEN** assistant 内容包含可识别的 `sk-…` 类模式
- **THEN** alerter 收到 `type=key_leak_suspected`，且 payload 不含完整密钥明文

### Requirement: License expiry alerts

私有化配置了 `license.expires_at` 时，系统 SHALL 在许可已过期或临近到期窗口（默认 30 天）发出告警（`license_expired` / `license_expiring_soon`），并在启动与周期性检查中执行。

#### Scenario: Expiring soon alert

- **WHEN** 当前时间距 `expires_at` 不超过 30 天且尚未过期
- **THEN** 发出 `license_expiring_soon` 告警（至少启动时一次）
