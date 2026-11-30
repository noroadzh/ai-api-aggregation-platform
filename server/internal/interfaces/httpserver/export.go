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
		"request_id", "tenant_id", "project_id", "key_id", "model_alias", "channel_id",
		"prompt_tokens", "completion_tokens", "status", "usage_source", "sell_micro", "cost_micro", "currency", "fx_rate_id", "created_at", "latency_ms",
	})
	for _, r := range rows {
		_ = cw.Write([]string{
			r.RequestID,
			r.TenantID,
			r.ProjectID,
			r.KeyID,
			r.ModelAlias,
			r.ChannelID,
			strconv.Itoa(r.PromptTokens),
			strconv.Itoa(r.CompletionTokens),
			r.Status,
			r.UsageSource,
			strconv.FormatInt(r.SellMicro, 10),
			strconv.FormatInt(r.CostMicro, 10),
			r.Currency,
			r.FxRateID,
			r.CreatedAt,
			strconv.Itoa(r.LatencyMs),
		})
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		fmt.Fprintf(w, "\n#error,%s\n", err.Error())
	}
}

func (s *Server) handleSettlementExport(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	rows := s.Meter.List("")
	type agg struct {
		prompt, completion int
		cost, sell         int64
		n                  int
	}
	byCh := map[string]*agg{}
	for _, row := range rows {
		if period != "" && row.CreatedAt != "" && len(row.CreatedAt) >= 7 && row.CreatedAt[:7] != period {
			continue
		}
		id := row.ChannelID
		if id == "" {
			id = "unknown"
		}
		a := byCh[id]
		if a == nil {
			a = &agg{}
			byCh[id] = a
		}
		a.prompt += row.PromptTokens
		a.completion += row.CompletionTokens
		a.cost += row.CostMicro
		a.sell += row.SellMicro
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

func (s *Server) handleCostByProjectExport(w http.ResponseWriter, r *http.Request) {
	s.writeCostByProjectCSV(w, "", r.URL.Query().Get("period"))
}

func (s *Server) handleTenantCostByProjectExport(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	s.writeCostByProjectCSV(w, sess.TenantID, r.URL.Query().Get("period"))
}

func (s *Server) writeCostByProjectCSV(w http.ResponseWriter, tenantID, period string) {
	rows := s.Meter.List(tenantID)
	type agg struct {
		prompt, completion int
		cost, sell         int64
		n                  int
	}
	byP := map[string]*agg{}
	for _, row := range rows {
		if period != "" && row.CreatedAt != "" && len(row.CreatedAt) >= 7 && row.CreatedAt[:7] != period {
			continue
		}
		id := row.ProjectID
		if id == "" {
			id = "(none)"
		}
		a := byP[id]
		if a == nil {
			a = &agg{}
			byP[id] = a
		}
		a.prompt += row.PromptTokens
		a.completion += row.CompletionTokens
		a.cost += row.CostMicro
		a.sell += row.SellMicro
		a.n++
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="cost-by-project.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"project_id", "requests", "prompt_tokens", "completion_tokens", "cost_micro", "sell_micro"})
	for id, a := range byP {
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

func (s *Server) handleCostByDepartmentExport(w http.ResponseWriter, r *http.Request) {
	s.writeCostByDepartmentCSV(w, "", r.URL.Query().Get("period"))
}

func (s *Server) handleTenantCostByDepartmentExport(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	s.writeCostByDepartmentCSV(w, sess.TenantID, r.URL.Query().Get("period"))
}

func (s *Server) writeCostByDepartmentCSV(w http.ResponseWriter, tenantID, period string) {
	rows := s.Meter.List(tenantID)
	projDept := map[string]string{}
	if s.Ctrl != nil && s.Ctrl.Store != nil {
		for _, p := range s.Ctrl.Store.ListProjects(tenantID, "") {
			if p.DepartmentID != "" {
				projDept[p.ID] = p.DepartmentID
			}
		}
	}
	type agg struct {
		prompt, completion int
		cost, sell         int64
		n                  int
	}
	byD := map[string]*agg{}
	for _, row := range rows {
		if period != "" && row.CreatedAt != "" && len(row.CreatedAt) >= 7 && row.CreatedAt[:7] != period {
			continue
		}
		id := projDept[row.ProjectID]
		if id == "" {
			id = "(none)"
		}
		a := byD[id]
		if a == nil {
			a = &agg{}
			byD[id] = a
		}
		a.prompt += row.PromptTokens
		a.completion += row.CompletionTokens
		a.cost += row.CostMicro
		a.sell += row.SellMicro
		a.n++
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="cost-by-department.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"department_id", "requests", "prompt_tokens", "completion_tokens", "cost_micro", "sell_micro"})
	for id, a := range byD {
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
