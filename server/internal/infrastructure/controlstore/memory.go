package controlstore

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
)

type Memory struct {
	mu         sync.RWMutex
	mode       string
	users      []entity.ConsoleUser
	sessions   map[string]entity.Session
	channels   []entity.Channel
	names      map[string]string
	aliases    []entity.ModelAlias
	aliasMeta  map[string]string
	keys       []entity.APIKeyView
	invoices   []entity.Invoice
	keysAuth   *authn.Store
	onChange   func()
}

func NewMemory(cfg *conf.File, keysAuth *authn.Store, onChange func()) *Memory {
	m := &Memory{
		mode:      cfg.Deployment.Mode,
		sessions:  make(map[string]entity.Session),
		names:     make(map[string]string),
		aliasMeta: make(map[string]string),
		keysAuth:  keysAuth,
		onChange:  onChange,
	}
	for _, u := range cfg.ConsoleUsers {
		role := entity.ConsoleRole(u.Role)
		if role != entity.RoleOperator && role != entity.RoleTenant {
			continue
		}
		m.users = append(m.users, entity.ConsoleUser{
			Username: u.Username, Password: u.Password, Role: role, TenantID: u.TenantID,
		})
	}
	if len(m.users) == 0 {
		m.users = []entity.ConsoleUser{
			{Username: "admin", Password: "admin-demo", Role: entity.RoleOperator, TenantID: "platform"},
			{Username: "tenant", Password: "tenant-demo", Role: entity.RoleTenant, TenantID: "tenant_default"},
		}
	}
	m.channels = cfg.DomainChannels()
	for _, c := range m.channels {
		m.names[c.ID] = c.ID
	}
	m.aliases = cfg.DomainAliases()
	for _, a := range m.aliases {
		m.aliasMeta[a.Alias] = ""
	}
	for _, k := range cfg.APIKeys {
		prefix := k.Prefix
		if prefix == "" && len(k.Key) >= 7 {
			prefix = k.Key[:7]
		}
		m.keys = append(m.keys, entity.APIKeyView{
			ID: k.ID, Name: k.ID, Prefix: prefix, Status: "active",
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
		})
	}
	m.invoices = []entity.Invoice{
		{ID: "inv_202611", Period: "2026-11", Currency: "USD", AmountMicro: 12_450_000, Status: "issued"},
		{ID: "inv_202610", Period: "2026-10", Currency: "USD", AmountMicro: 9_870_000, Status: "paid"},
	}
	return m
}

func (m *Memory) notify() {
	if m.onChange != nil {
		m.onChange()
	}
}

func (m *Memory) Snapshot() (aliases []entity.ModelAlias, channels []entity.Channel) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]entity.ModelAlias(nil), m.aliases...), append([]entity.Channel(nil), m.channels...)
}

func (m *Memory) Login(username, password string, want entity.ConsoleRole) (entity.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if u.Username == username && u.Password == password && u.Role == want {
			tok, err := randomToken()
			if err != nil {
				return entity.Session{}, err
			}
			sess := entity.Session{
				Token: tok, Role: u.Role, TenantID: u.TenantID, Username: u.Username,
				ExpiresAt: time.Now().Add(24 * time.Hour),
			}
			m.sessions[tok] = sess
			return sess, nil
		}
	}
	return entity.Session{}, fmt.Errorf("invalid_credentials")
}

func (m *Memory) Session(token string) (entity.Session, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[token]
	if !ok || time.Now().After(s.ExpiresAt) {
		return entity.Session{}, false
	}
	return s, true
}

func (m *Memory) ListChannels() []entity.ChannelView {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]entity.ChannelView, 0, len(m.channels))
	for _, c := range m.channels {
		name := m.names[c.ID]
		if name == "" {
			name = c.ID
		}
		out = append(out, entity.ChannelView{
			ID: c.ID, Name: name, Provider: c.Provider, BaseURL: c.BaseURL,
			Weight: c.Weight, Priority: c.Priority, Enabled: c.Enabled,
		})
	}
	return out
}

func (m *Memory) SetChannelEnabled(id string, enabled bool) bool {
	m.mu.Lock()
	found := false
	for i := range m.channels {
		if m.channels[i].ID == id {
			m.channels[i].Enabled = enabled
			found = true
			break
		}
	}
	m.mu.Unlock()
	if found {
		m.notify()
	}
	return found
}

func (m *Memory) ListAliases() []entity.ModelAliasView {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]entity.ModelAliasView, 0, len(m.aliases))
	for _, a := range m.aliases {
		out = append(out, entity.ModelAliasView{
			ID: "ma_" + a.Alias, Alias: a.Alias, ChannelIDs: append([]string(nil), a.Channels...),
			Description: m.aliasMeta[a.Alias],
		})
	}
	return out
}

func (m *Memory) ListKeys(tenantID string) []entity.APIKeyView {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]entity.APIKeyView(nil), m.keys...)
}

func (m *Memory) CreateKey(tenantID, name string) (entity.APIKeyView, string, error) {
	plain, err := randomToken()
	if err != nil {
		return entity.APIKeyView{}, "", err
	}
	plain = "sk-" + plain[:24]
	id := "key_" + plain[3:11]
	prefix := plain
	if len(prefix) > 7 {
		prefix = prefix[:7]
	}
	view := entity.APIKeyView{
		ID: id, Name: name, Prefix: prefix, Status: "active",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	m.mu.Lock()
	m.keys = append([]entity.APIKeyView{view}, m.keys...)
	m.mu.Unlock()
	if m.keysAuth != nil {
		m.keysAuth.Register(id, tenantID, plain, prefix)
	}
	return view, plain, nil
}

func (m *Memory) RevokeKey(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.keys {
		if m.keys[i].ID == id {
			m.keys[i].Status = "revoked"
			if m.keysAuth != nil {
				m.keysAuth.Revoke(id)
			}
			return true
		}
	}
	return false
}

func (m *Memory) ListInvoices(_ string) []entity.Invoice {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]entity.Invoice(nil), m.invoices...)
}

func (m *Memory) UpsertInvoice(inv entity.Invoice) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.invoices {
		if m.invoices[i].Period == inv.Period {
			m.invoices[i] = inv
			return
		}
	}
	m.invoices = append([]entity.Invoice{inv}, m.invoices...)
}

func (m *Memory) DeploymentMode() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.mode == "" {
		return "private"
	}
	return m.mode
}

func randomToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
