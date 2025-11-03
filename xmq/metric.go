package xmq

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	_workersCountTotal = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "mq",
		Subsystem: "workers",
		Name:      "count_total",
		Help:      "当前worker数量",
	}, []string{"topic"})

	_workerMsgCountTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "mq",
		Subsystem: "msg",
		Name:      "count_total",
		Help:      "当前worker消费消息数量",
	}, []string{"topic", "worker_id"})
)

func init() {
	prometheus.MustRegister(_workersCountTotal, _workerMsgCountTotal)
}
