# PRD 剩余需求 Implementation Plan

状态：**已完成**（MVP 深度，2026-11-30）

按 PRD 未完成项做 MVP 闭环（P0 深化 + P1 主体 + P2 可交付切片）。正文在本文件。

## 范围

| 块 | ID | 交付 |
|---|---|---|
| 适配器 | A-05 | azure / gemini / bedrock / openai_compatible |
| 嵌入 | A-06 | `POST /v1/embeddings`（OpenAI 兼容） |
| 路由 | R-05/U-05/R-07 | 策略 cost\|stability\|hybrid；过载降级模型 |
| 限流 | R-06 | Key 并发闸 |
| 配额 | B-03 | 次数/Token 预算（租户配置） |
| 成本 | B-02/B-05 | usage.cost_micro；渠道结算 CSV |
| Key | S-02 | 模型范围 / IP / 过期 |
| RBAC | S-03 | admin / operator / readonly / user |
| 许可 | F-05/S-07 | private license 校验与到期告警 |
| 分组 | U-03 | channel.group |
| 项目 | F-04/X-03 | Key.project_id + 配额钩子 |
| 风控/安 | S-04/S-05 | 异常 QPS 告警；content_safety 默认关 |
| DX | X-05/X-04/E-01 | OpenAPI、支持路径、竞品表 |

## 验收

`go test ./...`、文档清单更新、推送 main。
