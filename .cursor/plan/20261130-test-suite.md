# 测试体系补齐

## 目标

1. 人读：`docs/05-测试/` 编写说明 + 按模块的用例文档
2. 单测：补齐 wallet/userstore/controlstore/chat/metering/metrics 等缺口
3. 集成：`server/tests/integration` httptest 全链路（无真实上游）
4. 前端：关键 feature 单测

## 用例编号

`UT-<模块>-<序号>` / `IT-<流程>-<序号>` / `FE-<模块>-<序号>`

## 状态

- [x] `docs/05-测试/` 编写说明 + 用例文档
- [x] 单测补齐（userstore/wallet/controlstore/chat/metering/authn 等）
- [x] `server/tests/integration`（control/gateway/auth）
- [x] 前端 session 含 wallet 门禁用例
- [x] `go test ./...` / `npm test` 通过
