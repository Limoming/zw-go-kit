package xmq

import (
	"context"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/stretchr/testify/assert"
	"testing"
)

func Test_SendMsg(t *testing.T) {

	producers, _ := NewProducer(&xconfig.Bootstrap{}, []middleware.Middleware{}, "hello")
	assert.NotNil(t, producers)
	msgId, err := producers.Send(context.Background(), "hello", "xx", &DemoMsg{
		Name: "pzs",
	}, 0)
	if err != nil {
		panic(err)
	}
	println(msgId)

}

func Test_SendSyncMsg(t *testing.T) {

	x := make(chan bool)

	producers, _ := NewProducer(&xconfig.Bootstrap{
		PubSub: &xconfig.PubSub{
			Client: &xconfig.Client{
				URL: "pulsar://pulsar.dev.cq:32765",
			},
		},
	}, []middleware.Middleware{}, "hello")
	assert.NotNil(t, producers)
	err := xlog.InitLogHelper("info")
	if err != nil {
		panic(err)
	}
	err = producers.SendSync(context.Background(), "hello", "xx", &DemoMsg{
		Name: "pzs",
	}, 0, func(msgId string, err error) {
		println(msgId, err)
		x <- true
	})
	if err != nil {
		panic(err)
	}

	_ = <-x
}

type DemoMsg struct {
	Name string `json:"name"`
}
