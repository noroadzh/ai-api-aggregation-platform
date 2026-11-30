# Design: auth-oidc-email

`require_email_verify` marks new users pending until `/api/auth/verify`. OIDC start builds authorize URL; callback exchanges code via oauth2 or `allow_dev_bypass`.
