# persistence-redis-ratelimit Specification

## Purpose
在 Redis 上实现按 API Key 的固定窗口 RPM 限流，降低多实例下内存限流不一致。

## Requirements

### Requirement: Redis RPM when configured

配置 Redis 地址时，系统 SHALL 使用 Redis 计数器执行 RPM 限流；超限 MUST 返回 HTTP 429 与 `rate_limit_exceeded`。

#### Scenario: Over limit rejected

- **WHEN** 同一 Key 在窗口内超过配置 RPM
- **THEN** 后续 Chat 请求返回 429 / `rate_limit_exceeded`

### Requirement: Memory fallback without Redis

未配置 Redis 时，系统 SHALL 使用进程内 RPM 限流。

#### Scenario: Boot without redis

- **WHEN** 省略 redis.addr
- **THEN** 仍使用内存限流且 Gateway 可启动
