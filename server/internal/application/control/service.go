package control

import (
	"context"
	"fmt"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/policy"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/userstore"
)

type PricePersister interface {
	Save(ctx context.Context, pb entity.PriceBook) error
}

type Service struct {
	Store  *controlstore.Memory
	Users  *userstore.Memory
	Meter  port.UsageMeter
	Prices entity.PriceBook
	PriceDB PricePersister
}

func New(store *controlstore.Memory, meter port.UsageMeter, prices entity.PriceBook) *Service {
	return &Service{Store: store, Meter: meter, Prices: prices}
}

func (s *Service) SetUsers(users *userstore.Memory) {
	s.Users = users
}

func (s *Service) LoginUnified(username, password string) (entity.Session, entity.User, error) {
	if s.Users == nil {
		return entity.Session{}, entity.User{}, fmt.Errorf("invalid_credentials")
	}
	u, err := s.Users.Authenticate(username, password)
	if err != nil {
		return entity.Session{}, entity.User{}, err
	}
	sess, err := s.Users.IssueSession(u)
	return sess, u, err
}

func (s *Service) Login(username, password string, role entity.ConsoleRole) (entity.Session, error) {
	if s.Users != nil {
		sess, _, err := s.LoginUnified(username, password)
		if err != nil {
			return entity.Session{}, err
		}
		want := role
		if want == entity.RoleTenant {
			want = entity.RoleUser
		}
		if !roleAllowed(sess.Role, want) {
			return entity.Session{}, fmt.Errorf("invalid_credentials")
		}
		return sess, nil
	}
	if role == entity.RoleAdmin {
		for _, r := range []entity.ConsoleRole{entity.RoleAdmin, entity.RoleOperator, entity.RoleReadonly} {
			if sess, err := s.Store.Login(username, password, r); err == nil {
				return sess, nil
			}
		}
		return entity.Session{}, fmt.Errorf("invalid_credentials")
	}
	return s.Store.Login(username, password, role)
}

func roleAllowed(got, want entity.ConsoleRole) bool {
	if got == want {
		return true
	}
	// /api/admin/login accepts any staff role.
	if want == entity.RoleAdmin {
		return got == entity.RoleAdmin || got == entity.RoleOperator || got == entity.RoleReadonly
	}
	return false
}

func (s *Service) Session(token string) (entity.Session, bool) {
	if s.Users != nil {
		if sess, ok := s.Users.Session(token); ok {
			return sess, true
		}
	}
	return s.Store.Session(token)
}

func (s *Service) Register(username, password, displayName string) (entity.Session, entity.User, error) {
	if s.Users == nil {
		return entity.Session{}, entity.User{}, fmt.Errorf("register_disabled")
	}
	u, err := s.Users.Register(username, password, displayName)
	if err != nil {
		return entity.Session{}, entity.User{}, err
	}
	if u.Status == "pending" {
		return entity.Session{}, u, nil
	}
	sess, err := s.Users.IssueSession(u)
	return sess, u, err
}

func (s *Service) Me(username string) (entity.User, bool) {
	if s.Users == nil {
		return entity.User{}, false
	}
	return s.Users.GetByUsername(username)
}

func (s *Service) PriceBook() entity.PriceBook {
	return s.Prices
}

func (s *Service) SetPriceBook(pb entity.PriceBook) {
	if pb.ID == "" {
		pb.ID = "pb_default"
	}
	if pb.Version == "" {
		pb.Version = "v1"
	}
	s.Prices = pb
	s.persistPrices()
}

func (s *Service) UpsertPriceItem(item entity.PriceItem) entity.PriceBook {
	if item.Currency == "" {
		item.Currency = "USD"
	}
	found := false
	for i := range s.Prices.Items {
		if s.Prices.Items[i].ModelAlias == item.ModelAlias && s.Prices.Items[i].ChannelID == item.ChannelID {
			s.Prices.Items[i] = item
			found = true
			break
		}
	}
	if !found {
		s.Prices.Items = append(s.Prices.Items, item)
	}
	s.persistPrices()
	return s.Prices
}

func (s *Service) DeletePriceItem(modelAlias, channelID string) bool {
	for i := range s.Prices.Items {
		if s.Prices.Items[i].ModelAlias == modelAlias && s.Prices.Items[i].ChannelID == channelID {
			s.Prices.Items = append(s.Prices.Items[:i], s.Prices.Items[i+1:]...)
			s.persistPrices()
			return true
		}
	}
	return false
}

func (s *Service) persistPrices() {
	if s == nil || s.PriceDB == nil {
		return
	}
	_ = s.PriceDB.Save(context.Background(), s.Prices)
}

// InvoiceLines returns usage rows for an invoice period (YYYY-MM).
func (s *Service) InvoiceLines(tenantID, invoiceID string) ([]entity.UsageRowView, bool) {
	inv, ok := s.findInvoice(tenantID, invoiceID)
	if !ok {
		return nil, false
	}
	period := inv.Period
	rows := s.Meter.List(tenantID)
	out := make([]entity.UsageRowView, 0)
	for _, r := range rows {
		if r.TenantID != "" && tenantID != "" && r.TenantID != tenantID {
			continue
		}
		day := r.CreatedAt
		if len(day) >= 7 {
			day = day[:7]
		}
		if period != "" && day != period {
			continue
		}
		out = append(out, entity.UsageRowView{
			RequestID: r.RequestID, ModelAlias: r.ModelAlias, ChannelID: r.ChannelID,
			PromptTokens: r.PromptTokens, CompletionTokens: r.CompletionTokens, Status: r.Status,
			CreatedAt: r.CreatedAt, LatencyMs: r.LatencyMs,
		})
	}
	return out, true
}

func (s *Service) findInvoice(tenantID, id string) (entity.Invoice, bool) {
	for _, inv := range s.Store.ListInvoices(tenantID) {
		if inv.ID == id {
			return inv, true
		}
	}
	return entity.Invoice{}, false
}

// KeysForProject filters keys when projectID is non-empty (F-04).
func (s *Service) KeysForProject(tenantID, projectID string) []entity.APIKeyView {
	return s.KeysForScope(tenantID, projectID, "")
}

// KeysForScope filters by project and/or department (F-04).
func (s *Service) KeysForScope(tenantID, projectID, departmentID string) []entity.APIKeyView {
	keys := s.Keys(tenantID)
	if projectID == "" && departmentID == "" {
		return keys
	}
	allowedProjects := map[string]bool{}
	if departmentID != "" && projectID == "" {
		for _, p := range s.Store.ListProjects(tenantID, departmentID) {
			allowedProjects[p.ID] = true
		}
	}
	out := make([]entity.APIKeyView, 0, len(keys))
	for _, k := range keys {
		if projectID != "" {
			if k.ProjectID == projectID {
				out = append(out, k)
			}
			continue
		}
		if allowedProjects[k.ProjectID] {
			out = append(out, k)
		}
	}
	return out
}

func (s *Service) Keys(tenantID string) []entity.APIKeyView {
	keys := s.Store.ListKeys(tenantID)
	if s.Meter == nil {
		return keys
	}
	type agg struct {
		req, tok int64
		amt      int64
		last     string
	}
	byKey := map[string]*agg{}
	for _, r := range s.Meter.List(tenantID) {
		if r.KeyID == "" {
			continue
		}
		a := byKey[r.KeyID]
		if a == nil {
			a = &agg{}
			byKey[r.KeyID] = a
		}
		a.req++
		a.tok += int64(r.PromptTokens + r.CompletionTokens)
		if r.Status == "success" {
			a.amt += r.SellMicro
		}
		if r.CreatedAt != "" && r.CreatedAt > a.last {
			a.last = r.CreatedAt
		}
	}
	out := make([]entity.APIKeyView, len(keys))
	for i, k := range keys {
		out[i] = k
		if a := byKey[k.ID]; a != nil {
			out[i].UsedRequests = a.req
			out[i].UsedTokens = a.tok
			out[i].UsedAmountMicro = a.amt
			out[i].LastUsedAt = a.last
		}
	}
	return out
}

func (s *Service) Usage(tenantID string) entity.UsageSummaryView {
	return s.UsageRange(tenantID, "", "", "")
}

// UsageRange filters by CreatedAt date (YYYY-MM-DD inclusive) and optional project (via key ids).
func (s *Service) UsageRange(tenantID, from, to, projectID string) entity.UsageSummaryView {
	var allow map[string]bool
	if projectID != "" {
		allow = map[string]bool{}
		for _, k := range s.KeysForProject(tenantID, projectID) {
			allow[k.ID] = true
		}
	}
	rows := s.Meter.List(tenantID)
	sum := entity.UsageSummaryView{Currency: "USD", AmountMicro: 0}
	outRows := make([]entity.UsageRowView, 0, len(rows))
	for _, r := range rows {
		if !inDateRange(r.CreatedAt, from, to) {
			continue
		}
		if allow != nil && !allow[r.KeyID] {
			continue
		}
		sum.RequestCount++
		sum.PromptTokens += r.PromptTokens
		sum.CompletionTokens += r.CompletionTokens
		sum.AmountMicro += r.SellMicro
		if r.Currency != "" {
			sum.Currency = r.Currency
		}
		outRows = append(outRows, entity.UsageRowView{
			RequestID: r.RequestID, ModelAlias: r.ModelAlias, ChannelID: r.ChannelID,
			PromptTokens: r.PromptTokens, CompletionTokens: r.CompletionTokens, Status: r.Status,
			CreatedAt: r.CreatedAt, LatencyMs: r.LatencyMs,
		})
	}
	sum.Rows = outRows
	return sum
}

func inDateRange(createdAt, from, to string) bool {
	if createdAt == "" {
		return from == "" && to == ""
	}
	day := createdAt
	if len(day) >= 10 {
		day = day[:10]
	}
	if from != "" && day < from {
		return false
	}
	if to != "" && day > to {
		return false
	}
	return true
}

func (s *Service) RebuildInvoice(tenantID, period string) entity.Invoice {
	if period == "" {
		period = time.Now().UTC().Format("2006-01")
	}
	rows := s.Meter.List(tenantID)
	var total int64
	currency := "USD"
	for _, r := range rows {
		if r.Status != "success" {
			continue
		}
		// B-06: only include usage belonging to the billing period (by CreatedAt prefix).
		if r.CreatedAt != "" && len(r.CreatedAt) >= 7 && r.CreatedAt[:7] != period {
			continue
		}
		total += r.SellMicro
		if r.Currency != "" {
			currency = r.Currency
		}
	}
	inv := entity.Invoice{
		ID: "inv_" + period + "_" + tenantID, TenantID: tenantID,
		Period: period, Currency: currency, AmountMicro: total,
		AmountDisplayMinor: policy.MicroToDisplayMinor(total), Status: "issued",
	}
	s.Store.UpsertInvoice(inv)
	return inv
}
