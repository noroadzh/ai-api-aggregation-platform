package entity

type PriceItem struct {
	ModelAlias           string `json:"model_alias"`
	Currency             string `json:"currency"`
	PromptMicroPer1K     int64  `json:"prompt_micro_per_1k"`
	CompletionMicroPer1K int64  `json:"completion_micro_per_1k"`
}

type PriceBook struct {
	ID      string      `json:"id"`
	Version string      `json:"version"`
	Items   []PriceItem `json:"items"`
}
