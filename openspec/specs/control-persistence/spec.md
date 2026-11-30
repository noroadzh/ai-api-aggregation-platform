# control-persistence Specification

## Purpose
TBD - created by archiving change control-plane-postgres. Update Purpose after archive.

## Requirements

### Requirement: Optional Postgres user store

When `postgres.dsn` is configured, console users SHALL be stored in PostgreSQL and survive process restarts.

#### Scenario: Register persists

- **WHEN** a user registers with Postgres enabled and the gateway restarts
- **THEN** the same username can still log in
