package port

import (
	"context"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

type Authenticator interface {
	AuthenticateBearer(header string) (entity.Principal, error)
}

type ChannelRouter interface {
	OrderForAttempt(model string) ([]entity.Channel, error)
}

type Provider interface {
	Type() string
	Chat(ctx context.Context, cred entity.ProviderCredential, req *entity.ChatRequest) (*entity.ChatResponse, error)
	ChatStream(ctx context.Context, cred entity.ProviderCredential, req *entity.ChatRequest) (<-chan entity.StreamEvent, error)
}

type ProviderRegistry interface {
	Get(providerType string) (Provider, error)
}

type UsageMeter interface {
	Emit(r entity.UsageRecord)
	Get(requestID string) (entity.UsageRecord, bool)
	List(tenantID string) []entity.UsageRecord
}

type KeyRegistrar interface {
	Register(id, tenantID, plain, prefix string)
	Revoke(id string)
}

type ModelCatalog interface {
	ListAliases() []entity.ModelAlias
}
