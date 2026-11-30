## 1. 价目持久化

- [x] 1.1 迁移 `price_book_items` + load/save
- [x] 1.2 SetPriceBook/Upsert/Delete 写库
- [x] 1.3 单测或 IT：有 DB 时 round-trip（可用 sqlmock/内存跳过则测 Memory 钩子）

## 2. 路由可配可观测

- [x] 2.1 Health 记录延迟；stability/hybrid 使用
- [x] 2.2 GET/PUT `/api/admin/routing`
- [x] 2.3 控制台展示/修改 strategy

## 3. 部门子账号

- [x] 3.1 departments 实体 + API
- [x] 3.2 User/Project/Session department_id
- [x] 3.3 列表过滤 + 控制台

## 4. 证书告警

- [x] 4.1 解析 PEM NotAfter + 告警
- [x] 4.2 配置 `tls.cert_file` + 启动/定时

## 5. 多模态

- [x] 5.1 `/v1/images/edits`、`/v1/audio/speech` 代理
- [x] 5.2 鉴权用例 + 文档边界

## 6. 收尾

- [x] 6.1 `go test ./...`、`web` build
- [x] 6.2 sync 主规格并 archive
