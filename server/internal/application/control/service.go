package control

import (
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
)

type Service struct {
	Store  *controlstore.Memory
	Meter  port.UsageMeter
	Prices entity.PriceBook
}

func New(store *controlstore.Memory, meter port.UsageMeter, prices entity.PriceBook) *Service {
	return &Service{Store: store, Meter: meter, Prices: prices}
}

func (s *Service) Login(username, password string, role entity.ConsoleRole) (entity.Session, error) {
	return s.Store.Login(username, password, role)
}

func (s *Service) Session(token string) (entity.Session, bool) {
	return s.Store.Session(token)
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
