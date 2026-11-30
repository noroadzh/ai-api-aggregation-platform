## ADDED Requirements

### Requirement: Cost by department export

系统 SHALL 提供按部门汇总的成本 CSV 导出（admin 与 tenant 路径）。

#### Scenario: Admin export

- **WHEN** 运营 GET `/api/admin/exports/cost-by-department.csv`
- **THEN** 返回 CSV 含 department_id 与 cost/sell 汇总
