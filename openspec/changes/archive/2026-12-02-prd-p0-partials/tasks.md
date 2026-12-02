# Tasks

## 1. Billing: channel price + display_minor

- [x] 1.1 TDD：`FindPrice` 渠道优先 / 回落；`MicroToDisplayMinor` half-up 单测
- [x] 1.2 `PriceItem.ChannelID`、chat `price()` 传入 channel；migration + pricebook store
- [x] 1.3 余额/账单 API 返回 `*_display_minor`；web 价目可填 channel、金额用 display_minor

## 2. Quota: tenant / model limits

- [x] 2.1 TDD：多层 Allow 任一超限拒绝
- [x] 2.2 conf + httpserver 在 Chat 路径叠加 tenant / tenant+model 限流键
- [x] 2.3 示例配置注释；必要时 admin 只读展示当前生效上限

## 3. Request body retention

- [x] 3.1 TDD：TTL 过期不可读；ttl=0 不存正文
- [x] 3.2 `logging.body_retention_ttl` + 内存 store + reqlog 挂钩 + purge

## 4. Console RBAC

- [x] 4.1 `Role` 含 admin/operator/readonly/user；去掉 normalize 折叠
- [x] 4.2 `canAccessPath` / `canMutate`；AppShell 与写按钮按角色裁剪

## 5. Weighted routing + page

- [x] 5.1 TDD：`score` 策略按 weights 排序
- [x] 5.2 Router weights + admin routing API 字段；`web` `/routing` 页（全局 strategy/weights + 作用域 map）

## 6. Verify

- [x] 6.1 `cd server && go test ./...`；`cd web && npm test`（及相关）
- [x] 6.2 更新 `docs/00` PARTIAL 列表口径；勾选本 tasks
