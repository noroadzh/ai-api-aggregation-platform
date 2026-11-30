# Proposal: auth-oidc-email

## Why
Enterprise tenants need email verification and OIDC SSO entry.

## What Changes
Optional email verification gate; OIDC authorize redirect + callback exchange (with local bypass for tests).

## Non-goals
Full SCIM, multi-IdP federation UI.
