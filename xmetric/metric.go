package xmetric

import (
	prom "github.com/go-kratos/kratos/contrib/metrics/prometheus/v2"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/metrics"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

var DefBuckets = []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10}

var (
	// 定义Server度量
	serverOnce                   sync.Once
	_metricServerDurationSeconds = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "server",
		Subsystem: "requests",
		Name:      "duration_sec",
		Help:      "server requests duration(sec).",
		Buckets:   DefBuckets,
	}, []string{"kind", "operation"})
	_metricServerRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "server",
		Subsystem: "requests",
		Name:      "code_total",
		Help:      "The total number of processed requests",
	}, []string{"kind", "operation", "code", "reason"})

	// 定义客户端
	clientOnce                   sync.Once
	_metricClientDurationSeconds = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "client",
		Subsystem: "requests",
		Name:      "duration_sec",
		Help:      "client requests duration(sec).",
		Buckets:   DefBuckets,
	}, []string{"kind", "operation"})
	_metricClientRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "client",
		Subsystem: "requests",
		Name:      "code_total",
		Help:      "The total number of processed requests",
	}, []string{"kind", "operation", "code", "reason"})

	// 定义MQ
	mqOnce                   sync.Once
	_metricMqDurationSeconds = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "mq",
		Subsystem: "requests",
		Name:      "duration_sec",
		Help:      "mq requests duration(sec).",
		Buckets:   DefBuckets,
	}, []string{"kind", "operation"})

	_metricMqRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "mq",
		Subsystem: "requests",
		Name:      "code_total",
		Help:      "The total number of processed requests",
	}, []string{"kind", "operation", "code", "reason"})

	_mqMetricSeconds = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "mq",
		Subsystem: "requests",
		Name:      "duration_sec",
		Help:      "server requests duration(sec).",
		Buckets:   DefBuckets,
	}, []string{"kind", "operation"})
)

func Server(opts ...metrics.Option) middleware.Middleware {
	serverOnce.Do(func() {
		prometheus.MustRegister(_metricServerDurationSeconds, _metricServerRequests)
	})
	return metrics.Server(
		metrics.WithRequests(prom.NewCounter(_metricServerRequests)),
		metrics.WithSeconds(prom.NewHistogram(_metricServerDurationSeconds)),
	)
}

func MqSub() middleware.Middleware {
	mqOnce.Do(func() {
		prometheus.MustRegister(_metricMqDurationSeconds, _metricMqRequests)
	})
	return metrics.Server(
		metrics.WithRequests(prom.NewCounter(_metricMqRequests)),
		metrics.WithSeconds(prom.NewHistogram(_metricMqDurationSeconds)),
	)
}

func Client(opts ...metrics.Option) middleware.Middleware {
	clientOnce.Do(func() {
		prometheus.MustRegister(_metricClientDurationSeconds, _metricClientRequests)
	})
	return metrics.Client(
		metrics.WithRequests(prom.NewCounter(_metricClientRequests)),
		metrics.WithSeconds(prom.NewHistogram(_metricClientDurationSeconds)),
	)
}
