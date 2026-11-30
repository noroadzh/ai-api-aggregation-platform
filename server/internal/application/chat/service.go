package chat

import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/policy"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
)

type StatusError interface {
	error
	Status() int
}

type Result struct {
	Response  *entity.ChatResponse
	ChannelID string
}

type StreamResult struct {
	Events    <-chan entity.StreamEvent
	ChannelID string
}

type ChannelObserver interface {
	ChannelFailed(channelID string)
	ChannelOK(channelID string)
}

type Service struct {
	Router         port.ChannelRouter
	Providers      port.ProviderRegistry
	Meter          port.UsageMeter
	Prices         entity.PriceBook
	FXRates        []entity.FXRate
	TenantCurrency func(tenantID string) string // billing currency; default USD
	Observer       ChannelObserver
	keyRR          atomic.Uint64
}

func New(router port.ChannelRouter, providers port.ProviderRegistry, meter port.UsageMeter, prices entity.PriceBook) *Service {
	return &Service{Router: router, Providers: providers, Meter: meter, Prices: prices}
}

func (s *Service) SetObserver(o ChannelObserver) { s.Observer = o }

func (s *Service) SetFX(rates []entity.FXRate) { s.FXRates = rates }

func (s *Service) SetTenantCurrency(fn func(string) string) { s.TenantCurrency = fn }

func (s *Service) price(rec *entity.UsageRecord) {
	if item, ok := policy.FindPrice(s.Prices, rec.ModelAlias); ok {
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

func (s *Service) baseRec(p entity.Principal, requestID, model, channelID, status string) entity.UsageRecord {
	return entity.UsageRecord{
		RequestID: requestID, TenantID: p.TenantID, ProjectID: p.ProjectID, KeyID: p.KeyID,
		ModelAlias: model, ChannelID: channelID, Status: status, UsageSource: "missing",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func (s *Service) Complete(ctx context.Context, p entity.Principal, requestID string, req entity.ChatRequest) (*Result, error) {
	order, err := s.Router.OrderForAttempt(req.Model)
	if err != nil {
		return nil, err
	}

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
		if s.Observer != nil {
			s.Observer.ChannelOK(ch.ID)
		}
		rec := s.baseRec(p, requestID, req.Model, ch.ID, "success")
		if res.Usage != nil {
			rec.PromptTokens = res.Usage.PromptTokens
			rec.CompletionTokens = res.Usage.CompletionTokens
			rec.UsageSource = "upstream"
		}
		s.price(&rec)
		s.Meter.Emit(rec)
		return &Result{Response: res, ChannelID: ch.ID}, nil
	}

	chID := ""
	if len(order) > 0 {
		chID = order[len(order)-1].ID
	}
	rec := s.baseRec(p, requestID, req.Model, chID, "error")
	s.price(&rec)
	s.Meter.Emit(rec)
	if lastErr == nil {
		lastErr = errs.ErrUpstream
	}
	return nil, lastErr
}

func (s *Service) Stream(ctx context.Context, p entity.Principal, requestID string, req entity.ChatRequest) (*StreamResult, error) {
	order, err := s.Router.OrderForAttempt(req.Model)
	if err != nil {
		return nil, err
	}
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
			s.Observer.ChannelOK(ch.ID)
		}
		out := make(chan entity.StreamEvent)
		go func(chID string, in <-chan entity.StreamEvent) {
			defer close(out)
			var usage *entity.Usage
			for ev := range in {
				if len(ev.Data) > 0 {
					if u := parseStreamUsage(ev.Data); u != nil {
						usage = u
					}
				}
				if ev.Done {
					rec := s.baseRec(p, requestID, req.Model, chID, "success")
					if usage != nil {
						rec.PromptTokens = usage.PromptTokens
						rec.CompletionTokens = usage.CompletionTokens
						rec.UsageSource = "upstream"
					} else {
						// B-07: no upstream usage → auditable estimate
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
				}
				out <- ev
			}
		}(ch.ID, events)
		return &StreamResult{Events: out, ChannelID: ch.ID}, nil
	}
	if lastErr == nil {
		lastErr = errs.ErrUpstream
	}
	return nil, lastErr
}

// parseStreamUsage extracts OpenAI-style usage from an SSE JSON chunk (B-07).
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
