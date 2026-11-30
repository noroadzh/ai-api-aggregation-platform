# Proposal: quota-ratelimit-mvp

## Why

P2 已有按 Key 的 RPM 骨架，但缺 TPM、余额熔断与统一错误码。网关需在鉴权后拒绝超额请求，避免无上限消耗。

## What Changes

- 配置：`rate_limit.tpm`；可选 `tenants[].balance_micro`
- 按 Key 固定窗口 RPM（已有）+ TPM（本轮）
- 租户余额：请求前 `balance_micro > 0` 才放行；成功批价后实扣 `sell_micro`（允许一次打成负余额，下次拒绝）
- 错误码：`rate_limit_exceeded` → 429；`insufficient_quota` → 402
- `GET /api/tenant/balance` 供控制台展示

## Non-goals

- 预扣/多退少补、并发信号量、按模型分桶、TPM 精确 tokenizer、SaaS 充值支付
