package entity

type UsageRecord struct {
	RequestID        string
	TenantID         string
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
}
