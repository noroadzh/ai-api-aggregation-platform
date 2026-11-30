package userstore

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/sessions"
	"golang.org/x/crypto/bcrypt"
)

type Memory struct {
	mu                 sync.RWMutex
	allowRegister      bool
	bonusMicro         int64
	requireEmailVerify bool
	byUser             map[string]*record // username lower
	byID               map[string]*record
	sessions           map[string]entity.Session
	sessStore          sessions.Store // optional Redis/shared; nil → local map
	verifyTokens       map[string]string // token -> user id
	db                 *sql.DB
}

type record struct {
	entity.User
	PasswordHash string
	VerifyToken  string
}

func NewMemory(cfg *conf.File) *Memory {
	m := &Memory{
		allowRegister:      cfg.Auth.AllowRegister,
		bonusMicro:         cfg.Auth.RegisterBonusMicro,
		requireEmailVerify: cfg.Auth.RequireEmailVerify,
		byUser:             make(map[string]*record),
		byID:               make(map[string]*record),
		sessions:           make(map[string]entity.Session),
		verifyTokens:       make(map[string]string),
	}
	seeded := false
	for _, u := range cfg.Users {
		role := normalizeRole(u.Role)
		if role == "" {
			continue
		}
		_ = m.createUnlocked(u.Username, u.Password, u.DisplayName, role, u.TenantID, u.ProjectID, u.BalanceMicro, u.Currency, false)
		seeded = true
	}
	for _, u := range cfg.ConsoleUsers {
		role := normalizeRole(u.Role)
		if role == "" {
			continue
		}
		if _, ok := m.byUser[strings.ToLower(u.Username)]; ok {
			continue
		}
		_ = m.createUnlocked(u.Username, u.Password, u.Username, role, u.TenantID, "", 0, "USD", false)
		seeded = true
	}
	if !seeded {
		_ = m.createUnlocked("admin", "admin-demo", "管理员", entity.UserRoleAdmin, "platform", "", 0, "USD", false)
		_ = m.createUnlocked("user", "user-demo", "演示用户", entity.UserRoleUser, "tenant_default", "", 100_000_000, "USD", false)
	}
	// sync tenant balances into users when matching tenant_id
	for _, t := range cfg.Tenants {
		for _, rec := range m.byID {
			if rec.TenantID == t.ID && rec.Role == entity.UserRoleUser {
				rec.BalanceMicro = t.BalanceMicro
				if t.Currency != "" {
					rec.Currency = t.Currency
				}
			}
		}
	}
	return m
}

func normalizeRole(role string) entity.UserRole {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "admin":
		return entity.UserRoleAdmin
	case "operator":
		return entity.UserRoleOperator
	case "readonly":
		return entity.UserRoleReadonly
	case "user", "tenant":
		return entity.UserRoleUser
	default:
		return ""
	}
}

func (m *Memory) AllowRegister() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.allowRegister
}

func (m *Memory) RequireEmailVerify() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.requireEmailVerify
}

func (m *Memory) createUnlocked(username, password, display string, role entity.UserRole, tenantID, projectID string, balance int64, currency string, checkDup bool) error {
	userKey := strings.ToLower(strings.TrimSpace(username))
	if userKey == "" || password == "" {
		return fmt.Errorf("invalid_request")
	}
	if checkDup {
		if _, ok := m.byUser[userKey]; ok {
			return fmt.Errorf("username_taken")
		}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if display == "" {
		display = username
	}
	if currency == "" {
		currency = "USD"
	}
	if tenantID == "" {
		if role == entity.UserRoleAdmin {
			tenantID = "platform"
		} else {
			tenantID = "tenant_" + userKey
		}
	}
	id := "usr_" + randomID()[:12]
	status := "active"
	emailVerified := true
	verifyTok := ""
	// Only self-register / admin-create (checkDup) may enter pending email verification.
	if m.requireEmailVerify && role == entity.UserRoleUser && checkDup {
		status = "pending"
		emailVerified = false
		verifyTok = randomID() + randomID()
	}
	rec := &record{
		User: entity.User{
			ID: id, Username: strings.TrimSpace(username), DisplayName: display,
			Role: role, TenantID: tenantID, ProjectID: projectID, BalanceMicro: balance, Currency: currency,
			Status: status, EmailVerified: emailVerified, CreatedAt: time.Now().UTC().Format(time.RFC3339),
		},
		PasswordHash: string(hash),
		VerifyToken:  verifyTok,
	}
	m.byUser[userKey] = rec
	m.byID[id] = rec
	if verifyTok != "" {
		m.verifyTokens[verifyTok] = id
	}
	m.persistRec(rec)
	return nil
}

func (m *Memory) Register(username, password, displayName string) (entity.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.allowRegister {
		return entity.User{}, fmt.Errorf("register_disabled")
	}
	if err := m.createUnlocked(username, password, displayName, entity.UserRoleUser, "", "", m.bonusMicro, "USD", true); err != nil {
		return entity.User{}, err
	}
	return m.byUser[strings.ToLower(strings.TrimSpace(username))].User, nil
}

func (m *Memory) Authenticate(username, password string) (entity.User, error) {
	m.mu.RLock()
	rec, ok := m.byUser[strings.ToLower(strings.TrimSpace(username))]
	m.mu.RUnlock()
	if !ok {
		return entity.User{}, fmt.Errorf("invalid_credentials")
	}
	if rec.Status == "pending" {
		return entity.User{}, fmt.Errorf("email_unverified")
	}
	if rec.Status != "active" {
		return entity.User{}, fmt.Errorf("invalid_credentials")
	}
	if bcrypt.CompareHashAndPassword([]byte(rec.PasswordHash), []byte(password)) != nil {
		return entity.User{}, fmt.Errorf("invalid_credentials")
	}
	return rec.User, nil
}

func (m *Memory) VerifyEmail(token string) (entity.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.verifyTokens[strings.TrimSpace(token)]
	if !ok {
		return entity.User{}, fmt.Errorf("invalid_token")
	}
	rec, ok := m.byID[id]
	if !ok {
		return entity.User{}, fmt.Errorf("invalid_token")
	}
	rec.Status = "active"
	rec.EmailVerified = true
	delete(m.verifyTokens, token)
	rec.VerifyToken = ""
	m.persistRec(rec)
	return rec.User, nil
}

func (m *Memory) PeekVerifyToken(username string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.byUser[strings.ToLower(username)]
	if !ok {
		return ""
	}
	return rec.VerifyToken
}

func (m *Memory) CreditUser(username string, micro int64) (entity.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.byUser[strings.ToLower(strings.TrimSpace(username))]
	if !ok {
		return entity.User{}, fmt.Errorf("not_found")
	}
	rec.BalanceMicro += micro
	m.persistRec(rec)
	return rec.User, nil
}

// EnsureOIDCUser finds or creates an active user for SSO email (username = email local or full email).
func (m *Memory) EnsureOIDCUser(email, display string) (entity.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || !strings.Contains(email, "@") {
		return entity.User{}, fmt.Errorf("invalid_email")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if rec, ok := m.byUser[email]; ok {
		if rec.Status != "active" {
			rec.Status = "active"
			rec.EmailVerified = true
			m.persistRec(rec)
		}
		return rec.User, nil
	}
	// random password; OIDC users authenticate via IdP
	pass := randomID() + randomID()
	if display == "" {
		display = email
	}
	if err := m.createUnlocked(email, pass, display, entity.UserRoleUser, "", "", m.bonusMicro, "USD", true); err != nil {
		return entity.User{}, err
	}
	rec := m.byUser[email]
	rec.Email = email
	rec.EmailVerified = true
	rec.Status = "active"
	rec.VerifyToken = ""
	m.persistRec(rec)
	return rec.User, nil
}

func (m *Memory) AdjustBalance(id string, delta int64) (entity.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.byID[id]
	if !ok {
		return entity.User{}, fmt.Errorf("not_found")
	}
	rec.BalanceMicro += delta
	m.persistRec(rec)
	return rec.User, nil
}

// SetSessionStore replaces the in-process session map (e.g. Redis). Safe before serving.
func (m *Memory) SetSessionStore(s sessions.Store) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessStore = s
}

func (m *Memory) IssueSession(u entity.User) (entity.Session, error) {
	tok, err := randomToken()
	if err != nil {
		return entity.Session{}, err
	}
	role := entity.RoleUser
	switch u.Role {
	case entity.UserRoleAdmin:
		role = entity.RoleAdmin
	case entity.UserRoleOperator:
		role = entity.RoleOperator
	case entity.UserRoleReadonly:
		role = entity.RoleReadonly
	}
	sess := entity.Session{
		Token: tok, Role: role, TenantID: u.TenantID, Username: u.Username,
		ProjectID: u.ProjectID, DepartmentID: u.DepartmentID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	if err := m.putSession(sess); err != nil {
		return entity.Session{}, err
	}
	return sess, nil
}

func (m *Memory) putSession(sess entity.Session) error {
	m.mu.RLock()
	store := m.sessStore
	m.mu.RUnlock()
	if store != nil {
		return store.Put(sess)
	}
	m.mu.Lock()
	m.sessions[sess.Token] = sess
	m.mu.Unlock()
	return nil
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

func (m *Memory) GetByUsername(username string) (entity.User, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.byUser[strings.ToLower(username)]
	if !ok {
		return entity.User{}, false
	}
	return rec.User, true
}

func (m *Memory) GetByID(id string) (entity.User, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.byID[id]
	if !ok {
		return entity.User{}, false
	}
	return rec.User, true
}

func (m *Memory) List() []entity.User {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]entity.User, 0, len(m.byID))
	for _, rec := range m.byID {
		out = append(out, rec.User)
	}
	return out
}

func (m *Memory) CreateAdmin(username, password, display string, role entity.UserRole, tenantID, projectID string, balance int64) (entity.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if role == "" {
		role = entity.UserRoleUser
	}
	if err := m.createUnlocked(username, password, display, role, tenantID, projectID, balance, "USD", true); err != nil {
		return entity.User{}, err
	}
	return m.byUser[strings.ToLower(strings.TrimSpace(username))].User, nil
}

type PatchUser struct {
	DisplayName   *string
	Status        *string
	Role          *entity.UserRole
	ProjectID     *string
	DepartmentID  *string
	BalanceMicro  *int64
	Password      *string
}

func (m *Memory) Patch(id string, p PatchUser) (entity.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.byID[id]
	if !ok {
		return entity.User{}, fmt.Errorf("not_found")
	}
	if p.DisplayName != nil {
		rec.DisplayName = *p.DisplayName
	}
	if p.Status != nil {
		rec.Status = *p.Status
	}
	if p.Role != nil && (*p.Role == entity.UserRoleAdmin || *p.Role == entity.UserRoleUser) {
		rec.Role = *p.Role
	}
	if p.ProjectID != nil {
		rec.ProjectID = *p.ProjectID
	}
	if p.DepartmentID != nil {
		rec.DepartmentID = *p.DepartmentID
	}
	if p.BalanceMicro != nil {
		rec.BalanceMicro = *p.BalanceMicro
	}
	if p.Password != nil && *p.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*p.Password), bcrypt.DefaultCost)
		if err != nil {
			return entity.User{}, err
		}
		rec.PasswordHash = string(hash)
	}
	m.persistRec(rec)
	return rec.User, nil
}

func (m *Memory) UpdateSelf(username string, display *string, password *string) (entity.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.byUser[strings.ToLower(username)]
	if !ok {
		return entity.User{}, fmt.Errorf("not_found")
	}
	if display != nil && *display != "" {
		rec.DisplayName = *display
	}
	if password != nil && *password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
		if err != nil {
			return entity.User{}, err
		}
		rec.PasswordHash = string(hash)
	}
	m.persistRec(rec)
	return rec.User, nil
}

func (m *Memory) HasCredit(tenantID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, rec := range m.byID {
		if rec.TenantID == tenantID && rec.Role == entity.UserRoleUser {
			return rec.BalanceMicro > 0
		}
	}
	return false
}

func (m *Memory) Debit(tenantID string, micro int64) {
	if micro == 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, rec := range m.byID {
		if rec.TenantID == tenantID && rec.Role == entity.UserRoleUser {
			rec.BalanceMicro -= micro
			m.persistRec(rec)
			return
		}
	}
}

func (m *Memory) Balance(tenantID string) (int64, string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, rec := range m.byID {
		if rec.TenantID == tenantID && rec.Role == entity.UserRoleUser {
			return rec.BalanceMicro, rec.Currency, true
		}
	}
	return 0, "", false
}

func randomID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func randomToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
