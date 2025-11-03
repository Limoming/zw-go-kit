package xmq

import (
	"github.com/apache/pulsar-client-go/pulsar"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xmq/xpulsar"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"time"
)

func newClient(c *xconfig.PubSub) pulsar.Client {

	client, err := pulsar.NewClient(pulsar.ClientOptions{
		URL:                c.Client.URL,
		ConnectionTimeout:  30 * time.Second,
		OperationTimeout:   30 * time.Second,
		Logger:             xpulsar.NewLogger(xlog.LogLevel(), xlog.AddZapOption(zap.AddCallerSkip(5), zap.AddStacktrace(zapcore.DPanicLevel))),
		MetricsCardinality: pulsar.MetricsCardinalityTopic,
	})
	if err != nil {
		panic(err)
	}
	return client
}
