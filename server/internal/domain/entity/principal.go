package entity

import "time"

type Principal struct {
	KeyID         string
	TenantID      string
	Prefix        string
	ProjectID     string
	AllowedModels []string
	AllowedIPs    []string
	ExpiresAt     time.Time
}
