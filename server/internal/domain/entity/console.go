package entity

import "time"

type ConsoleRole string

const (
	RoleAdmin    ConsoleRole = "admin"
	RoleOperator ConsoleRole = "operator"
	RoleReadonly ConsoleRole = "readonly"
	RoleUser     ConsoleRole = "user"
	// Legacy alias.
	RoleTenant ConsoleRole = RoleUser
)

type ConsoleUser struct {
	Username string
	Password string
	Role     ConsoleRole
	TenantID string
}

type Session struct {
	Token        string
	Role         ConsoleRole
	TenantID     string
	Username     string
	ProjectID    string // F-04: project-scoped sub-account when set
	DepartmentID string // F-04: department-scoped when set
	ExpiresAt    time.Time
}

type ChannelView struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Provider     string   `json:"provider"`
	BaseURL      string   `json:"base_url"`
	Weight       int      `json:"weight"`
	Priority     int      `json:"priority"`
	Enabled      bool     `json:"enabled"`
	Group        string   `json:"group,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
}

type ModelAliasView struct {
	ID          string   `json:"id"`
	Alias       string   `json:"alias"`
	ChannelIDs  []string `json:"channel_ids"`
	Description string   `json:"description"`
}

type APIKeyView struct {
	ID              string   `json:"id"`
	TenantID        string   `json:"tenant_id"`
	ProjectID       string   `json:"project_id,omitempty"`
	Name            string   `json:"name"`
	Prefix          string   `json:"prefix"`
	Status          string   `json:"status"` // active | disabled | revoked
	CreatedAt       string   `json:"created_at"`
	MaxRequests     int64    `json:"max_requests"`
	MaxTokens       int64    `json:"max_tokens"`
	MaxAmountMicro  int64    `json:"max_amount_micro"`
	AllowedModels   []string `json:"allowed_models,omitempty"`
	AllowedIPs      []string `json:"allowed_ips,omitempty"`
	ExpiresAt       string   `json:"expires_at,omitempty"` // RFC3339
	UsedRequests    int64    `json:"used_requests"`
	UsedTokens      int64    `json:"used_tokens"`
	UsedAmountMicro int64    `json:"used_amount_micro"`
	LastUsedAt      string   `json:"last_used_at,omitempty"`
}

// APIKeyWrite is create/update payload for key governance (NewAPI-like controls).
type APIKeyWrite struct {
	Name           string   `json:"name"`
	ProjectID      string   `json:"project_id"`
	MaxRequests    int64    `json:"max_requests"`
	MaxTokens      int64    `json:"max_tokens"`
	MaxAmountMicro int64    `json:"max_amount_micro"`
	AllowedModels  []string `json:"allowed_models"`
	AllowedIPs     []string `json:"allowed_ips"`
	ExpiresAt      string   `json:"expires_at"`
	Status         string   `json:"status"` // active | disabled (update only)
}

// Department groups projects/users within a tenant (F-04).
type Department struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenant_id"`
	Name        string `json:"name"`
	MaxRequests int64  `json:"max_requests"`
	MaxTokens   int64  `json:"max_tokens"`
	CreatedAt   string `json:"created_at"`
}

// Project is a tenant-scoped cost/quota unit (F-04 / X-03).
type Project struct {
	ID           string `json:"id"`
	TenantID     string `json:"tenant_id"`
	DepartmentID string `json:"department_id,omitempty"`
	Name         string `json:"name"`
	MaxRequests  int64  `json:"max_requests"`
	MaxTokens    int64  `json:"max_tokens"`
	CreatedAt    string `json:"created_at"`
}

type Invoice struct {
	ID                 string `json:"id"`
	TenantID           string `json:"tenant_id"`
	Period             string `json:"period"`
	Currency           string `json:"currency"`
	AmountMicro        int64  `json:"amount_micro"`
	AmountDisplayMinor int64  `json:"amount_display_minor"` // fen/cent; half-up from micro
	Status             string `json:"status"`
}

type UsageSummaryView struct {
	RequestCount     int    `json:"request_count"`
	PromptTokens     int    `json:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens"`
	Currency         string `json:"currency"`
	AmountMicro      int64  `json:"amount_micro"`
	Rows             []UsageRowView `json:"rows"`
}

type UsageRowView struct {
	RequestID        string `json:"request_id"`
	ModelAlias       string `json:"model_alias"`
	ChannelID        string `json:"channel_id"`
	PromptTokens     int    `json:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens"`
	Status           string `json:"status"`
	CreatedAt        string `json:"created_at,omitempty"`
	LatencyMs        int    `json:"latency_ms,omitempty"`
}
