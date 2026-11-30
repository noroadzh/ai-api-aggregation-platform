package catalog

import "github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"

type Service struct {
	aliases []entity.ModelAlias
}

func New(aliases []entity.ModelAlias) *Service {
	return &Service{aliases: append([]entity.ModelAlias(nil), aliases...)}
}

func (s *Service) ListAliases() []entity.ModelAlias {
	return append([]entity.ModelAlias(nil), s.aliases...)
}

func (s *Service) Replace(aliases []entity.ModelAlias) {
	s.aliases = append([]entity.ModelAlias(nil), aliases...)
}
