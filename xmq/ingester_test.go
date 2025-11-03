package xmq

import (
	"context"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xmq/pubsub"
	"github.com/stretchr/testify/assert"
	"testing"
)

type HelloMsgHandler struct {
}

func (h *HelloMsgHandler) Handle(ctx context.Context, msg pubsub.EventMsg) error {
	println(string(msg.Payload()))
	return nil
}

func (h *HelloMsgHandler) WorkerNum() int {
	return 1
}

func TestNewIngester(t *testing.T) {
	ingester := NewIngester("test", &xconfig.PubSub{}, []middleware.Middleware{})
	assert.NotNil(t, ingester)
}

func TestIngester_Register(t *testing.T) {
	ingester := NewIngester("test", &xconfig.PubSub{
		Client: &xconfig.Client{URL: "pulsar://devmbp:6650"},
		Subs: &xconfig.Subs{
			"hello-world": {
				Topic:            "123",
				SubscriptionName: "hello",
				Name:             "consumer-1",
				WorkerNums:       10,
			},
		},
	}, []middleware.Middleware{})
	assert.NotNil(t, ingester)
	err := registerEvent(ingester, &HelloMsgHandler{}, xconstant.ServiceDemo, "consumer-1", 10, 0)
	if err != nil {
		panic(err)
	}
}

func TestIngester_Consumer(t *testing.T) {
	ingester := NewIngester("test", &xconfig.PubSub{
		Client: &xconfig.Client{URL: "pulsar://devmbp:6650"},
		Subs: &xconfig.Subs{
			"hello-world": {
				Topic:            "123",
				SubscriptionName: "hello",
				Name:             "consumer-1",
				WorkerNums:       10,
			},
		},
	}, []middleware.Middleware{})
	assert.NotNil(t, ingester)
	err := registerEvent(ingester, &HelloMsgHandler{}, xconstant.ServiceDemo, "consumer-1", 10, 0)
	if err != nil {
		panic(err)
	}
	err = ingester.Start(context.Background())
	if err != nil {
		panic(err)
	}
	var ch chan struct{}
	ch <- struct{}{}
}
