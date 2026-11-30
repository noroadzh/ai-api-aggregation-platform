# 商用硬化（按建议）

状态：**已完成**（2026-11-30）

- [x] Compose 含 Gateway + 验收脚本（注册→重启→登录）
- [x] GitHub Actions CI
- [x] 安全：env 覆盖 DSN/KEK；验证 token 默认不回显；dev bypass 文档/默认关
- [x] 渠道/别名元数据落 PG
- [x] 更新交付文档

验证：`cd server && go test ./...` 通过；`cd web && npm test` 通过。
