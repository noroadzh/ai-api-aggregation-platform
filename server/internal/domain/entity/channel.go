package entity

type Channel struct {
	ID       string
	Provider string
	BaseURL  string
	APIKey   string   // single key (legacy)
	APIKeys  []string // optional multi-key pool; preferred when non-empty
	Weight   int
	Priority int
	Enabled  bool
	Group    string // official | relay | backup (U-03)
	// Optional cost hints for scoring / settlement (micro per 1K tokens).
	CostPromptMicroPer1K     int64
	CostCompletionMicroPer1K int64
}

// CredentialKey picks an upstream key. idx is a rotation counter (e.g. request attempt).
func (c Channel) CredentialKey(idx int) string {
	if len(c.APIKeys) > 0 {
		if idx < 0 {
			idx = 0
		}
		return c.APIKeys[idx%len(c.APIKeys)]
	}
	return c.APIKey
}

type ModelAlias struct {
	Alias    string
	Channels []string
}
