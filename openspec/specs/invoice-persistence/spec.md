# invoice-persistence Specification

## Purpose
TBD - created by archiving change invoice-ledger-pg. Update Purpose after archive.

## Requirements

### Requirement: Optional invoice persistence

When Postgres is configured, rebuilt invoices SHALL be stored in the `invoices` table and reloaded on gateway start.

#### Scenario: Rebuild persists

- **WHEN** a tenant rebuilds an invoice with DSN configured
- **THEN** the invoice row is upserted and available after restart
