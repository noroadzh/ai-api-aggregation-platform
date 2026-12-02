package chat

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/policy"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/risk"
)

type StatusError interface {
	error
	Status() int
}

type Result struct {
	Response     *entity.ChatResponse
	ChannelID    string
	Strategy     string
	CandidateIDs []string
}

type StreamResult struct {
	Events       <-chan entity.StreamEvent
	ChannelID    string
	Strategy     string
	CandidateIDs []string
}

type scopedRouter interface {
	OrderForAttemptScoped(model, tenantID string) ([]entity.Channel, error)
	StrategyFor(model, tenantID string) string
}

type ChannelObserver interface {
	ChannelFailed(channelID string)
	ChannelOK(channelID string, latencyMs int)
}

type LeakNotifier interface {
	Notify(ev entity.AlertEvent)
}

type Service struct {
	Router         port.ChannelRouter
	Providers      port.ProviderRegistry
	Meter          port.UsageMeter
	Prices         entity.PriceBook
	FXRates        []entity.FXRate
	TenantCurrency func(tenantID string) string // billing currency; default USD
	Observer       ChannelObserver
	LeakNotify     LeakNotifier
	keyRR          atomic.Uint64
}

func New(router port.ChannelRouter, providers port.ProviderRegistry, meter port.UsageMeter, prices entity.PriceBook) *Service {
	return &Service{Router: router, Providers: providers, Meter: meter, Prices: prices}
}

func (s *Service) SetObserver(o ChannelObserver) { s.Observer = o }

func (s *Service) SetLeakNotifier(n LeakNotifier) { s.LeakNotify = n }

func (s *Service) SetFX(rates []entity.FXRate) { s.FXRates = rates }

func (s *Service) SetTenantCurrency(fn func(string) string) { s.TenantCurrency = fn }

func (s *Service) price(rec *entity.UsageRecord) {
	if item, ok := policy.FindPrice(s.Prices, rec.ModelAlias, rec.ChannelID); ok {
		rec.Currency = item.Currency
		if rec.Status == "success" {
			rec.SellMicro = policy.SellMicro(rec.PromptTokens, rec.CompletionTokens, item)
			rec.CostMicro = policy.CostMicro(rec.PromptTokens, rec.CompletionTokens, item)
		}
		billing := "USD"
		if s.TenantCurrency != nil {
			if c := s.TenantCurrency(rec.TenantID); c != "" {
				billing = c
			}
		}
		if rec.Status == "success" && rec.SellMicro != 0 && billing != "" && billing != item.Currency {
			if conv, fxID, ok := policy.ConvertMicro(rec.SellMicro, item.Currency, billing, s.FXRates, time.Now().UTC()); ok {
				rec.SellMicro = conv
				rec.Currency = billing
				rec.FxRateID = fxID
			}
		}
	} else if rec.Currency == "" {
		rec.Currency = "USD"
	}
}

func (s *Service) credential(ch entity.Channel) entity.ProviderCredential {
	n := int(s.keyRR.Add(1) - 1)
	return entity.ProviderCredential{BaseURL: ch.BaseURL, APIKey: ch.CredentialKey(n)}
}

func (s *Service) baseRec(p entity.Principal, requestID, model, channelID, status string, started time.Time) entity.UsageRecord {
	ms := int(time.Since(started).Milliseconds())
	if ms < 0 {
		ms = 0
	}
	return entity.UsageRecord{
		RequestID: requestID, TenantID: p.TenantID, ProjectID: p.ProjectID, KeyID: p.KeyID,
		ModelAlias: model, ChannelID: channelID, Status: status, UsageSource: "missing",
		CreatedAt: time.Now().UTC().Format(time.RFC3339), LatencyMs: ms,
	}
}

func (s *Service) scanLeak(p entity.Principal, requestID, text string) {
	if s.LeakNotify == nil || text == "" {
		return
	}
	kind, found := risk.FindSecretLeak(text)
	if !found {
		return
	}
	s.LeakNotify.Notify(entity.AlertEvent{
		Type: "key_leak_suspected", Severity: "critical",
		Message:  "model response may contain an API key pattern",
		TenantID: p.TenantID, KeyID: p.KeyID, Target: requestID,
		Meta: map[string]any{"pattern": kind},
	})
}

func (s *Service) orderChannels(p entity.Principal, model string) ([]entity.Channel, string, error) {
	strategy := "weight"
	if sr, ok := s.Router.(scopedRouter); ok {
		strategy = sr.StrategyFor(model, p.TenantID)
		ord, err := sr.OrderForAttemptScoped(model, p.TenantID)
		return ord, strategy, err
	}
	ord, err := s.Router.OrderForAttempt(model)
	return ord, strategy, err
}

func candidateIDs(order []entity.Channel) []string {
	ids := make([]string, 0, len(order))
	for _, c := range order {
		ids = append(ids, c.ID)
	}
	return ids
}

func (s *Service) Complete(ctx context.Context, p entity.Principal, requestID string, req entity.ChatRequest) (*Result, error) {
	started := time.Now()
	order, strategy, err := s.orderChannels(p, req.Model)
	if err != nil {
		return nil, err
	}
	cands := candidateIDs(order)

	var lastErr error
	for _, ch := range order {
		prov, err := s.Providers.Get(ch.Provider)
		if err != nil {
			lastErr = err
			continue
		}
		chatReq := req
		res, err := prov.Chat(ctx, s.credential(ch), &chatReq)
		if err != nil {
			lastErr = err
			if s.Observer != nil {
				s.Observer.ChannelFailed(ch.ID)
			}
			if se, ok := err.(StatusError); ok && policy.IsRetryableStatus(se.Status()) {
				continue
			}
			continue
		}
		rec := s.baseRec(p, requestID, req.Model, ch.ID, "success", started)
		if s.Observer != nil {
			s.Observer.ChannelOK(ch.ID, rec.LatencyMs)
		}
		if res.Usage != nil {
			rec.PromptTokens = res.Usage.PromptTokens
			rec.CompletionTokens = res.Usage.CompletionTokens
			rec.UsageSource = "upstream"
		}
		s.price(&rec)
		s.Meter.Emit(rec)
		var parts []string
		for _, c := range res.Choices {
			parts = append(parts, c.Message.Content)
		}
		s.scanLeak(p, requestID, strings.Join(parts, "\n"))
		return &Result{Response: res, ChannelID: ch.ID, Strategy: strategy, CandidateIDs: cands}, nil
	}

	chID := ""
	if len(order) > 0 {
		chID = order[len(order)-1].ID
	}
	rec := s.baseRec(p, requestID, req.Model, chID, "error", started)
	s.price(&rec)
	s.Meter.Emit(rec)
	if lastErr == nil {
		lastErr = errs.ErrUpstream
	}
	return nil, lastErr
}

func (s *Service) Stream(ctx context.Context, p entity.Principal, requestID string, req entity.ChatRequest) (*StreamResult, error) {
	started := time.Now()
	order, strategy, err := s.orderChannels(p, req.Model)
	if err != nil {
		return nil, err
	}
	cands := candidateIDs(order)
	estimate := EstimateTokens(req)
	var lastErr error
	for _, ch := range order {
		prov, err := s.Providers.Get(ch.Provider)
		if err != nil {
			lastErr = err
			continue
		}
		events, err := prov.ChatStream(ctx, s.credential(ch), &req)
		if err != nil {
			lastErr = err
			if s.Observer != nil {
				s.Observer.ChannelFailed(ch.ID)
			}
			if errors.Is(err, errs.ErrStreamUnsupported) {
				continue
			}
			if se, ok := err.(StatusError); ok && policy.IsRetryableStatus(se.Status()) {
				continue
			}
			continue
		}
		if s.Observer != nil {
			s.Observer.ChannelOK(ch.ID, int(time.Since(started).Milliseconds()))
		}
		out := make(chan entity.StreamEvent)
		go func(chID string, in <-chan entity.StreamEvent) {
			defer close(out)
			var usage *entity.Usage
			var contentBuf strings.Builder
			for ev := range in {
				if len(ev.Data) > 0 {
					if u := parseStreamUsage(ev.Data); u != nil {
						usage = u
					}
					contentBuf.WriteString(extractDeltaContent(ev.Data))
				}
				if ev.Done {
					rec := s.baseRec(p, requestID, req.Model, chID, "success", started)
					if usage != nil {
						rec.PromptTokens = usage.PromptTokens
						rec.CompletionTokens = usage.CompletionTokens
						rec.UsageSource = "upstream"
					} else {
						promptEst := estimate - defaultCompletionEstimate
						if promptEst < 1 {
							promptEst = 1
						}
						rec.PromptTokens = promptEst
						rec.CompletionTokens = defaultCompletionEstimate
						rec.UsageSource = "estimate"
					}
					s.price(&rec)
					s.Meter.Emit(rec)
					s.scanLeak(p, requestID, contentBuf.String())
				}
				out <- ev
			}
		}(ch.ID, events)
		return &StreamResult{Events: out, ChannelID: ch.ID, Strategy: strategy, CandidateIDs: cands}, nil
	}
	if lastErr == nil {
		lastErr = errs.ErrUpstream
	}
	return nil, lastErr
}

func extractDeltaContent(data []byte) string {
	var chunk struct {
		Choices []struct {
			Delta struct {
				Content string `json:"content"`
			} `json:"delta"`
		} `json:"choices"`
	}
	if json.Unmarshal(data, &chunk) != nil {
		return ""
	}
	var b strings.Builder
	for _, c := range chunk.Choices {
		b.WriteString(c.Delta.Content)
	}
	return b.String()
}

func parseStreamUsage(data []byte) *entity.Usage {
	var chunk struct {
		Usage *struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(data, &chunk); err != nil || chunk.Usage == nil {
		return nil
	}
	return &entity.Usage{
		PromptTokens:     chunk.Usage.PromptTokens,
		CompletionTokens: chunk.Usage.CompletionTokens,
		TotalTokens:      chunk.Usage.TotalTokens,
	}
}
