package entity

type Channel struct {
	ID       string
	Provider string
	BaseURL  string
	APIKey   string
	Weight   int
	Priority int
	Enabled  bool
}

type ModelAlias struct {
	Alias    string
	Channels []string
}
