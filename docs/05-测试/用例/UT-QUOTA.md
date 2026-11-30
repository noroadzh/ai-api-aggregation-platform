# UT-QUOTA — 租户/项目预算

### UT-QUOTA-01 租户请求与 Token 上限

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `infrastructure/quota/budget_test.go` → `TestBudgetRequestsAndTokens` |
| 期望 | 超限后 Allow 返回 false |

### UT-QUOTA-02 项目维度配额（F-04/X-03）

| 项 | 内容 |
|---|---|
| 优先级 | P1 |
| 自动化 | `TestBudgetProjectScope` |
| 期望 | `project:` scope 独立计数，不影响租户 scope |
