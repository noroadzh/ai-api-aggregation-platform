## 1. Key 轮换（S-01）

- [x] 1.1 authn Rotate / SweepGrace + 宽限期鉴权
- [x] 1.2 controlstore RotateKey + `POST …/keys/{id}/rotate`
- [x] 1.3 迁移 `previous_key_hash` / `grace_until`
- [x] 1.4 控制台「轮换」按钮
- [x] 1.5 用例：RotateGrace / TestTenantRotateKey

## 2. 泄露扫描（S-04）

- [x] 2.1 `risk/leakscan` 模式匹配（不落明文）
- [x] 2.2 chat Complete/Stream 命中 → `key_leak_suspected`
- [x] 2.3 用例：FindSecretLeak / CompleteLeakScan

## 3. 计量与用量筛选（B-01）

- [x] 3.1 UsageRecord.LatencyMs + PG/CSV
- [x] 3.2 UsageRange from/to API + 控制台 RangePicker
- [x] 3.3 用例：UsageDateFilter / inDateRange

## 4. 生产持久化与许可（S-07）

- [x] 4.1 `deployment.require_persist` fail-fast + Compose 基线
- [x] 4.2 许可临近/过期告警定时
- [x] 4.3 PRD/部署文档 V1.0

## 5. 验收

- [x] 5.1 `go test ./...`
- [x] 5.2 `web` build

## Retroactive

实现已在 Wave 1 完成；本 tasks 用于 OpenSpec 闭环与 archive。
