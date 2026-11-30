## Context

Wave 2 已实现；本设计记录方案以便 sync 主规格。

## Goals / Non-Goals

**Goals**

- 固化 F-04 / U-03 / U-01 / R-07 / B-02 / E-02（子集）与账单明细的可验收行为

**Non-Goals**

- 语义缓存、完整工单、Agent/MCP、Helm
- 部门树（仅 project 绑定子账号）

## Decisions

1. **分组调度**：同 priority 内按 GroupRank(official&lt;relay&lt;backup&lt;other)，再跑既有 weight/cost/… 策略。
2. **能力标签**：自由字符串数组，仅控制台筛选/展示，不强制路由过滤（可后续加）。
3. **价目 CRUD**：进程内热更新 `control.Service.Prices` 并同步 `chat.Service.Prices`；不强制立刻写回 YAML。
4. **子账号**：`User.ProjectID` → Session；ListKeys/Usage/CreateKey 按项目收紧。
5. **排队**：`WaitConcurrency` 轮询 Acquire，超时后走既有拒绝/降级模型路径。
6. **缓存**：仅非流式；键 = tenant+model+messages 指纹；响应头 `X-Cache: HIT|MISS`。

## Risks / Trade-offs

- 价目不落库 → 进程重启回 YAML；可接受为 V1 Wave2，后续可加 persist change
- 排队为忙等短 sleep → 简单但非最优公平队列

## Migration Plan

- `009_user_project_channel_caps.sql`（users.project_id）
- 渠道 group/capabilities 存 `channels.config_json`

## Open Questions

- 无（回溯）
