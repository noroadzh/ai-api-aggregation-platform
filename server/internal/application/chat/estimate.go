package chat

import "github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"

const defaultCompletionEstimate = 1024

// EstimateTokens returns a coarse pre-flight token estimate for TPM admission.
func EstimateTokens(req entity.ChatRequest) int {
	prompt := 0
	for _, m := range req.Messages {
		prompt += (len(m.Content) + 3) / 4
	}
	if prompt < 1 {
		prompt = 1
	}
	return prompt + defaultCompletionEstimate
}
