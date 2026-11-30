package port

// RateLimiter enforces per-key RPM and TPM fixed windows.
type RateLimiter interface {
	Allow(keyID string) bool
	// ReserveTPM admits estimated tokens into the window; false means over budget (nothing reserved).
	ReserveTPM(keyID string, tokens int) bool
	// AddTPM records additional tokens when actual usage exceeds the earlier estimate.
	AddTPM(keyID string, tokens int)
}
