# Proposal: dual-form-deploy

## Why

ADR 0001 要求 SaaS / 私有化同源切换，但控制面 Key/账单未按 `tenant_id` 过滤，跨租户可串读。需硬隔离验收、双形态示例配置与交付手册。

## What Changes

- 控制面 Key / Invoice 带 `tenant_id`；列表与吊销强制租户谓词
- `deployment.mode=saas` 时拒绝空 `tenant_id` 的租户会话与 Key 创建
- `private` 模式缺省 `tenant_default`（兼容现有演示）
- 示例配置 `private.example.yaml` / `saas.example.yaml` + Compose/交付手册
- 隔离验收测试；运营台展示部署形态

## Non-goals

- 独立控制面端口、Helm、真多库分片、SaaS 自助注册
