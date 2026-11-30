package policy

import (
	"strings"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

// ConvertMicro converts amount from source to target currency using the rate effective at at.
// Returns converted micro amount and the fx_rate_id used. Same currency → passthrough, empty id.
func ConvertMicro(amount int64, source, target string, rates []entity.FXRate, at time.Time) (int64, string, bool) {
	source = strings.ToUpper(strings.TrimSpace(source))
	target = strings.ToUpper(strings.TrimSpace(target))
	if source == "" || target == "" || source == target {
		return amount, "", true
	}
	var best *entity.FXRate
	for i := range rates {
		r := &rates[i]
		if strings.ToUpper(r.Source) != source || strings.ToUpper(r.Target) != target {
			continue
		}
		if !r.EffectiveFrom.IsZero() && at.Before(r.EffectiveFrom) {
			continue
		}
		if !r.EffectiveTo.IsZero() && !at.Before(r.EffectiveTo) {
			continue
		}
		if best == nil || r.EffectiveFrom.After(best.EffectiveFrom) {
			best = r
		}
	}
	if best == nil || best.RateE6 <= 0 {
		return 0, "", false
	}
	// amount_target = amount_source * rate_e6 / 1_000_000 (half-up)
	converted := (amount*best.RateE6 + 500_000) / 1_000_000
	return converted, best.ID, true
}
