## Decisions

1. **Strategy 解析顺序**：alias → tenant → global。
2. **成功率**：Health 维护 rolling ok/fail；`SuccessRate` = ok/(ok+fail)；stability 偏好更高成功率，再比延迟。
3. **R-4**：请求头 `X-Debug-Routing: 1` 时写 `X-Routing-Strategy` / `X-Routing-Candidates` / `X-Routing-Channel`；默认不写候选列表。
4. **Key 权重**：`Channel.KeyWeights` 与 `APIKeys` 等长；缺省等权 RR。
5. **部门配额**：`departments.max_requests/max_tokens` → budget `department:{id}`；项目绑定部门时 Chat 校验。
6. **分摊**：`GET /api/admin|tenant/exports/cost-by-department.csv`。
