package policy

import "github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"

// SellMicro computes sell amount in micro units from token counts and a price item.
func SellMicro(promptTokens, completionTokens int, item entity.PriceItem) int64 {
	p := int64(promptTokens) * item.PromptMicroPer1K / 1000
	c := int64(completionTokens) * item.CompletionMicroPer1K / 1000
	return p + c
}

func FindPrice(book entity.PriceBook, model string) (entity.PriceItem, bool) {
	for _, it := range book.Items {
		if it.ModelAlias == model {
			return it, true
		}
	}
	return entity.PriceItem{}, false
}
