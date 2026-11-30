package control

import (
	"fmt"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/userstore"
)

type Service struct {
	Store  *controlstore.Memory
	Users  *userstore.Memory
	Meter  port.UsageMeter
	Prices entity.PriceBook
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
		sess, u, err := s.LoginUnified(username, password)
		if err != nil {
			return entity.Session{}, err
		}
		want := role
		if want == entity.RoleOperator {
			want = entity.RoleAdmin
		}
		if want == entity.RoleTenant {
			want = entity.RoleUser
		}
		got := entity.RoleUser
		if u.Role == entity.UserRoleAdmin {
			got = entity.RoleAdmin
		}
		if got != want {
			return entity.Session{}, fmt.Errorf("invalid_credentials")
		}
		return sess, nil
	}
	return s.Store.Login(username, password, role)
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

func (s *Service) Usage(tenantID string) entity.UsageSummaryView {
	rows := s.Meter.List(tenantID)
	sum := entity.UsageSummaryView{Currency: "USD", AmountMicro: 0}
	outRows := make([]entity.UsageRowView, 0, len(rows))
	for _, r := range rows {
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
		})
	}
	sum.Rows = outRows
	return sum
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
		total += r.SellMicro
		if r.Currency != "" {
			currency = r.Currency
		}
	}
	inv := entity.Invoice{
		ID: "inv_" + period + "_" + tenantID, TenantID: tenantID,
		Period: period, Currency: currency, AmountMicro: total, Status: "issued",
	}
	s.Store.UpsertInvoice(inv)
	return inv
}
