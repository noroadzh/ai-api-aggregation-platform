package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	ChatRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "aigw_chat_requests_total",
		Help: "Chat completion requests",
	}, []string{"status"})
	ChannelFailures = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "aigw_channel_failures_total",
		Help: "Upstream channel failures during failover",
	}, []string{"channel_id"})
)

func Handler() http.Handler {
	return promhttp.Handler()
}

func IncChat(status string) {
	ChatRequests.WithLabelValues(status).Inc()
}

func IncChannelFail(channelID string) {
	if channelID == "" {
		channelID = "unknown"
	}
	ChannelFailures.WithLabelValues(channelID).Inc()
}
