# metrics Specification

## Purpose
TBD - created by archiving change observability-metrics. Update Purpose after archive.

## Requirements

### Requirement: Prometheus metrics endpoint

The gateway SHALL expose `GET /metrics` in Prometheus text format including chat request and channel failure counters.

#### Scenario: Scrape metrics

- **WHEN** a client calls `GET /metrics`
- **THEN** the response is 200 and includes Prometheus metric families
