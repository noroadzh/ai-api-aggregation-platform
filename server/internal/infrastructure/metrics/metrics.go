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
	ChannelRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "aigw_channel_requests_total",
		Help: "Upstream channel attempts by result (availability = ok/(ok+fail))",
	}, []string{"channel_id", "result"})
	ChatDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "aigw_chat_duration_seconds",
		Help:    "Chat completion latency (gateway observed)",
		Buckets: []float64{0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30},
	})
	TTFT = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "aigw_ttft_seconds",
		Help:    "Time to first stream token (gateway observed)",
		Buckets: []float64{0.05, 0.1, 0.25, 0.5, 1, 2, 5, 10},
	})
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
	ChannelRequests.WithLabelValues(channelID, "fail").Inc()
}

func IncChannelOK(channelID string) {
	if channelID == "" {
		channelID = "unknown"
	}
	ChannelRequests.WithLabelValues(channelID, "ok").Inc()
}

func ObserveChatDuration(seconds float64) {
	if seconds < 0 {
		return
	}
	ChatDuration.Observe(seconds)
}

func ObserveTTFT(seconds float64) {
	if seconds < 0 {
		return
	}
	TTFT.Observe(seconds)
}
