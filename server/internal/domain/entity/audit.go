package entity

type AuditEntry struct {
	ID            string `json:"id"`
	Actor         string `json:"actor"`
	Action        string `json:"action"`
	Target        string `json:"target"`
	PayloadDigest string `json:"payload_digest,omitempty"`
	CreatedAt     string `json:"created_at"`
}

type AlertEvent struct {
	Type     string         `json:"type"`
	Severity string         `json:"severity"`
	Message  string         `json:"message"`
	TenantID string         `json:"tenant_id,omitempty"`
	KeyID    string         `json:"key_id,omitempty"`
	Target   string         `json:"target,omitempty"`
	Meta     map[string]any `json:"meta,omitempty"`
}
