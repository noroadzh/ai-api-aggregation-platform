# 正式版 V1 Wave 2 backlog（P1 补齐）

Wave 1 合并后执行。实现施工单见 [20261130-formal-v1-wave2-impl.md](./20261130-formal-v1-wave2-impl.md)。

**OpenSpec**：归档 `openspec/changes/archive/2026-11-30-formal-v1-wave2-p1/`；主规格已 sync。

| 项 | PRD | 状态 |
|---|---|---|
| 部门/项目子账号 | F-04 | Done：User/Session `project_id`；Key/用量过滤；用户管理可绑项目 |
| 渠道分组一等公民 | U-03 | Done：Group CRUD + 同优先级 official→relay→backup |
| 过载排队 | R-07 | Done：`queue_timeout_ms` / `queue_size` + WaitConcurrency |
| 价目表控制台 CRUD | B-02 | Done：PUT price-books / items + `/pricing` 页 |
| 响应缓存 | E-02 | Done：`cache.ttl_seconds`；令牌预算 Progress |
| 账单明细展开 | 控制台 | Done：`/invoices/{id}/lines` + Table expand |
| 渠道能力标签 | U-01 | Done：capabilities 字段 + 筛选 |

## 明确仍不在 V1 范围

全量 Agent/MCP、自研推理、AGPL fork、商务报价数字、完整工单系统。
