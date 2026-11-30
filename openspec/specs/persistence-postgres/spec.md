# persistence-postgres Specification

## Purpose
将请求级用量记录持久化到 PostgreSQL，使计量在进程重启后仍可查询。

## Requirements

### Requirement: Persist usage when Postgres configured

当配置了 Postgres DSN 时，系统 MUST 将 Chat 产生的 usage 写入 PostgreSQL；`GET` 控制面用量 MUST 能读到已持久化记录。

#### Scenario: Emit then list from postgres

- **WHEN** Postgres 已配置且一次 Chat 成功写入 usage
- **THEN** 按 tenant 列出用量时包含该 `request_id`

### Requirement: Memory fallback without DSN

未配置 DSN 时，系统 SHALL 继续使用内存 UsageMeter，进程可正常启动。

#### Scenario: Boot without postgres

- **WHEN** 配置省略 postgres.dsn
- **THEN** Gateway 启动成功且用量仍可在进程内查询
