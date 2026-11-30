package entity

import "time"

type ConsoleRole string

const (
	RoleAdmin ConsoleRole = "admin"
	RoleUser  ConsoleRole = "user"
	// Legacy aliases kept for older configs/tests during transition.
	RoleOperator ConsoleRole = RoleAdmin
	RoleTenant   ConsoleRole = RoleUser
)

type ConsoleUser struct {
	Username string
	Password string
	Role     ConsoleRole
	TenantID string
}

type Session struct {
	Token     string
	Role      ConsoleRole
	TenantID  string
	Username  string
	ExpiresAt time.Time
}

type ChannelView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Provider string `json:"provider"`
	BaseURL  string `json:"base_url"`
	Weight   int    `json:"weight"`
	Priority int    `json:"priority"`
	Enabled  bool   `json:"enabled"`
}

type ModelAliasView struct {
	ID          string   `json:"id"`
	Alias       string   `json:"alias"`
	ChannelIDs  []string `json:"channel_ids"`
	Description string   `json:"description"`
}

type APIKeyView struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	Name      string `json:"name"`
	Prefix    string `json:"prefix"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

type Invoice struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenant_id"`
	Period      string `json:"period"`
	Currency    string `json:"currency"`
	AmountMicro int64  `json:"amount_micro"`
	Status      string `json:"status"`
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
}
