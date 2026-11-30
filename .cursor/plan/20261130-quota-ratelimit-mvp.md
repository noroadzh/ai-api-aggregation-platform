# P4 quota-ratelimit-mvp

OpenSpec: `openspec/changes/quota-ratelimit-mvp/`

## 目标

RPM（已有）+ TPM + 余额熔断 + 错误码对齐；租户可读余额。

## 任务

1. conf / port — 完成
2. ratelimit TPM + balance memory — 完成
3. httpserver + debit + `/api/tenant/balance` — 完成
4. 测试与推送 — 完成
