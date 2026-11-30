package control

import (
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
)

type Service struct {
	Store *controlstore.Memory
	Meter port.UsageMeter
}

func New(store *controlstore.Memory, meter port.UsageMeter) *Service {
	return &Service{Store: store, Meter: meter}
}

func (s *Service) Login(username, password string, role entity.ConsoleRole) (entity.Session, error) {
	return s.Store.Login(username, password, role)
}

func (s *Service) Session(token string) (entity.Session, bool) {
	return s.Store.Session(token)
}

func (s *Service) Usage(tenantID string) entity.UsageSummaryView {
	rows := s.Meter.List(tenantID)
	sum := entity.UsageSummaryView{Currency: "USD", AmountMicro: 0}
	outRows := make([]entity.UsageRowView, 0, len(rows))
	for _, r := range rows {
		sum.RequestCount++
		sum.PromptTokens += r.PromptTokens
		sum.CompletionTokens += r.CompletionTokens
		// Demo sell price: 10 micro per token (P3 placeholder until price books).
		sum.AmountMicro += int64(r.PromptTokens+r.CompletionTokens) * 10
		outRows = append(outRows, entity.UsageRowView{
			RequestID: r.RequestID, ModelAlias: r.ModelAlias, ChannelID: r.ChannelID,
			PromptTokens: r.PromptTokens, CompletionTokens: r.CompletionTokens, Status: r.Status,
		})
	}
	sum.Rows = outRows
	return sum
}
