package provider

import (
	"fmt"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
)

type Registry struct {
	byType map[string]port.Provider
}

func NewRegistry(providers ...port.Provider) *Registry {
	r := &Registry{byType: make(map[string]port.Provider, len(providers))}
	for _, p := range providers {
		r.byType[p.Type()] = p
	}
	return r
}

func (r *Registry) Get(providerType string) (port.Provider, error) {
	p, ok := r.byType[providerType]
	if !ok {
		return nil, fmt.Errorf("unknown provider type %q", providerType)
	}
	return p, nil
}
