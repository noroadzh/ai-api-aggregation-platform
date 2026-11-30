# Proposal: wallet-redeem-mvp

## Why
对齐 NewAPI 钱包：充值码兑换与调账，余额变动可审计。

## What Changes
- 充值码生成/列表/兑换 API；管理员调账
- 可选 PG `redeem_codes` / `wallet_ledger`
- 控制台钱包页 + 个人中心兑换

## Non-goals
支付网关对接、发票支付状态机
