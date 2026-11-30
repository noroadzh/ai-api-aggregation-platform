# UT-ALERT — 告警规则

### UT-ALERT-01 连续失败阈值

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `alert/rules_test.go` → `TestRulesThreshold` |
| 期望 | 第 N 次失败触发 Notify；成功后计数清零 |
