package port

import "github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"

type Alerter interface {
	Notify(ev entity.AlertEvent)
}
