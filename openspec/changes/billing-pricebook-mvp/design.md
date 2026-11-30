# Design

批价公式（整数）：`sell = prompt_tokens * prompt_micro_per_1k / 1000 + completion_tokens * completion_micro_per_1k / 1000`（整除截断，MVP 可接受；单测锁定样例）。

价目来自 YAML `price_book.items[]`；默认内置 gpt-demo / claude-demo。

账单：按 `YYYY-MM` 汇总该租户成功 usage 的 sell_micro，写入/替换 invoices 内存（及 PG 若后续接表）。
