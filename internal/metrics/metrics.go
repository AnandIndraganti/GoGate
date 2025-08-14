package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	Registry   = prometheus.NewRegistry()
	ReqCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gateway_http_requests_total",
			Help: "Total number of proxied HTTP requests",
		},
		[]string{"upstream", "code"},
	)
	RateLimitBlocks = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "gateway_rate_limit_blocks_total",
			Help: "Total number of requests blocked by rate limiter",
		},
	)
	LatencyHist = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gateway_request_duration_seconds",
			Help:    "Time taken to proxy a request",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"upstream"},
	)
)

func init() {
	Registry.MustRegister(ReqCounter)
	Registry.MustRegister(RateLimitBlocks)
	Registry.MustRegister(LatencyHist)
}
