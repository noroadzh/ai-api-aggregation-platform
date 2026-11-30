package entity

type UsageRecord struct {
	RequestID        string
	TenantID         string
	ProjectID        string
	KeyID            string
	ModelAlias       string
	ChannelID        string
	PromptTokens     int
	CompletionTokens int
	Status           string
	UsageSource      string
	SellMicro        int64
	CostMicro        int64
	Currency         string
	FxRateID         string // set when sell currency converted via platform FX table
	CreatedAt        string // RFC3339; used for billing period filter (B-06)
	LatencyMs        int    // gateway-observed request latency (B-01)
}
