package xserver

import (
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xmq"
)

func NewIngester(c *xconfig.Bootstrap, serviceName xconstant.ServiceName, ms []middleware.Middleware) *xmq.Ingester {
	ingester := xmq.NewIngester(serviceName, c.PubSub, ms)
	return ingester
}
