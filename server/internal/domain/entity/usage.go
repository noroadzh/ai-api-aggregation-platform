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
	Currency         string
}
