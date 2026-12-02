package routing

import (
	"math/rand"
	"sort"
	"strings"
	"sync"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
)

// Weights for score strategy (概设公式). Zero fields get defaults in ScoreWeights.normalized.
type ScoreWeights struct {
	Cost     float64 `json:"w_cost"`
	Latency  float64 `json:"w_latency"`
	Success  float64 `json:"w_success"`
	Priority float64 `json:"w_priority"`
}

func (w ScoreWeights) normalized() ScoreWeights {
	out := w
	if out.Cost == 0 && out.Latency == 0 && out.Success == 0 && out.Priority == 0 {
		return ScoreWeights{Cost: 1, Latency: 1, Success: 1, Priority: 0.5}
	}
	return out
}

type Router struct {
	mu               sync.RWMutex
	aliases          map[string][]string
	channels         map[string]entity.Channel
	rand             *rand.Rand
	health           *Health
	strategy         string // weight | cost | stability | hybrid | score
	aliasStrategies  map[string]string
	tenantStrategies map[string]string
	weights          ScoreWeights
}

func New(aliases []entity.ModelAlias, channels []entity.Channel, r *rand.Rand) *Router {
	if r == nil {
		r = rand.New(rand.NewSource(1))
	}
	am := make(map[string][]string, len(aliases))
	for _, a := range aliases {
		am[a.Alias] = append([]string(nil), a.Channels...)
	}
	cm := make(map[string]entity.Channel, len(channels))
	for _, c := range channels {
		cm[c.ID] = c
	}
	return &Router{
		aliases: am, channels: cm, rand: r,
		aliasStrategies:  make(map[string]string),
		tenantStrategies: make(map[string]string),
	}
}

func (r *Router) SetHealth(h *Health) { r.health = h }

func normalizeStrategy(s string) string {
	switch s {
	case "cost", "stability", "hybrid", "weight", "score":
		return s
	default:
		return "weight"
	}
}

func (r *Router) SetWeights(w ScoreWeights) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.weights = w
}

func (r *Router) Weights() ScoreWeights {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.weights.normalized()
}

func (r *Router) SetStrategy(s string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.strategy = normalizeStrategy(s)
}

func (r *Router) Strategy() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r == nil || r.strategy == "" {
		return "weight"
	}
	return r.strategy
}

func (r *Router) SetScopedStrategies(alias, tenant map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.aliasStrategies = normalizeStrategyMap(alias)
	r.tenantStrategies = normalizeStrategyMap(tenant)
}

func normalizeStrategyMap(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		out[k] = normalizeStrategy(v)
	}
	return out
}

func (r *Router) ScopedStrategies() (alias, tenant map[string]string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	alias = make(map[string]string, len(r.aliasStrategies))
	for k, v := range r.aliasStrategies {
		alias[k] = v
	}
	tenant = make(map[string]string, len(r.tenantStrategies))
	for k, v := range r.tenantStrategies {
		tenant[k] = v
	}
	return alias, tenant
}

// StrategyFor resolves alias → tenant → global.
func (r *Router) StrategyFor(model, tenantID string) string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if s, ok := r.aliasStrategies[model]; ok && s != "" {
		return s
	}
	if s, ok := r.tenantStrategies[tenantID]; ok && s != "" {
		return s
	}
	if r.strategy == "" {
		return "weight"
	}
	return r.strategy
}

func (r *Router) Replace(aliases []entity.ModelAlias, channels []entity.Channel) {
	am := make(map[string][]string, len(aliases))
	for _, a := range aliases {
		am[a.Alias] = append([]string(nil), a.Channels...)
	}
	cm := make(map[string]entity.Channel, len(channels))
	for _, c := range channels {
		cm[c.ID] = c
	}
	r.mu.Lock()
	r.aliases = am
	r.channels = cm
	r.mu.Unlock()
}

func (r *Router) Candidates(model string) ([]entity.Channel, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids, ok := r.aliases[model]
	if !ok {
		return nil, errs.ErrInvalidModel
	}
	var out []entity.Channel
	var skippedOpen int
	for _, id := range ids {
		c, ok := r.channels[id]
		if !ok || !c.Enabled {
			continue
		}
		if r.health != nil && r.health.Open(id) {
			skippedOpen++
			continue
		}
		out = append(out, c)
	}
	if len(out) == 0 {
		if skippedOpen > 0 {
			for _, id := range ids {
				c, ok := r.channels[id]
				if !ok || !c.Enabled {
					continue
				}
				out = append(out, c)
			}
		}
		if len(out) == 0 {
			return nil, errs.ErrNoAvailableChannel
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Priority == out[j].Priority {
			return out[i].ID < out[j].ID
		}
		return out[i].Priority > out[j].Priority
	})
	return out, nil
}

func (r *Router) OrderForAttempt(model string) ([]entity.Channel, error) {
	return r.OrderForAttemptScoped(model, "")
}

func (r *Router) OrderForAttemptScoped(model, tenantID string) ([]entity.Channel, error) {
	cands, err := r.Candidates(model)
	if err != nil {
		return nil, err
	}
	strategy := r.StrategyFor(model, tenantID)
	var ordered []entity.Channel
	i := 0
	for i < len(cands) {
		p := cands[i].Priority
		j := i
		for j < len(cands) && cands[j].Priority == p {
			j++
		}
		band := append([]entity.Channel(nil), cands[i:j]...)
		sort.SliceStable(band, func(a, b int) bool {
			return entity.GroupRank(band[a].Group) < entity.GroupRank(band[b].Group)
		})
		g := 0
		for g < len(band) {
			gr := entity.GroupRank(band[g].Group)
			h := g
			for h < len(band) && entity.GroupRank(band[h].Group) == gr {
				h++
			}
			slice := append([]entity.Channel(nil), band[g:h]...)
			switch strategy {
			case "cost":
				ordered = append(ordered, r.sortByCost(slice)...)
			case "stability":
				ordered = append(ordered, r.sortByStability(slice)...)
			case "hybrid":
				ordered = append(ordered, r.sortByHybrid(slice)...)
			case "score":
				ordered = append(ordered, r.sortByScore(slice)...)
			default:
				ordered = append(ordered, r.weightedShuffle(slice)...)
			}
			g = h
		}
		i = j
	}
	return ordered, nil
}

func (r *Router) sortByCost(group []entity.Channel) []entity.Channel {
	out := append([]entity.Channel(nil), group...)
	sort.SliceStable(out, func(i, j int) bool {
		ci := out[i].CostPromptMicroPer1K + out[i].CostCompletionMicroPer1K
		cj := out[j].CostPromptMicroPer1K + out[j].CostCompletionMicroPer1K
		if ci == 0 {
			ci = 1 << 30
		}
		if cj == 0 {
			cj = 1 << 30
		}
		return ci < cj
	})
	return out
}

func (r *Router) sortByStability(group []entity.Channel) []entity.Channel {
	out := append([]entity.Channel(nil), group...)
	sort.SliceStable(out, func(i, j int) bool {
		oi := r.health != nil && r.health.Open(out[i].ID)
		oj := r.health != nil && r.health.Open(out[j].ID)
		if oi != oj {
			return !oi && oj
		}
		si, sj := float64(-1), float64(-1)
		if r.health != nil {
			si, sj = r.health.SuccessRate(out[i].ID), r.health.SuccessRate(out[j].ID)
		}
		if si >= 0 && sj >= 0 && si != sj {
			return si > sj
		}
		if si >= 0 && sj < 0 {
			return true
		}
		if sj >= 0 && si < 0 {
			return false
		}
		li, lj := float64(0), float64(0)
		if r.health != nil {
			li, lj = r.health.LatencyMs(out[i].ID), r.health.LatencyMs(out[j].ID)
		}
		if li > 0 && lj > 0 && li != lj {
			return li < lj
		}
		if li > 0 && lj == 0 {
			return true
		}
		if lj > 0 && li == 0 {
			return false
		}
		return out[i].Priority > out[j].Priority
	})
	return out
}

func (r *Router) sortByHybrid(group []entity.Channel) []entity.Channel {
	stable := r.sortByStability(group)
	return r.sortByCost(stable)
}

func (r *Router) channelScore(c entity.Channel, w ScoreWeights) float64 {
	cost := float64(c.CostPromptMicroPer1K + c.CostCompletionMicroPer1K)
	costScore := 1.0
	if cost > 0 {
		costScore = 1.0 / (1.0 + cost/1_000_000.0)
	}
	latencyScore := 0.5
	successScore := 0.5
	if r.health != nil {
		if ms := r.health.LatencyMs(c.ID); ms > 0 {
			latencyScore = 1.0 / (1.0 + ms/1000.0)
		}
		if sr := r.health.SuccessRate(c.ID); sr >= 0 {
			successScore = sr
		}
		if r.health.Open(c.ID) {
			successScore *= 0.1
		}
	}
	priorityScore := float64(c.Priority) / 100.0
	if priorityScore > 1 {
		priorityScore = 1
	}
	return w.Cost*costScore + w.Latency*latencyScore + w.Success*successScore + w.Priority*priorityScore
}

func (r *Router) sortByScore(group []entity.Channel) []entity.Channel {
	w := r.Weights()
	out := append([]entity.Channel(nil), group...)
	sort.SliceStable(out, func(i, j int) bool {
		return r.channelScore(out[i], w) > r.channelScore(out[j], w)
	})
	return out
}

func (r *Router) weightedShuffle(group []entity.Channel) []entity.Channel {
	remaining := append([]entity.Channel(nil), group...)
	var out []entity.Channel
	for len(remaining) > 0 {
		total := 0
		for _, c := range remaining {
			w := c.Weight
			if w <= 0 {
				w = 1
			}
			total += w
		}
		n := r.rand.Intn(total)
		acc := 0
		idx := 0
		for i, c := range remaining {
			w := c.Weight
			if w <= 0 {
				w = 1
			}
			acc += w
			if n < acc {
				idx = i
				break
			}
		}
		out = append(out, remaining[idx])
		remaining = append(remaining[:idx], remaining[idx+1:]...)
	}
	return out
}

func IsRetryableStatus(code int) bool {
	return code >= 500 || code == 429
}
