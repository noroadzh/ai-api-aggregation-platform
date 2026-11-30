# Design: ops-observability

## Decisions

1. **审计**：进程内环形/切片存储（与控制面一致）；字段 `actor, action, target, payload_digest, created_at`；不落密钥明文。
2. **Webhook**：`alerts.webhook_url`；异步 HTTP POST，3s 超时，错误只打日志。
3. **导出**：UTF-8 CSV，列含 request_id/tenant/model/tokens/sell_micro/currency/status；租户导出自过滤。
4. **触发审计的动作**：login、channel.enable/disable、key.create/revoke、invoice.rebuild。
