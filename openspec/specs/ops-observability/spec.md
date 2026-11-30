# ops-observability Specification

## Purpose
TBD - created by archiving change ops-observability. Update Purpose after archive.

## Requirements

### Requirement: Audit trail for control actions

The system SHALL record audit entries for console login and mutating control-plane actions, and SHALL allow operators to list recent entries.

#### Scenario: Key create is audited

- **WHEN** a tenant creates an API key
- **THEN** an audit entry with action `key.create` is stored without the key plaintext

#### Scenario: Operator lists audits

- **WHEN** an operator calls `GET /api/admin/audit-logs`
- **THEN** a JSON list of recent audit entries is returned

### Requirement: Alert webhook

When `alerts.webhook_url` is configured, the system SHALL POST a JSON alert payload for quota exhaustion, rate-limit rejection, and channel disable events without failing the original request if delivery fails.

#### Scenario: Insufficient quota notifies

- **WHEN** a chat request is rejected for insufficient quota and a webhook URL is set
- **THEN** the gateway attempts to POST an alert with type `insufficient_quota`

### Requirement: Usage reconciliation export

Authenticated operators and tenants SHALL be able to download usage as CSV for reconciliation.

#### Scenario: Tenant export is scoped

- **WHEN** a tenant downloads `/api/tenant/exports/usage.csv`
- **THEN** only that tenant's usage rows are included
