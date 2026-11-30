# Proposal: channel-secret-kms

## Why
Upstream API keys must not remain only in YAML/memory for commercial installs.

## What Changes
AES-GCM box with `secrets.kek`; write `channel_secrets` when DSN+KEK set.

## Non-goals
Cloud KMS, key rotation ceremonies.
