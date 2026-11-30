# Proposal: ops-observability

## Why

P1–P5 已具备控制面与计费限流，但运营缺少审计查询、异常 webhook 与用量对账导出，无法满足商用治理最低线。

## What Changes

- 控制面写操作写入审计日志；`GET /api/admin/audit-logs`
- 可配置告警 webhook：余额不足、限流、渠道停用时 POST JSON（失败不阻断主路径）
- 用量对账 CSV：`GET /api/admin/exports/usage.csv`、`GET /api/tenant/exports/usage.csv`
- 控制台：运营审计页；用量页导出按钮
- 运维短文：`docs/04-运维与运营/`

## Non-goals

- OpenTelemetry/Prometheus 全量指标、告警规则引擎、不可篡改 WORM 存储、定时对账任务
