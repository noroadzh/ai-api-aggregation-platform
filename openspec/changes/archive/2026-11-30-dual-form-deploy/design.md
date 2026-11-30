# Design: dual-form-deploy

## Decisions

1. **同一进程、同一 API**：形态只影响默认租户与校验严格度，不拆二进制。
2. **硬隔离面**：tenant 会话下的 keys / invoices / usage / balance / revoke 必须以 `sess.TenantID` 过滤；admin 可读全量 usage。
3. **SaaS**：`deployment.mode=saas` 时，租户登录用户与 CreateKey 的 `tenant_id` 不得为空；private 下空则落到 `tenant_default`。
4. **配置包**：`configs/private.example.yaml`、`configs/saas.example.yaml` 从 example 派生；手册写清切换步骤。

## Tests

- 两租户各建 Key → A 列不到 B；A 吊销 B 的 id → 404
- 两租户用量互不可见
- saas 模式空 tenant 登录用户不签发会话（配置校验 / 登录失败）
