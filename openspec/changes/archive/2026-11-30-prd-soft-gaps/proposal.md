# Proposal: PRD soft gaps harden

## Why

Formal V1 可售主路径已齐；对照 PRD 仍剩软 P0：U-04 作用域策略、概设 R-4 可解释路由、R-03 成功率健康、R-04 per-key 权重；以及 B-05 控制台结算入口与 F-04/B-06 部门配额/分摊深化。

## What Changes

1. 路由：别名/租户级 strategy；成功率进入 stability；渠道 Key 加权；可选 debug 响应头
2. 控制台：结算 CSV 下载
3. 部门：配额字段 + budget scope；按部门成本导出

## Capabilities

- `channel-routing` / `control-plane-admin` / `gateway-http` / `control-plane-tenant` / `billing-pricing`

## Impact

数据面 Chat 响应头与 OrderForAttempt 签名扩展；管理 API routing body 扩展；部门 API/表字段扩展。
