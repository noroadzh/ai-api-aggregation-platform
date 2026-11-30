# Proposal: alert-rules-engine

## Why
Webhook events alone miss consecutive upstream failures.

## What Changes
In-process consecutive failure counter; notify alerter at threshold.

## Non-goals
Error-rate sliding windows, multi-tenant routing of alerts.
