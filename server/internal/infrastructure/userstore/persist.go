package userstore

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

// AttachDB enables write-through persistence. Empty users table → seed from memory; else load from DB.
func (m *Memory) AttachDB(db *sql.DB) error {
	if db == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.db = db

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if n == 0 {
		for _, rec := range m.byID {
			if err := m.persistUnlocked(ctx, rec); err != nil {
				return err
			}
		}
		return nil
	}
	m.byUser = make(map[string]*record)
	m.byID = make(map[string]*record)
	return m.loadUnlocked(ctx)
}

func (m *Memory) persistUnlocked(ctx context.Context, rec *record) error {
	if m.db == nil {
		return nil
	}
	name := rec.DisplayName
	if name == "" {
		name = rec.Username
	}
	if _, err := m.db.ExecContext(ctx,
		`INSERT INTO tenants (id, name) VALUES ($1, $2) ON CONFLICT (id) DO NOTHING`,
		rec.TenantID, rec.TenantID,
	); err != nil {
		return fmt.Errorf("ensure tenant: %w", err)
	}
	created := rec.CreatedAt
	if created == "" {
		created = time.Now().UTC().Format(time.RFC3339)
		rec.CreatedAt = created
	}
	_, err := m.db.ExecContext(ctx, `
INSERT INTO users (id, tenant_id, role, username, password_hash, display_name, balance_micro, currency, status, created_at, email, email_verified, verify_token, project_id, department_id)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::timestamptz,$11,$12,$13,$14,$15)
ON CONFLICT (id) DO UPDATE SET
  tenant_id = EXCLUDED.tenant_id,
  role = EXCLUDED.role,
  username = EXCLUDED.username,
  password_hash = EXCLUDED.password_hash,
  display_name = EXCLUDED.display_name,
  balance_micro = EXCLUDED.balance_micro,
  currency = EXCLUDED.currency,
  status = EXCLUDED.status,
  email = EXCLUDED.email,
  email_verified = EXCLUDED.email_verified,
  verify_token = EXCLUDED.verify_token,
  project_id = EXCLUDED.project_id,
  department_id = EXCLUDED.department_id`,
		rec.ID, rec.TenantID, string(rec.Role), rec.Username, rec.PasswordHash,
		name, rec.BalanceMicro, rec.Currency, rec.Status, created,
		rec.Email, rec.EmailVerified, rec.VerifyToken, rec.ProjectID, rec.DepartmentID,
	)
	if err != nil {
		return fmt.Errorf("upsert user: %w", err)
	}
	return nil
}

func (m *Memory) loadUnlocked(ctx context.Context) error {
	withDept := true
	rows, err := m.db.QueryContext(ctx, `
SELECT id, tenant_id, role, username, password_hash, display_name, balance_micro, currency, status, created_at,
       COALESCE(email,''), COALESCE(email_verified,true), COALESCE(verify_token,''), COALESCE(project_id,''),
       COALESCE(department_id,'')
FROM users`)
	if err != nil {
		withDept = false
		rows, err = m.db.QueryContext(ctx, `
SELECT id, tenant_id, role, username, password_hash, display_name, balance_micro, currency, status, created_at,
       COALESCE(email,''), COALESCE(email_verified,true), COALESCE(verify_token,''), COALESCE(project_id,'')
FROM users`)
		if err != nil {
			return fmt.Errorf("load users: %w", err)
		}
	}
	defer rows.Close()
	for rows.Next() {
		rec := &record{}
		var (
			role    string
			created time.Time
		)
		var scanErr error
		if withDept {
			scanErr = rows.Scan(
				&rec.ID, &rec.TenantID, &role, &rec.Username, &rec.PasswordHash,
				&rec.DisplayName, &rec.BalanceMicro, &rec.Currency, &rec.Status, &created,
				&rec.Email, &rec.EmailVerified, &rec.VerifyToken, &rec.ProjectID, &rec.DepartmentID,
			)
		} else {
			scanErr = rows.Scan(
				&rec.ID, &rec.TenantID, &role, &rec.Username, &rec.PasswordHash,
				&rec.DisplayName, &rec.BalanceMicro, &rec.Currency, &rec.Status, &created,
				&rec.Email, &rec.EmailVerified, &rec.VerifyToken, &rec.ProjectID,
			)
		}
		if scanErr != nil {
			return fmt.Errorf("scan user: %w", scanErr)
		}
		rec.Role = entity.UserRole(strings.ToLower(role))
		switch rec.Role {
		case entity.UserRoleAdmin, entity.UserRoleOperator, entity.UserRoleReadonly, entity.UserRoleUser:
		default:
			continue
		}
		rec.CreatedAt = created.UTC().Format(time.RFC3339)
		key := strings.ToLower(rec.Username)
		m.byUser[key] = rec
		m.byID[rec.ID] = rec
		if rec.VerifyToken != "" {
			m.verifyTokens[rec.VerifyToken] = rec.ID
		}
	}
	return rows.Err()
}

func (m *Memory) persistRec(rec *record) {
	if m.db == nil || rec == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = m.persistUnlocked(ctx, rec)
}
