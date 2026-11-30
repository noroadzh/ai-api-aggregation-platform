# UT-CONTROLSTORE — 控制面存储

### UT-CONTROLSTORE-01 渠道 CRUD

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `controlstore/memory_test.go` → `TestChannelCRUD` |
| 期望 | Upsert/Delete/List；列表视图无 api_key |

### UT-CONTROLSTORE-02 模型别名 CRUD

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `TestAliasCRUD` |
| 期望 | Upsert/Delete 后 Snapshot 反映变更 |
