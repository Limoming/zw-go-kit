package xmetric

import (
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/robot"
	"github.com/prometheus/client_golang/prometheus"
	"strings"
	"sync"
	"time"
)

func Amount(name string, amount float64, tags ...string) {
	getCounter(name, tags...).Add(amount)
}
func One(name string, tags ...string) {
	getCounter(name, tags...).Inc()
}

func Time(name string, duration time.Duration, tags ...string) {
	getHistogram(name, tags...).Observe(duration.Seconds())
}

func Gauge(name string, number float64, tags ...string) {
	getGauge(name, tags...).Set(number)
}

var mtx sync.RWMutex
var counterMap = make(map[string]prometheus.Collector, 10)
var histogramMap = make(map[string]prometheus.Collector, 10)
var gaugeMap = make(map[string]prometheus.Collector, 10)

func getData(name string, tags []string, collectorMap map[string]prometheus.Collector, notFoundFunc func(constLabels prometheus.Labels) prometheus.Collector) (collector prometheus.Collector) {
	id := strings.Join(append([]string{name}, tags...), "_")
	if data, ok := collectorMap[id]; ok {
		return data
	}
	mtx.Lock()
	defer mtx.Unlock()
	if data, ok := collectorMap[id]; ok {
		return data
	}
	defer robot.Recover(fmt.Sprintf("Metric[%s]生成失败", name), func() {
		if collector == nil {
			collector = notFoundFunc(map[string]string{})
		}
	})
	constLabels := make(map[string]string, len(tags)/2)
	for i := 0; i < len(tags)/2; i++ {
		constLabels[tags[i*2]] = tags[i*2+1]
	}
	collector = notFoundFunc(constLabels)
	collectorMap[id] = collector
	prometheus.MustRegister(collector)
	return collector
}

func getCounter(name string, tags ...string) prometheus.Counter {
	return getData(name, tags, counterMap, func(constLabels prometheus.Labels) prometheus.Collector {
		return prometheus.NewCounter(prometheus.CounterOpts{
			Namespace:   "metric",
			Subsystem:   "counter",
			Name:        name,
			Help:        "",
			ConstLabels: constLabels,
		})
	}).(prometheus.Counter)
}
func getHistogram(name string, tags ...string) prometheus.Histogram {
	return getData(name, tags, histogramMap, func(constLabels prometheus.Labels) prometheus.Collector {
		return prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace:   "metric",
			Subsystem:   "time",
			Name:        name,
			Help:        "",
			ConstLabels: constLabels,
			Buckets:     DefBuckets,
		})
	}).(prometheus.Histogram)
}
func getGauge(name string, tags ...string) prometheus.Gauge {
	return getData(name, tags, gaugeMap, func(constLabels prometheus.Labels) prometheus.Collector {
		return prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace:   "metric",
			Subsystem:   "gauge",
			Name:        name,
			Help:        "",
			ConstLabels: constLabels,
		})
	}).(prometheus.Gauge)
}
