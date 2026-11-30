# Design: quota-ratelimit-mvp

## Decisions

1. **RPM/TPM**：固定 1 分钟窗口，维度 `key_id`。TPM 在请求前用估算 token（`max_tokens` 或默认 1024）做 `Check+Reserve`；完成后若实际更大再补记差额。
2. **余额**：MVP「完成后实扣 + 负余额熔断」。未配置 `tenants` 时不启用余额检查（私有化演示默认无限）。
3. **Redis**：RPM/TPM 共用 Redis 客户端；失败 fail-open（与现 RPM 一致）。余额进程内内存（P2 控制面仍内存）。
4. **HTTP**：402 `insufficient_quota`；429 `rate_limit_exceeded`（RPM 与 TPM 同一码，message 区分）。

## Components

- `port.RateLimiter`：扩展 TPM
- `port.BalanceBook`：HasCredit / Debit / Get
- `infrastructure/ratelimit`：Memory + Redis
- `infrastructure/balance`：Memory
- `httpserver.withAuth`：RPM；`handleChat`：TPM 估算 + 余额；chat 成功后 Debit + RecordTPM
