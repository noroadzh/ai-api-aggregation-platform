package httpserver

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
)

func (s *Server) writeUsageCSV(w http.ResponseWriter, tenantID string) {
	rows := s.Meter.List(tenantID)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="usage-export.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{
		"request_id", "tenant_id", "key_id", "model_alias", "channel_id",
		"prompt_tokens", "completion_tokens", "status", "sell_micro", "cost_micro", "currency", "fx_rate_id",
	})
	for _, r := range rows {
		_ = cw.Write([]string{
			r.RequestID,
			r.TenantID,
			r.KeyID,
			r.ModelAlias,
			r.ChannelID,
			strconv.Itoa(r.PromptTokens),
			strconv.Itoa(r.CompletionTokens),
			r.Status,
			strconv.FormatInt(r.SellMicro, 10),
			strconv.FormatInt(r.CostMicro, 10),
			r.Currency,
			r.FxRateID,
		})
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		fmt.Fprintf(w, "\n#error,%s\n", err.Error())
	}
}

func (s *Server) handleSettlementExport(w http.ResponseWriter, _ *http.Request) {
	rows := s.Meter.List("")
	type agg struct {
		prompt, completion int
		cost, sell         int64
		n                  int
	}
	byCh := map[string]*agg{}
	for _, r := range rows {
		id := r.ChannelID
		if id == "" {
			id = "unknown"
		}
		a := byCh[id]
		if a == nil {
			a = &agg{}
			byCh[id] = a
		}
		a.prompt += r.PromptTokens
		a.completion += r.CompletionTokens
		a.cost += r.CostMicro
		a.sell += r.SellMicro
		a.n++
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="settlement-by-channel.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"channel_id", "requests", "prompt_tokens", "completion_tokens", "cost_micro", "sell_micro"})
	for id, a := range byCh {
		_ = cw.Write([]string{
			id,
			strconv.Itoa(a.n),
			strconv.Itoa(a.prompt),
			strconv.Itoa(a.completion),
			strconv.FormatInt(a.cost, 10),
			strconv.FormatInt(a.sell, 10),
		})
	}
	cw.Flush()
}
