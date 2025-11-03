package xmetric

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"testing"
)

func TestRegister(t *testing.T) {
	prometheus.Register(_metricServerDurationSeconds)
	prometheus.Register(_metricServerRequests)

	prometheus.Register(_metricClientDurationSeconds)
	prometheus.Register(_metricClientRequests)

	prometheus.Register(_metricMqDurationSeconds)
	prometheus.Register(_metricMqRequests)
}

func TestRegister2(t *testing.T) {
	//prometheus.Register(_metricServerDurationSeconds)
	//prometheus.Register(_metricClientDurationSeconds)
	//prometheus.MustRegister(_metricServerDurationSeconds)
	//prometheus.MustRegister(_metricClientDurationSeconds)

	prometheus.MustRegister(_metricServerDurationSeconds, _metricServerRequests)
	prometheus.MustRegister(_metricClientDurationSeconds, _metricClientRequests)
	prometheus.MustRegister(_metricMqDurationSeconds, _metricMqRequests)

}

func TestName(t *testing.T) {
	promauto.NewCounter(prometheus.CounterOpts{
		Name: "myapp_processed_ops_total",
		Help: "The total number of processed events",
	})

	promauto.NewCounter(prometheus.CounterOpts{
		Name: "myapp_processed_ops_total2",
		Help: "The total number of processed events",
	})
}
