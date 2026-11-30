# IT-CONTROL — 控制面 HTTP 集成

### IT-CONTROL-01 管理员渠道与别名 CRUD

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `tests/integration/control_test.go` → `TestITChannelAliasCRUD` |
| 期望 | 登录后创建/删除渠道与别名均 200 |

### IT-CONTROL-02 钱包兑换闭环

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `TestITWalletRedeem` |
| 期望 | 管理员造码 → 用户兑换 → 余额增加 |

### IT-CONTROL-03 Metrics 可抓取

| 项 | 内容 |
|---|---|
| 优先级 | P1 |
| 自动化 | `TestITMetrics` |
| 期望 | GET /metrics 返回 200 且含 aigw_ 前缀指标名 |

### IT-CONTROL-04 项目创建与 Key 绑定

| 项 | 内容 |
|---|---|
| 优先级 | P1 |
| 自动化 | `control_test.go` → `TestTenantProjectAndKeyBinding` |
| 期望 | 创建项目 → Key 绑定 project_id → 成本分摊 CSV 可导出 |
