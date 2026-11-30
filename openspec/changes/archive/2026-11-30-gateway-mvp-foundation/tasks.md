# Tasks

## 1. Module skeleton

- [x] 1.1 初始化 `server/go.mod`（module path 与设计一致）并删除占位 `.gitkeep` 中与实现冲突者
- [x] 1.2 创建 `internal/config`：加载 YAML（addr、keys、aliases、channels）
- [x] 1.3 提供 `configs/gateway.example.yaml` 示例（占位 Key，无真实密钥）

## 2. Authn

- [x] 2.1 实现 API Key 哈希存储与 Bearer 校验（`internal/authn`）
- [x] 2.2 单测：有效/无效 Key、日志不含明文

## 3. Routing

- [x] 3.1 实现模型别名 → 候选渠道、priority/weight 选择（`internal/router`）
- [x] 3.2 实现可重试失败 failover
- [x] 3.3 单测：未知模型、高优先级优先、failover

## 4. Adapters

- [x] 4.1 `internal/adapter` 统一请求/响应类型与 `ProviderAdapter` 接口
- [x] 4.2 OpenAI adapter + httptest stub 单测
- [x] 4.3 Anthropic adapter（非流式映射）+ stub 单测
- [x] 4.4 注册表按 `provider_type` 装配

## 5. Metering

- [x] 5.1 内存 `Meter` 记录 usage（`internal/meter`）
- [x] 5.2 Chat 成功路径写入 usage；单测校验 request_id 关联

## 6. Gateway HTTP

- [x] 6.1 `internal/gateway`：组装鉴权→路由→adapter→meter
- [x] 6.2 `POST /v1/chat/completions` 非流式 + OpenAI 流式最小实现
- [x] 6.3 `GET /v1/models`、`GET /healthz`
- [x] 6.4 错误映射：401/400/503/502
- [x] 6.5 `cmd/gateway` main 启动
- [x] 6.6 端到端 httptest 集成测试（内存配置 + stub 上游）

## 7. Verification

- [x] 7.1 `cd server && go test ./...` 全绿
- [x] 7.2 更新 `.cursor/plan` 对应 checkbox
