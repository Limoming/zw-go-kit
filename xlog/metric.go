package xlog

import "github.com/prometheus/client_golang/prometheus"

var (
	_metricFluentRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "fluentd",
		Subsystem: "requests",
		Name:      "total",
		Help:      "The total number of sending fluentd log requests",
	}, []string{"tag"})

	_metricFluentErrorRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "fluentd",
		Subsystem: "requests",
		Name:      "errors",
		Help:      "The total number of sending fluentd log requests",
	}, []string{"tag", "error"})
)

func init() {
	prometheus.MustRegister(_metricFluentRequests, _metricFluentErrorRequests)
}
