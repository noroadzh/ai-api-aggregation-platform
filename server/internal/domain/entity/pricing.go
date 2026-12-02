package entity

type PriceItem struct {
	ModelAlias               string `json:"model_alias"`
	ChannelID                string `json:"channel_id,omitempty"` // empty = model-level default
	Currency                 string `json:"currency"`
	PromptMicroPer1K         int64  `json:"prompt_micro_per_1k"`
	CompletionMicroPer1K     int64  `json:"completion_micro_per_1k"`
	CostPromptMicroPer1K     int64  `json:"cost_prompt_micro_per_1k,omitempty"`
	CostCompletionMicroPer1K int64  `json:"cost_completion_micro_per_1k,omitempty"`
}

type PriceBook struct {
	ID      string      `json:"id"`
	Version string      `json:"version"`
	Items   []PriceItem `json:"items"`
}
