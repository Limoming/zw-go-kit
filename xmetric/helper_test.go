package xmetric

import (
	"bytes"
	"fmt"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"
	"testing"
	"time"
)

func TestAmount(t *testing.T) {
	Server()
	Amount("test", 1, "x1", "2")
	Amount("test", 1, "x1", "2")
	Amount("test", 1, "x1", "2")
	Amount("test", 1, "x1", "2")
	Amount("test", 1, "x1", "2")
	Amount("test", 1, "x1", "2")
	Amount("test2", 2, "x1", "2")
	Time("test", time.Second*1, "x1", "2")
	Time("test", time.Second*6, "x1", "2")
	Time("test", time.Second*3, "x1", "2")
	Time("test", time.Second*1, "x1", "2")
	Time("test", time.Second*8, "x1", "2")
	Time("test", time.Second*1, "x1", "2")
	Time("test2", time.Second*1, "x1", "2")
	Gauge("test", 111, "x1", "2")
	Gauge("test", 111, "x1", "2")
	Gauge("test", 1222, "x1", "2")
	Gauge("test", 2323, "x1", "2")
	Gauge("test", 1, "x1", "2")
	Gauge("test", 2, "x1", "2")
	Gauge("test2", 3, "x1", "2")

	gather, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		return
	}
	x := bytes.NewBufferString("")
	enc := expfmt.NewEncoder(x, expfmt.FmtText)
	for _, family := range gather {
		_ = enc.Encode(family)
	}
	fmt.Println(x)
}
