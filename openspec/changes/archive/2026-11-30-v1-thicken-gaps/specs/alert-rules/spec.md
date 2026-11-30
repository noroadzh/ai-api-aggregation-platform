## ADDED Requirements

### Requirement: TLS certificate expiry alerts

当配置了可解析的 TLS 证书文件路径时，系统 SHALL 检查证书 `NotAfter`；已过期发出 `cert_expired`，临近窗口（默认 30 天）发出 `cert_expiring_soon`。

#### Scenario: Expiring cert alert

- **WHEN** 证书将在 30 天内过期且尚未过期
- **THEN** alerter 收到 `cert_expiring_soon`
