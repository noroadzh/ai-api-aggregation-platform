package openai

// Compatible is a generic OpenAI-compatible upstream (中转站). Same wire protocol as OpenAI.
type Compatible struct{ *Client }

func NewCompat(c *Client) *Compatible {
	if c == nil {
		c = New(nil)
	}
	return &Compatible{Client: c}
}

func (c *Compatible) Type() string { return "openai_compatible" }
