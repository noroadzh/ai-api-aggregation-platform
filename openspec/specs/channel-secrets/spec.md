# channel-secrets Specification

## Purpose
TBD - created by archiving change channel-secret-kms. Update Purpose after archive.

## Requirements

### Requirement: Encrypted channel secrets

When `postgres.dsn` and `secrets.kek` are configured, channel API keys SHALL be stored encrypted in `channel_secrets` and decrypted into memory at startup.

#### Scenario: Upsert with KEK

- **WHEN** an admin upserts a channel including api_key with KEK configured
- **THEN** a ciphertext row exists for that channel_id and list APIs still omit plaintext
