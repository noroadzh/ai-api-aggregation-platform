# Design: invoice-ledger-pg

UpsertInvoice persists to `invoices`; load replaces memory seed when rows exist.
