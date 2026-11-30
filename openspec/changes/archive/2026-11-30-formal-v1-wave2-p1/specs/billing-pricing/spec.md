## ADDED Requirements

### Requirement: Admin price book mutation

运营会话 SHALL 能热更新价目：`PUT /api/admin/price-books` 替换整本；`PUT /api/admin/price-books/items` 按 `model_alias` upsert 单项；`DELETE /api/admin/price-books/items/{model}` 删除单项。更新后 Chat 批价 MUST 使用新价目。

#### Scenario: Upsert price item

- **WHEN** 管理员 upsert 某 `model_alias` 的售价 micro
- **THEN** `GET /api/admin/price-books` 返回的 items 含该模型最新价格
