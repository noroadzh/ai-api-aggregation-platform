# Design: channel-secret-kms

Local KEK via SHA-256(passphrase) → AES-GCM. Ciphertext stored as bytea; YAML seeds encrypt on first boot if table empty.
