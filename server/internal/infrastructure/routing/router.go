package routing

import (
	"math/rand"
	"sort"
	"sync"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
)

type Router struct {
	mu       sync.RWMutex
	aliases  map[string][]string
	channels map[string]entity.Channel
	rand     *rand.Rand
	health   *Health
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
	return &Router{aliases: am, channels: cm, rand: r}
}

func (r *Router) SetHealth(h *Health) { r.health = h }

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
		// If all candidates are circuit-open, fall back to enabled channels so traffic can recover.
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
	cands, err := r.Candidates(model)
	if err != nil {
		return nil, err
	}
	var ordered []entity.Channel
	i := 0
	for i < len(cands) {
		p := cands[i].Priority
		j := i
		for j < len(cands) && cands[j].Priority == p {
			j++
		}
		group := append([]entity.Channel(nil), cands[i:j]...)
		ordered = append(ordered, r.weightedShuffle(group)...)
		i = j
	}
	return ordered, nil
}

func (r *Router) weightedShuffle(group []entity.Channel) []entity.Channel {
	remaining := append([]entity.Channel(nil), group...)
	var out []entity.Channel
	for len(remaining) > 0 {
		total := 0
		for _, c := range remaining {
			total += c.Weight
		}
		n := r.rand.Intn(total)
		acc := 0
		idx := 0
		for i, c := range remaining {
			acc += c.Weight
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
