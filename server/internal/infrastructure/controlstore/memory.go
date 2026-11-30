package controlstore

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/secrets"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/sessions"
)

const DefaultTenantID = "tenant_default"

type Memory struct {
	mu        sync.RWMutex
	mode      string
	users     []entity.ConsoleUser
	sessions  map[string]entity.Session
	sessStore sessions.Store
	channels  []entity.Channel
	names     map[string]string
	aliases   []entity.ModelAlias
	aliasMeta map[string]string
	keys         []entity.APIKeyView
	projects     []entity.Project
	departments  []entity.Department
	invoices     []entity.Invoice
	keysAuth     *authn.Store
	onChange     func()
	onBudget     func(scopeID string, maxReq, maxTok, maxAmt int64)
	rotateGrace  time.Duration
	db           *sql.DB
	box          *secrets.Box
}

func NewMemory(cfg *conf.File, keysAuth *authn.Store, onChange func()) *Memory {
	mode := cfg.Deployment.Mode
	if mode == "" {
		mode = "private"
	}
	m := &Memory{
		mode:      mode,
		sessions:  make(map[string]entity.Session),
		names:     make(map[string]string),
		aliasMeta: make(map[string]string),
		keysAuth:  keysAuth,
		onChange:  onChange,
	}
	for _, u := range cfg.ConsoleUsers {
		role := normalizeConsoleRole(u.Role)
		if role == "" {
			continue
		}
		tid := u.TenantID
		if role == entity.RoleUser {
			tid = m.normalizeTenantID(tid)
			if mode == "saas" && tid == "" {
				continue // skip invalid SaaS tenant users
			}
		}
		m.users = append(m.users, entity.ConsoleUser{
			Username: u.Username, Password: u.Password, Role: role, TenantID: tid,
		})
	}
	if len(m.users) == 0 {
		m.users = []entity.ConsoleUser{
			{Username: "admin", Password: "admin-demo", Role: entity.RoleAdmin, TenantID: "platform"},
			{Username: "tenant", Password: "tenant-demo", Role: entity.RoleUser, TenantID: DefaultTenantID},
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
		tid := m.normalizeTenantID(k.TenantID)
		if tid == "" {
			tid = DefaultTenantID
		}
		m.keys = append(m.keys, entity.APIKeyView{
			ID: k.ID, TenantID: tid, ProjectID: k.ProjectID, Name: k.ID, Prefix: prefix, Status: "active",
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
		})
	}
	seedTenant := DefaultTenantID
	m.invoices = []entity.Invoice{
		{ID: "inv_202611", TenantID: seedTenant, Period: "2026-11", Currency: "USD", AmountMicro: 12_450_000, Status: "issued"},
		{ID: "inv_202610", TenantID: seedTenant, Period: "2026-10", Currency: "USD", AmountMicro: 9_870_000, Status: "paid"},
	}
	return m
}

func normalizeConsoleRole(role string) entity.ConsoleRole {
	switch role {
	case "admin":
		return entity.RoleAdmin
	case "operator":
		return entity.RoleOperator
	case "readonly":
		return entity.RoleReadonly
	case "user", "tenant":
		return entity.RoleUser
	default:
		return ""
	}
}

func (m *Memory) normalizeTenantID(id string) string {
	if id != "" {
		return id
	}
	if m.mode == "saas" {
		return ""
	}
	return DefaultTenantID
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

// SetSessionStore replaces the in-process session map (e.g. Redis). Safe before serving.
func (m *Memory) SetSessionStore(s sessions.Store) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessStore = s
}

func (m *Memory) Login(username, password string, want entity.ConsoleRole) (entity.Session, error) {
	m.mu.Lock()
	var sess entity.Session
	found := false
	for _, u := range m.users {
		if u.Username == username && u.Password == password && u.Role == want {
			if want == entity.RoleTenant && u.TenantID == "" {
				m.mu.Unlock()
				return entity.Session{}, fmt.Errorf("invalid_credentials")
			}
			tok, err := randomToken()
			if err != nil {
				m.mu.Unlock()
				return entity.Session{}, err
			}
			sess = entity.Session{
				Token: tok, Role: u.Role, TenantID: u.TenantID, Username: u.Username,
				ExpiresAt: time.Now().Add(24 * time.Hour),
			}
			found = true
			break
		}
	}
	store := m.sessStore
	m.mu.Unlock()
	if !found {
		return entity.Session{}, fmt.Errorf("invalid_credentials")
	}
	if store != nil {
		if err := store.Put(sess); err != nil {
			return entity.Session{}, err
		}
		return sess, nil
	}
	m.mu.Lock()
	m.sessions[sess.Token] = sess
	m.mu.Unlock()
	return sess, nil
}

func (m *Memory) Session(token string) (entity.Session, bool) {
	m.mu.RLock()
	store := m.sessStore
	m.mu.RUnlock()
	if store != nil {
		return store.Get(token)
	}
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
			Group: c.Group, Capabilities: append([]string(nil), c.Capabilities...),
		})
	}
	return out
}

func (m *Memory) SetChannelEnabled(id string, enabled bool) bool {
	m.mu.Lock()
	found := false
	var ch entity.Channel
	for i := range m.channels {
		if m.channels[i].ID == id {
			m.channels[i].Enabled = enabled
			ch = m.channels[i]
			found = true
			break
		}
	}
	m.mu.Unlock()
	if found {
		_ = m.persistChannelMeta(ch)
		m.notify()
	}
	return found
}

type ChannelInput struct {
	ID           string
	Name         string
	Provider     string
	BaseURL      string
	APIKey       string
	Weight       int
	Priority     int
	Enabled      bool
	Group        string
	Capabilities []string
}

func (m *Memory) UpsertChannel(in ChannelInput) (entity.ChannelView, error) {
	if in.ID == "" || in.Provider == "" || in.BaseURL == "" {
		return entity.ChannelView{}, fmt.Errorf("invalid_request")
	}
	if in.Weight <= 0 {
		in.Weight = 1
	}
	name := in.Name
	if name == "" {
		name = in.ID
	}
	caps := append([]string(nil), in.Capabilities...)
	m.mu.Lock()
	found := false
	var saved entity.Channel
	for i := range m.channels {
		if m.channels[i].ID == in.ID {
			ch := &m.channels[i]
			ch.Provider = in.Provider
			ch.BaseURL = in.BaseURL
			if in.APIKey != "" {
				ch.APIKey = in.APIKey
			}
			ch.Weight = in.Weight
			ch.Priority = in.Priority
			ch.Enabled = in.Enabled
			ch.Group = in.Group
			ch.Capabilities = caps
			m.names[in.ID] = name
			saved = *ch
			found = true
			break
		}
	}
	if !found {
		saved = entity.Channel{
			ID: in.ID, Provider: in.Provider, BaseURL: in.BaseURL, APIKey: in.APIKey,
			Weight: in.Weight, Priority: in.Priority, Enabled: in.Enabled,
			Group: in.Group, Capabilities: caps,
		}
		m.channels = append(m.channels, saved)
		m.names[in.ID] = name
	}
	m.mu.Unlock()
	if in.APIKey != "" {
		_ = m.persistChannelSecret(in.ID, in.APIKey)
	}
	_ = m.persistChannelMeta(saved)
	m.notify()
	return entity.ChannelView{
		ID: in.ID, Name: name, Provider: in.Provider, BaseURL: in.BaseURL,
		Weight: in.Weight, Priority: in.Priority, Enabled: in.Enabled,
		Group: in.Group, Capabilities: caps,
	}, nil
}

func (m *Memory) DeleteChannel(id string) bool {
	m.mu.Lock()
	idx := -1
	for i := range m.channels {
		if m.channels[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		m.mu.Unlock()
		return false
	}
	m.channels = append(m.channels[:idx], m.channels[idx+1:]...)
	delete(m.names, id)
	m.mu.Unlock()
	m.deleteChannelDB(id)
	m.notify()
	return true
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

type AliasInput struct {
	Alias       string
	ChannelIDs  []string
	Description string
}

func (m *Memory) UpsertAlias(in AliasInput) (entity.ModelAliasView, error) {
	if in.Alias == "" || len(in.ChannelIDs) == 0 {
		return entity.ModelAliasView{}, fmt.Errorf("invalid_request")
	}
	m.mu.Lock()
	found := false
	for i := range m.aliases {
		if m.aliases[i].Alias == in.Alias {
			m.aliases[i].Channels = append([]string(nil), in.ChannelIDs...)
			found = true
			break
		}
	}
	if !found {
		m.aliases = append(m.aliases, entity.ModelAlias{Alias: in.Alias, Channels: append([]string(nil), in.ChannelIDs...)})
	}
	m.aliasMeta[in.Alias] = in.Description
	m.mu.Unlock()
	_ = m.persistAlias(in)
	m.notify()
	return entity.ModelAliasView{
		ID: "ma_" + in.Alias, Alias: in.Alias, ChannelIDs: append([]string(nil), in.ChannelIDs...),
		Description: in.Description,
	}, nil
}

func (m *Memory) DeleteAlias(alias string) bool {
	m.mu.Lock()
	idx := -1
	for i := range m.aliases {
		if m.aliases[i].Alias == alias {
			idx = i
			break
		}
	}
	if idx < 0 {
		m.mu.Unlock()
		return false
	}
	m.aliases = append(m.aliases[:idx], m.aliases[idx+1:]...)
	delete(m.aliasMeta, alias)
	m.mu.Unlock()
	m.deleteAliasDB(alias)
	m.notify()
	return true
}

func (m *Memory) ListKeys(tenantID string) []entity.APIKeyView {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]entity.APIKeyView, 0, len(m.keys))
	for _, k := range m.keys {
		if k.TenantID == tenantID {
			out = append(out, k)
		}
	}
	return out
}

func (m *Memory) SetBudgetHook(fn func(scopeID string, maxReq, maxTok, maxAmt int64)) {
	m.onBudget = fn
	m.ApplyProjectBudgets()
	m.ApplyKeyBudgets()
}

// ApplyProjectBudgets pushes stored project caps into the budget hook (after PG load).
func (m *Memory) ApplyProjectBudgets() {
	if m.onBudget == nil {
		return
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, p := range m.projects {
		if p.MaxRequests > 0 || p.MaxTokens > 0 {
			m.onBudget("project:"+p.ID, p.MaxRequests, p.MaxTokens, 0)
		}
	}
}

func (m *Memory) ApplyKeyBudgets() {
	if m.onBudget == nil {
		return
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, k := range m.keys {
		if k.Status != "active" && k.Status != "disabled" {
			continue
		}
		if k.MaxRequests > 0 || k.MaxTokens > 0 || k.MaxAmountMicro > 0 {
			m.onBudget("key:"+k.ID, k.MaxRequests, k.MaxTokens, k.MaxAmountMicro)
		}
	}
}

func (m *Memory) syncKeyBudget(k entity.APIKeyView) {
	if m.onBudget == nil {
		return
	}
	m.onBudget("key:"+k.ID, k.MaxRequests, k.MaxTokens, k.MaxAmountMicro)
}

func principalFromKey(k entity.APIKeyView) entity.Principal {
	p := entity.Principal{
		KeyID: k.ID, TenantID: k.TenantID, ProjectID: k.ProjectID, Prefix: k.Prefix,
		AllowedModels: append([]string(nil), k.AllowedModels...),
		AllowedIPs:    append([]string(nil), k.AllowedIPs...),
	}
	if k.ExpiresAt != "" {
		if t, err := time.Parse(time.RFC3339, k.ExpiresAt); err == nil {
			p.ExpiresAt = t
		}
	}
	return p
}

func (m *Memory) ListProjects(tenantID, departmentID string) []entity.Project {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]entity.Project, 0)
	for _, p := range m.projects {
		if tenantID != "" && p.TenantID != tenantID {
			continue
		}
		if departmentID != "" && p.DepartmentID != departmentID {
			continue
		}
		out = append(out, p)
	}
	return out
}

func (m *Memory) CreateProject(tenantID, name, departmentID string, maxReq, maxTok int64) (entity.Project, error) {
	tid := m.normalizeTenantID(tenantID)
	if tid == "" {
		return entity.Project{}, fmt.Errorf("tenant_required")
	}
	if name == "" {
		name = "Project"
	}
	tok, err := randomToken()
	if err != nil {
		return entity.Project{}, err
	}
	p := entity.Project{
		ID: "proj_" + tok[:8], TenantID: tid, DepartmentID: departmentID, Name: name,
		MaxRequests: maxReq, MaxTokens: maxTok,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	m.mu.Lock()
	m.projects = append([]entity.Project{p}, m.projects...)
	m.mu.Unlock()
	m.persistProject(p)
	if m.onBudget != nil && (maxReq > 0 || maxTok > 0) {
		m.onBudget("project:"+p.ID, maxReq, maxTok, 0)
	}
	return p, nil
}

func (m *Memory) ListDepartments(tenantID string) []entity.Department {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]entity.Department, 0)
	for _, d := range m.departments {
		if d.TenantID == tenantID {
			out = append(out, d)
		}
	}
	return out
}

func (m *Memory) CreateDepartment(tenantID, name string, maxReq, maxTok int64) (entity.Department, error) {
	tid := m.normalizeTenantID(tenantID)
	if tid == "" {
		return entity.Department{}, fmt.Errorf("tenant_required")
	}
	if name == "" {
		name = "Department"
	}
	tok, err := randomToken()
	if err != nil {
		return entity.Department{}, err
	}
	d := entity.Department{
		ID: "dept_" + tok[:8], TenantID: tid, Name: name,
		MaxRequests: maxReq, MaxTokens: maxTok,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	m.mu.Lock()
	m.departments = append([]entity.Department{d}, m.departments...)
	m.mu.Unlock()
	m.persistDepartment(d)
	if m.onBudget != nil && (maxReq > 0 || maxTok > 0) {
		m.onBudget("department:"+d.ID, maxReq, maxTok, 0)
	}
	return d, nil
}

func (m *Memory) UpdateDepartment(tenantID, id, name string, maxReq, maxTok int64) (entity.Department, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.departments {
		if m.departments[i].ID == id && m.departments[i].TenantID == tenantID {
			if name != "" {
				m.departments[i].Name = name
			}
			m.departments[i].MaxRequests = maxReq
			m.departments[i].MaxTokens = maxTok
			d := m.departments[i]
			m.persistDepartment(d)
			if m.onBudget != nil {
				m.onBudget("department:"+d.ID, maxReq, maxTok, 0)
			}
			return d, true
		}
	}
	return entity.Department{}, false
}

func (m *Memory) DeleteDepartment(tenantID, id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.departments {
		if m.departments[i].ID == id && m.departments[i].TenantID == tenantID {
			m.departments = append(m.departments[:i], m.departments[i+1:]...)
			m.deleteDepartment(id)
			return true
		}
	}
	return false
}

func (m *Memory) UpdateProject(tenantID, id, name string, maxReq, maxTok int64) (entity.Project, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.projects {
		if m.projects[i].ID == id && m.projects[i].TenantID == tenantID {
			if name != "" {
				m.projects[i].Name = name
			}
			m.projects[i].MaxRequests = maxReq
			m.projects[i].MaxTokens = maxTok
			p := m.projects[i]
			m.persistProject(p)
			if m.onBudget != nil {
				m.onBudget("project:"+p.ID, maxReq, maxTok, 0)
			}
			return p, true
		}
	}
	return entity.Project{}, false
}

func (m *Memory) GetProject(tenantID, projectID string) (entity.Project, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, p := range m.projects {
		if p.ID == projectID && (tenantID == "" || p.TenantID == tenantID) {
			return p, true
		}
	}
	return entity.Project{}, false
}

func (m *Memory) HasProject(tenantID, projectID string) bool {
	if projectID == "" {
		return true
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, p := range m.projects {
		if p.ID == projectID && p.TenantID == tenantID {
			return true
		}
	}
	return false
}

func (m *Memory) CreateKey(tenantID string, w entity.APIKeyWrite) (entity.APIKeyView, string, error) {
	tid := m.normalizeTenantID(tenantID)
	if tid == "" {
		return entity.APIKeyView{}, "", fmt.Errorf("tenant_required")
	}
	if w.ProjectID != "" && !m.HasProject(tid, w.ProjectID) {
		return entity.APIKeyView{}, "", fmt.Errorf("project_not_found")
	}
	name := w.Name
	if name == "" {
		name = "API Key"
	}
	if w.ExpiresAt != "" {
		if _, err := time.Parse(time.RFC3339, w.ExpiresAt); err != nil {
			return entity.APIKeyView{}, "", fmt.Errorf("invalid_expires_at")
		}
	}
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
		ID: id, TenantID: tid, ProjectID: w.ProjectID, Name: name, Prefix: prefix, Status: "active",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		MaxRequests: w.MaxRequests, MaxTokens: w.MaxTokens, MaxAmountMicro: w.MaxAmountMicro,
		AllowedModels: append([]string(nil), w.AllowedModels...),
		AllowedIPs:    append([]string(nil), w.AllowedIPs...),
		ExpiresAt:     w.ExpiresAt,
	}
	m.mu.Lock()
	m.keys = append([]entity.APIKeyView{view}, m.keys...)
	m.mu.Unlock()
	if m.keysAuth != nil {
		m.keysAuth.RegisterPrincipal(principalFromKey(view), plain, "active")
		_ = m.keysAuth.PersistAPIKey(view, plain)
	}
	m.syncKeyBudget(view)
	return view, plain, nil
}

func (m *Memory) UpdateKey(tenantID, id string, w entity.APIKeyWrite) (entity.APIKeyView, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.keys {
		if m.keys[i].ID != id || m.keys[i].TenantID != tenantID {
			continue
		}
		if m.keys[i].Status == "revoked" {
			return entity.APIKeyView{}, fmt.Errorf("key_revoked")
		}
		k := &m.keys[i]
		if w.Name != "" {
			k.Name = w.Name
		}
		if w.ProjectID != "" {
			if !m.hasProjectLocked(tenantID, w.ProjectID) {
				return entity.APIKeyView{}, fmt.Errorf("project_not_found")
			}
			k.ProjectID = w.ProjectID
		}
		k.MaxRequests = w.MaxRequests
		k.MaxTokens = w.MaxTokens
		k.MaxAmountMicro = w.MaxAmountMicro
		if w.AllowedModels != nil {
			k.AllowedModels = append([]string(nil), w.AllowedModels...)
		}
		if w.AllowedIPs != nil {
			k.AllowedIPs = append([]string(nil), w.AllowedIPs...)
		}
		if w.ExpiresAt != "" {
			if _, err := time.Parse(time.RFC3339, w.ExpiresAt); err != nil {
				return entity.APIKeyView{}, fmt.Errorf("invalid_expires_at")
			}
			k.ExpiresAt = w.ExpiresAt
		}
		if w.Status == "active" || w.Status == "disabled" {
			k.Status = w.Status
		}
		out := *k
		if m.keysAuth != nil {
			m.keysAuth.PutPrincipal(principalFromKey(out), out.Status)
			_ = m.keysAuth.PersistAPIKey(out, "")
		}
		m.syncKeyBudget(out)
		return out, nil
	}
	return entity.APIKeyView{}, fmt.Errorf("not_found")
}

func (m *Memory) hasProjectLocked(tenantID, projectID string) bool {
	if projectID == "" {
		return true
	}
	for _, p := range m.projects {
		if p.ID == projectID && p.TenantID == tenantID {
			return true
		}
	}
	return false
}

func (m *Memory) SetRotateGrace(d time.Duration) {
	if d <= 0 {
		d = 24 * time.Hour
	}
	m.rotateGrace = d
}

func (m *Memory) RotateKey(tenantID, id string) (entity.APIKeyView, string, error) {
	m.mu.Lock()
	var view entity.APIKeyView
	found := false
	for i := range m.keys {
		if m.keys[i].ID == id && m.keys[i].TenantID == tenantID {
			if m.keys[i].Status != "active" {
				m.mu.Unlock()
				return entity.APIKeyView{}, "", fmt.Errorf("key_not_active")
			}
			view = m.keys[i]
			found = true
			break
		}
	}
	m.mu.Unlock()
	if !found {
		return entity.APIKeyView{}, "", fmt.Errorf("not_found")
	}
	plain, err := randomToken()
	if err != nil {
		return entity.APIKeyView{}, "", err
	}
	plain = "sk-" + plain[:24]
	if m.keysAuth == nil {
		return entity.APIKeyView{}, "", fmt.Errorf("auth_unavailable")
	}
	grace := m.rotateGrace
	if grace <= 0 {
		grace = 24 * time.Hour
	}
	prefix, err := m.keysAuth.Rotate(principalFromKey(view), plain, grace)
	if err != nil {
		return entity.APIKeyView{}, "", err
	}
	m.mu.Lock()
	for i := range m.keys {
		if m.keys[i].ID == id {
			m.keys[i].Prefix = prefix
			view = m.keys[i]
			break
		}
	}
	m.mu.Unlock()
	return view, plain, nil
}

func (m *Memory) RevokeKey(tenantID, id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.keys {
		if m.keys[i].ID == id && m.keys[i].TenantID == tenantID {
			m.keys[i].Status = "revoked"
			if m.keysAuth != nil {
				m.keysAuth.Revoke(id)
			}
			if m.onBudget != nil {
				m.onBudget("key:"+id, 0, 0, 0)
			}
			return true
		}
	}
	return false
}

func (m *Memory) ListInvoices(tenantID string) []entity.Invoice {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]entity.Invoice, 0, len(m.invoices))
	for _, inv := range m.invoices {
		if inv.TenantID == tenantID {
			out = append(out, inv)
		}
	}
	return out
}

func (m *Memory) UpsertInvoice(inv entity.Invoice) {
	if inv.TenantID == "" {
		inv.TenantID = DefaultTenantID
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.invoices {
		if m.invoices[i].Period == inv.Period && m.invoices[i].TenantID == inv.TenantID {
			m.invoices[i] = inv
			m.persistInvoice(inv)
			return
		}
	}
	m.invoices = append([]entity.Invoice{inv}, m.invoices...)
	m.persistInvoice(inv)
}

func (m *Memory) DeploymentMode() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.mode == "" {
		return "private"
	}
	return m.mode
}

func (m *Memory) IsolationStrict() bool {
	return m.DeploymentMode() == "saas"
}

func randomToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
