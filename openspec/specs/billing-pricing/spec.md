# billing-pricing Specification

## Purpose
按价目以 micro 为单位对 Chat 用量批价，并汇总为租户周期账单。

## Requirements

### Requirement: Price successful chat usage

系统 SHALL 在成功 Chat 的 usage 上写入 `sell_micro` 与币种，依据当前价目中该模型的每 1K token 单价。

#### Scenario: Known model priced

- **GIVEN** 价目含模型单价
- **WHEN** Chat 成功且带 token usage
- **THEN** usage 记录含非零或按公式计算的 `sell_micro`

### Requirement: Rebuild period invoice

租户会话可触发按账期重建账单；系统 MUST 汇总该期成功用量的 sell_micro。

#### Scenario: Rebuild current month

- **WHEN** 租户调用重建账单接口
- **THEN** invoices 列表出现该账期记录且 total 等于用量 sell 合计

### Requirement: Admin price book mutation

运营会话 SHALL 能热更新价目：`PUT /api/admin/price-books` 替换整本；`PUT /api/admin/price-books/items` 按 `model_alias` upsert 单项；`DELETE /api/admin/price-books/items/{model}` 删除单项。更新后 Chat 批价 MUST 使用新价目。

#### Scenario: Upsert price item

- **WHEN** 管理员 upsert 某 `model_alias` 的售价 micro
- **THEN** `GET /api/admin/price-books` 返回的 items 含该模型最新价格

### Requirement: Persist price book when Postgres configured

当 `postgres.dsn` 已配置时，价目 upsert/delete/整本替换 MUST 写入 Postgres；进程重启后加载的价目 MUST 与库中一致（优先于 YAML 种子中的同 book）。

#### Scenario: Survives restart

- **WHEN** 管理员 upsert 价目项且 Postgres 可用，随后进程按同一 DSN 重新加载
- **THEN** `GET /api/admin/price-books` 仍包含该 `model_alias` 最新价格

### Requirement: Cost by department export

系统 SHALL 提供按部门汇总的成本 CSV 导出（admin 与 tenant 路径）。

#### Scenario: Admin export

- **WHEN** 运营 GET `/api/admin/exports/cost-by-department.csv`
- **THEN** 返回 CSV 含 department_id 与 cost/sell 汇总
