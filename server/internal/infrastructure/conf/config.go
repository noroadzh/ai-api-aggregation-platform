package conf

import (
	"fmt"
	"os"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"gopkg.in/yaml.v3"
)

type File struct {
	ListenAddr   string        `yaml:"listen_addr"`
	Deployment   Deployment    `yaml:"deployment"`
	Postgres     Postgres      `yaml:"postgres"`
	Redis        Redis         `yaml:"redis"`
	RateLimit    RateLimit     `yaml:"rate_limit"`
	APIKeys      []APIKeyPlain `yaml:"api_keys"`
	ModelAliases []ModelAlias  `yaml:"model_aliases"`
	Channels     []Channel     `yaml:"channels"`
	ConsoleUsers []ConsoleUser `yaml:"console_users"`
}

type Deployment struct {
	Mode string `yaml:"mode"` // saas | private
}

type Postgres struct {
	DSN string `yaml:"dsn"`
}

type Redis struct {
	Addr string `yaml:"addr"`
}

type RateLimit struct {
	RPM int `yaml:"rpm"`
}

type ConsoleUser struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Role     string `yaml:"role"` // operator | tenant
	TenantID string `yaml:"tenant_id"`
}

type APIKeyPlain struct {
	ID       string `yaml:"id"`
	TenantID string `yaml:"tenant_id"`
	Key      string `yaml:"key"`
	Prefix   string `yaml:"prefix"`
}

type ModelAlias struct {
	Alias    string   `yaml:"alias"`
	Channels []string `yaml:"channels"`
}

type Channel struct {
	ID       string `yaml:"id"`
	Provider string `yaml:"provider"`
	BaseURL  string `yaml:"base_url"`
	APIKey   string `yaml:"api_key"`
	Weight   int    `yaml:"weight"`
	Priority int    `yaml:"priority"`
	Enabled  bool   `yaml:"enabled"`
}

func Load(path string) (*File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var f File
	if err := yaml.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if f.ListenAddr == "" {
		f.ListenAddr = ":8080"
	}
	if f.Deployment.Mode == "" {
		f.Deployment.Mode = "private"
	}
	if f.RateLimit.RPM <= 0 {
		f.RateLimit.RPM = 120
	}
	for i := range f.Channels {
		if f.Channels[i].Weight <= 0 {
			f.Channels[i].Weight = 1
		}
	}
	return &f, nil
}

func (f *File) DomainChannels() []entity.Channel {
	out := make([]entity.Channel, 0, len(f.Channels))
	for _, c := range f.Channels {
		out = append(out, entity.Channel{
			ID: c.ID, Provider: c.Provider, BaseURL: c.BaseURL, APIKey: c.APIKey,
			Weight: c.Weight, Priority: c.Priority, Enabled: c.Enabled,
		})
	}
	return out
}

func (f *File) DomainAliases() []entity.ModelAlias {
	out := make([]entity.ModelAlias, 0, len(f.ModelAliases))
	for _, a := range f.ModelAliases {
		out = append(out, entity.ModelAlias{Alias: a.Alias, Channels: append([]string(nil), a.Channels...)})
	}
	return out
}
