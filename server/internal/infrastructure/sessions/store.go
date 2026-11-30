package sessions

import (
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

// Store persists console/user sessions. Memory is default; Redis survives process restart.
type Store interface {
	Put(sess entity.Session) error
	Get(token string) (entity.Session, bool)
	Delete(token string) error
}
