package entity

type Channel struct {
	ID       string
	Provider string
	BaseURL  string
	APIKey     string   // single key (legacy)
	APIKeys    []string // optional multi-key pool; preferred when non-empty
	KeyWeights []int    // optional weights aligned with APIKeys; empty => equal RR
	Weight     int
	Priority   int
	Enabled    bool
	Group      string // official | relay | backup (U-03)
	// Capabilities are free-form tags (chat, embeddings, images, …) for console filter (U-01).
	Capabilities []string
	// Optional cost hints for scoring / settlement (micro per 1K tokens).
	CostPromptMicroPer1K     int64
	CostCompletionMicroPer1K int64
}

// GroupRank orders channels within the same priority: official < relay < backup < other.
func GroupRank(group string) int {
	switch group {
	case "official":
		return 0
	case "relay":
		return 1
	case "backup":
		return 2
	default:
		return 3
	}
}

// CredentialKey picks an upstream key. idx is a rotation counter (e.g. request attempt).
// When KeyWeights aligns with APIKeys, selection is weighted by cumulative weights mod total.
func (c Channel) CredentialKey(idx int) string {
	if len(c.APIKeys) > 0 {
		if idx < 0 {
			idx = 0
		}
		if len(c.KeyWeights) == len(c.APIKeys) {
			total := 0
			for _, w := range c.KeyWeights {
				if w > 0 {
					total += w
				}
			}
			if total > 0 {
				n := idx % total
				acc := 0
				for i, w := range c.KeyWeights {
					if w <= 0 {
						continue
					}
					acc += w
					if n < acc {
						return c.APIKeys[i]
					}
				}
			}
		}
		return c.APIKeys[idx%len(c.APIKeys)]
	}
	return c.APIKey
}

type ModelAlias struct {
	Alias    string
	Channels []string
}
