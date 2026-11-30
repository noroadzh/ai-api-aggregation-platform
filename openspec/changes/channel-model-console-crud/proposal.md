# Proposal: channel-model-console-crud

## Why

运营只能启停渠道、只读模型别名，无法在控制台完成 NewAPI 式配置。

## What Changes

- Admin CRUD channels（含 api_key 写入一次）与 model-aliases
- 控制台表单
- 审计 + 路由热更新

## Non-goals

渠道密钥 KMS、按租户 BYOK 隔离 UI
