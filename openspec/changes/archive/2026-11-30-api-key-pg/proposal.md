# Proposal: api-key-pg

## Why
API keys must survive restarts when Postgres is enabled.

## What Changes
authn AttachDB + PersistKey; control CreateKey write-through.

## Non-goals
Key rotation UI, multi-KEK.
