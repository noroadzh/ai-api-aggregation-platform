# Spec: api-key-persistence

## ADDED Requirements

### Requirement: Optional API key persistence

When `postgres.dsn` is set, newly created tenant API keys SHALL be persisted as hashes in PostgreSQL and remain valid after restart.

#### Scenario: Create key with DSN

- **WHEN** a tenant creates a key while Postgres is configured
- **THEN** the plaintext is returned once and the hash is stored for subsequent authentication
