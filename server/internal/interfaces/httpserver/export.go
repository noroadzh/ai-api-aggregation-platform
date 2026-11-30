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
		"prompt_tokens", "completion_tokens", "status", "sell_micro", "currency",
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
			r.Currency,
		})
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		fmt.Fprintf(w, "\n#error,%s\n", err.Error())
	}
}
