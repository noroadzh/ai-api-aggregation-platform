package chat

import (
	"context"
	"errors"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/policy"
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

type Service struct {
	Router    port.ChannelRouter
	Providers port.ProviderRegistry
	Meter     port.UsageMeter
}

func New(router port.ChannelRouter, providers port.ProviderRegistry, meter port.UsageMeter) *Service {
	return &Service{Router: router, Providers: providers, Meter: meter}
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
		res, err := prov.Chat(ctx, entity.ProviderCredential{BaseURL: ch.BaseURL, APIKey: ch.APIKey}, &chatReq)
		if err != nil {
			lastErr = err
			if se, ok := err.(StatusError); ok && policy.IsRetryableStatus(se.Status()) {
				continue
			}
			continue
		}
		rec := entity.UsageRecord{
			RequestID: requestID, TenantID: p.TenantID, KeyID: p.KeyID,
			ModelAlias: req.Model, ChannelID: ch.ID, Status: "success", UsageSource: "missing",
		}
		if res.Usage != nil {
			rec.PromptTokens = res.Usage.PromptTokens
			rec.CompletionTokens = res.Usage.CompletionTokens
			rec.UsageSource = "upstream"
		}
		s.Meter.Emit(rec)
		return &Result{Response: res, ChannelID: ch.ID}, nil
	}

	chID := ""
	if len(order) > 0 {
		chID = order[len(order)-1].ID
	}
	s.Meter.Emit(entity.UsageRecord{
		RequestID: requestID, TenantID: p.TenantID, KeyID: p.KeyID,
		ModelAlias: req.Model, ChannelID: chID, Status: "error", UsageSource: "missing",
	})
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
	var lastErr error
	for _, ch := range order {
		prov, err := s.Providers.Get(ch.Provider)
		if err != nil {
			lastErr = err
			continue
		}
		events, err := prov.ChatStream(ctx, entity.ProviderCredential{BaseURL: ch.BaseURL, APIKey: ch.APIKey}, &req)
		if err != nil {
			lastErr = err
			if errors.Is(err, errs.ErrStreamUnsupported) {
				continue
			}
			if se, ok := err.(StatusError); ok && policy.IsRetryableStatus(se.Status()) {
				continue
			}
			continue
		}
		// wrap channel to emit meter on done
		out := make(chan entity.StreamEvent)
		go func(chID string, in <-chan entity.StreamEvent) {
			defer close(out)
			for ev := range in {
				if ev.Done {
					s.Meter.Emit(entity.UsageRecord{
						RequestID: requestID, TenantID: p.TenantID, KeyID: p.KeyID,
						ModelAlias: req.Model, ChannelID: chID, Status: "success", UsageSource: "missing",
					})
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
