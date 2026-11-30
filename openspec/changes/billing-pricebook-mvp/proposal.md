# Proposal: billing-pricebook-mvp

## Why

用量已可记录，但售价仍为占位。需要最小价目与按 token micro 批价，并生成/刷新租户账单，控制台账单页展示真批价结果。

## What Changes

- 配置价目（模型 → prompt/completion 每 1K token 的 sell_micro + 币种）
- Chat 成功路径批价写入 usage（sell_micro / currency）
- `GET /api/admin/price-books`；`POST /api/tenant/invoices/rebuild` 按账期汇总
- 用量汇总 `amount_micro` 改为真实 sell 合计

## Non-goals

- 多版本价目生效窗、FX 汇兑、成本侧对账、预扣余额
