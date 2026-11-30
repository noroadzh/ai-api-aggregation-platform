package port

import "github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"

type AuditLog interface {
	Append(actor, action, target, digest string)
	List(limit int) []entity.AuditEntry
}
