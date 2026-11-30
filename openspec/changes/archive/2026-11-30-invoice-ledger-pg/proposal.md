# Proposal: invoice-ledger-pg

## Why
Invoices should survive restarts when Postgres is enabled.

## What Changes
controlstore invoice write-through and load on AttachPersistence.

## Non-goals
Payment collection, tax.
