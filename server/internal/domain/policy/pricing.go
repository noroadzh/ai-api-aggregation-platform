package policy

import "github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"

// SellMicro computes sell amount in micro units from token counts and a price item.
func SellMicro(promptTokens, completionTokens int, item entity.PriceItem) int64 {
	p := int64(promptTokens) * item.PromptMicroPer1K / 1000
	c := int64(completionTokens) * item.CompletionMicroPer1K / 1000
	return p + c
}

// CostMicro computes upstream cost in micro units when cost fields are configured.
func CostMicro(promptTokens, completionTokens int, item entity.PriceItem) int64 {
	if item.CostPromptMicroPer1K == 0 && item.CostCompletionMicroPer1K == 0 {
		return 0
	}
	p := int64(promptTokens) * item.CostPromptMicroPer1K / 1000
	c := int64(completionTokens) * item.CostCompletionMicroPer1K / 1000
	return p + c
}

// FindPrice matches channel-scoped item first, then model-level (empty channel_id).
func FindPrice(book entity.PriceBook, model, channelID string) (entity.PriceItem, bool) {
	var modelLevel entity.PriceItem
	var hasModel bool
	for _, it := range book.Items {
		if it.ModelAlias != model {
			continue
		}
		if it.ChannelID != "" && it.ChannelID == channelID {
			return it, true
		}
		if it.ChannelID == "" {
			modelLevel = it
			hasModel = true
		}
	}
	if hasModel {
		return modelLevel, true
	}
	return entity.PriceItem{}, false
}

// MicroToDisplayMinor converts micro (1e-6) to display minor units (1e-2) with half-up.
// 1 display_minor = 10_000 micro.
func MicroToDisplayMinor(micro int64) int64 {
	if micro >= 0 {
		return (micro + 5000) / 10000
	}
	return -((-micro + 5000) / 10000)
}
