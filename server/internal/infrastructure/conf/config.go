package conf

import (
	"fmt"
	"os"
	"strings"
	"time"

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
	Users        []SeedUser    `yaml:"users"`
	Auth         Auth          `yaml:"auth"`
	PriceBook    PriceBook     `yaml:"price_book"`
	FXRates      []FXRate      `yaml:"fx_rates"`
	Tenants      []Tenant      `yaml:"tenants"`
	Alerts        Alerts        `yaml:"alerts"`
	Secrets       Secrets       `yaml:"secrets"`
	Logging       Logging       `yaml:"logging"`
	License       License       `yaml:"license"`
	ContentSafety ContentSafety `yaml:"content_safety"`
	Routing       Routing       `yaml:"routing"`
	Cache         CacheConf     `yaml:"cache"`
	TLS           TLSConf       `yaml:"tls"`
}

type TLSConf struct {
	CertFile     string `yaml:"cert_file"`      // PEM path for expiry watch (S-07)
	CertWarnDays int    `yaml:"cert_warn_days"` // default 30
}

type Logging struct {
	Access             bool   `yaml:"access"`               // structured access log
	RedactMessages     bool   `yaml:"redact_messages"`      // never log raw chat content
	MaxMessageChars    int    `yaml:"max_message_chars"`    // 0 = omit body entirely when redacting
	BodyRetentionTTL   string `yaml:"body_retention_ttl"`   // e.g. "1h"; empty/0 = disabled
}

type FXRate struct {
	ID            string `yaml:"id"`
	Source        string `yaml:"source"`
	Target        string `yaml:"target"`
	RateE6        int64  `yaml:"rate_e6"` // 1 source = rate_e6/1e6 target
	EffectiveFrom string `yaml:"effective_from"` // RFC3339
	EffectiveTo   string `yaml:"effective_to"`
}

type Auth struct {
	AllowRegister      bool  `yaml:"allow_register"`
	RegisterBonusMicro int64 `yaml:"register_bonus_micro"`
	RequireEmailVerify bool  `yaml:"require_email_verify"`
	// ExposeVerifyToken returns verify_token in register JSON (local only). Prefer email delivery in prod.
	ExposeVerifyToken bool `yaml:"expose_verify_token"`
	// KeyRotateGraceHours: old key remains valid after rotate (default 24).
	KeyRotateGraceHours int  `yaml:"key_rotate_grace_hours"`
	OIDC                OIDC `yaml:"oidc"`
}

type Deployment struct {
	Mode string `yaml:"mode"` // saas | private
	// RequirePersist: when true (production), Postgres DSN and Redis addr are mandatory.
	RequirePersist bool `yaml:"require_persist"`
}

type OIDC struct {
	Issuer         string `yaml:"issuer"`
	ClientID       string `yaml:"client_id"`
	ClientSecret   string `yaml:"client_secret"`
	RedirectURL    string `yaml:"redirect_url"`
	AllowDevBypass bool   `yaml:"allow_dev_bypass"` // local only: code=dev&email=
}

type Secrets struct {
	KEK string `yaml:"kek"` // 32-byte hex or passphrase for channel secret encryption
}

type SeedUser struct {
	Username     string `yaml:"username"`
	Password     string `yaml:"password"`
	DisplayName  string `yaml:"display_name"`
	Role         string `yaml:"role"` // admin | user (operator|tenant accepted)
	TenantID     string `yaml:"tenant_id"`
	ProjectID    string `yaml:"project_id"` // F-04 sub-account
	BalanceMicro int64  `yaml:"balance_micro"`
	Currency     string `yaml:"currency"`
}

type Alerts struct {
	WebhookURL       string `yaml:"webhook_url"`
	BalanceWarnMicro int64  `yaml:"balance_warn_micro"` // warn when balance drops below after debit
	CircuitFailures  int    `yaml:"circuit_failures"`   // consecutive fails before open (default 3)
	CircuitCooldownS int    `yaml:"circuit_cooldown_s"` // seconds open (default 60)
}

type PriceBook struct {
	ID      string      `yaml:"id"`
	Version string      `yaml:"version"`
	Items   []PriceItem `yaml:"items"`
}

type PriceItem struct {
	Model                    string `yaml:"model"`
	Currency                 string `yaml:"currency"`
	PromptMicroPer1K         int64  `yaml:"prompt_micro_per_1k"`
	CompletionMicroPer1K     int64  `yaml:"completion_micro_per_1k"`
	CostPromptMicroPer1K     int64  `yaml:"cost_prompt_micro_per_1k"`
	CostCompletionMicroPer1K int64  `yaml:"cost_completion_micro_per_1k"`
}

type Postgres struct {
	DSN string `yaml:"dsn"`
}

type CacheConf struct {
	TTLSeconds int `yaml:"ttl_seconds"` // E-02 non-stream response cache; 0=off
}

type Redis struct {
	Addr string `yaml:"addr"`
}

type RateLimit struct {
	RPM             int `yaml:"rpm"`
	TPM             int `yaml:"tpm"`
	Concurrency     int `yaml:"concurrency"`       // max in-flight per key (R-06)
	QueueTimeoutMs  int `yaml:"queue_timeout_ms"`  // R-07 wait when concurrency full; 0=reject
	QueueSize       int `yaml:"queue_size"`        // max waiters per key
	TenantRPM       int `yaml:"tenant_rpm"`        // 0 = disabled
	TenantTPM       int `yaml:"tenant_tpm"`        // 0 = disabled
	TenantModelRPM  int `yaml:"tenant_model_rpm"`  // 0 = disabled
	TenantModelTPM  int `yaml:"tenant_model_tpm"`  // 0 = disabled
}

type Tenant struct {
	ID              string `yaml:"id"`
	BalanceMicro    int64  `yaml:"balance_micro"`
	Currency        string `yaml:"currency"`
	MaxRequests     int64  `yaml:"max_requests"`      // 0 = unlimited (B-03)
	MaxTokens       int64  `yaml:"max_tokens"`        // 0 = unlimited
	RequestsUsed    int64  `yaml:"-"`                 // runtime; not from yaml seed long-term
	TokensUsed      int64  `yaml:"-"`
}

type License struct {
	Mode            string `yaml:"mode"` // instance | node | volume
	InstanceID      string `yaml:"instance_id"`
	MaxNodes        int    `yaml:"max_nodes"`
	VolumeTokenYear int64  `yaml:"volume_token_year"`
	ExpiresAt       string `yaml:"expires_at"` // RFC3339
}

type ContentSafety struct {
	Enabled    bool   `yaml:"enabled"`
	WebhookURL string `yaml:"webhook_url"`
}

type Routing struct {
	Strategy     string `yaml:"strategy"`      // weight | cost | stability | hybrid
	FallbackModel string `yaml:"fallback_model"` // R-07 overload degrade
}

type ConsoleUser struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Role     string `yaml:"role"` // admin|user (legacy operator|tenant)
	TenantID string `yaml:"tenant_id"`
}

type APIKeyPlain struct {
	ID            string   `yaml:"id"`
	TenantID      string   `yaml:"tenant_id"`
	Key           string   `yaml:"key"`
	Prefix        string   `yaml:"prefix"`
	ProjectID     string   `yaml:"project_id"`
	AllowedModels []string `yaml:"allowed_models"`
	AllowedIPs    []string `yaml:"allowed_ips"`
	ExpiresAt     string   `yaml:"expires_at"` // RFC3339
}

type ModelAlias struct {
	Alias    string   `yaml:"alias"`
	Channels []string `yaml:"channels"`
}

type Channel struct {
	ID                       string   `yaml:"id"`
	Provider                 string   `yaml:"provider"`
	BaseURL                  string   `yaml:"base_url"`
	APIKey                   string   `yaml:"api_key"`
	APIKeys                  []string `yaml:"api_keys"`
	KeyWeights               []int    `yaml:"key_weights"`
	Weight                   int      `yaml:"weight"`
	Priority                 int      `yaml:"priority"`
	Enabled                  bool     `yaml:"enabled"`
	Group                    string   `yaml:"group"`
	Capabilities             []string `yaml:"capabilities"`
	CostPromptMicroPer1K     int64    `yaml:"cost_prompt_micro_per_1k"`
	CostCompletionMicroPer1K int64    `yaml:"cost_completion_micro_per_1k"`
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
	if f.RateLimit.TPM <= 0 {
		f.RateLimit.TPM = 200_000
	}
	for i := range f.Tenants {
		if f.Tenants[i].Currency == "" {
			f.Tenants[i].Currency = "USD"
		}
	}
	if f.PriceBook.ID == "" {
		f.PriceBook.ID = "pb_default"
	}
	if f.PriceBook.Version == "" {
		f.PriceBook.Version = "v1"
	}
	if len(f.PriceBook.Items) == 0 {
		f.PriceBook.Items = []PriceItem{
			{Model: "gpt-demo", Currency: "USD", PromptMicroPer1K: 500, CompletionMicroPer1K: 1500},
			{Model: "claude-demo", Currency: "USD", PromptMicroPer1K: 800, CompletionMicroPer1K: 2400},
			{Model: "multi-demo", Currency: "USD", PromptMicroPer1K: 500, CompletionMicroPer1K: 1500},
		}
	}
	for i := range f.PriceBook.Items {
		if f.PriceBook.Items[i].Currency == "" {
			f.PriceBook.Items[i].Currency = "USD"
		}
	}
	for i := range f.Channels {
		if f.Channels[i].Weight <= 0 {
			f.Channels[i].Weight = 1
		}
	}
	f.ApplyEnv()
	return &f, nil
}

// ApplyEnv overlays operational secrets from environment (12-factor).
// AIGW_POSTGRES_DSN, AIGW_REDIS_ADDR, AIGW_SECRETS_KEK,
// AIGW_OIDC_ALLOW_DEV_BYPASS=0|1, AIGW_EXPOSE_VERIFY_TOKEN=0|1
func (f *File) ApplyEnv() {
	if v := os.Getenv("AIGW_POSTGRES_DSN"); v != "" {
		f.Postgres.DSN = v
	}
	if v := os.Getenv("AIGW_REDIS_ADDR"); v != "" {
		f.Redis.Addr = v
	}
	if v := os.Getenv("AIGW_SECRETS_KEK"); v != "" {
		f.Secrets.KEK = v
	}
	switch strings.ToLower(os.Getenv("AIGW_OIDC_ALLOW_DEV_BYPASS")) {
	case "1", "true", "yes":
		f.Auth.OIDC.AllowDevBypass = true
	case "0", "false", "no":
		f.Auth.OIDC.AllowDevBypass = false
	}
	switch strings.ToLower(os.Getenv("AIGW_EXPOSE_VERIFY_TOKEN")) {
	case "1", "true", "yes":
		f.Auth.ExposeVerifyToken = true
	case "0", "false", "no":
		f.Auth.ExposeVerifyToken = false
	}
	switch strings.ToLower(os.Getenv("AIGW_REQUIRE_PERSIST")) {
	case "1", "true", "yes":
		f.Deployment.RequirePersist = true
	case "0", "false", "no":
		f.Deployment.RequirePersist = false
	}
}

func (f *File) DomainChannels() []entity.Channel {
	out := make([]entity.Channel, 0, len(f.Channels))
	for _, c := range f.Channels {
		keys := append([]string(nil), c.APIKeys...)
		kw := append([]int(nil), c.KeyWeights...)
		out = append(out, entity.Channel{
			ID: c.ID, Provider: c.Provider, BaseURL: c.BaseURL, APIKey: c.APIKey, APIKeys: keys, KeyWeights: kw,
			Weight: c.Weight, Priority: c.Priority, Enabled: c.Enabled, Group: c.Group,
			Capabilities: append([]string(nil), c.Capabilities...),
			CostPromptMicroPer1K: c.CostPromptMicroPer1K, CostCompletionMicroPer1K: c.CostCompletionMicroPer1K,
		})
	}
	return out
}

func (f *File) DomainFXRates() []entity.FXRate {
	out := make([]entity.FXRate, 0, len(f.FXRates))
	for _, r := range f.FXRates {
		fr := entity.FXRate{
			ID: r.ID, Source: r.Source, Target: r.Target, RateE6: r.RateE6,
		}
		if r.EffectiveFrom != "" {
			if t, err := time.Parse(time.RFC3339, r.EffectiveFrom); err == nil {
				fr.EffectiveFrom = t
			}
		}
		if r.EffectiveTo != "" {
			if t, err := time.Parse(time.RFC3339, r.EffectiveTo); err == nil {
				fr.EffectiveTo = t
			}
		}
		out = append(out, fr)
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

func (f *File) DomainPriceBook() entity.PriceBook {
	id, ver := f.PriceBook.ID, f.PriceBook.Version
	src := f.PriceBook.Items
	if id == "" {
		id = "pb_default"
	}
	if ver == "" {
		ver = "v1"
	}
	if len(src) == 0 {
		src = []PriceItem{
			{Model: "gpt-demo", Currency: "USD", PromptMicroPer1K: 500, CompletionMicroPer1K: 1500},
			{Model: "claude-demo", Currency: "USD", PromptMicroPer1K: 800, CompletionMicroPer1K: 2400},
			{Model: "multi-demo", Currency: "USD", PromptMicroPer1K: 500, CompletionMicroPer1K: 1500},
		}
	}
	items := make([]entity.PriceItem, 0, len(src))
	for _, it := range src {
		cur := it.Currency
		if cur == "" {
			cur = "USD"
		}
		items = append(items, entity.PriceItem{
			ModelAlias: it.Model, Currency: cur,
			PromptMicroPer1K: it.PromptMicroPer1K, CompletionMicroPer1K: it.CompletionMicroPer1K,
			CostPromptMicroPer1K: it.CostPromptMicroPer1K, CostCompletionMicroPer1K: it.CostCompletionMicroPer1K,
		})
	}
	return entity.PriceBook{ID: id, Version: ver, Items: items}
}
