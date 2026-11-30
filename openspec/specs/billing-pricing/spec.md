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
