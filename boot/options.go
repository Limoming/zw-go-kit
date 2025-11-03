package boot

import (
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/go-kratos/swagger-api/openapiv2"
)

type HttpServerConfigOption func(*httpServerConfig)

type httpServerConfig struct {
	middlewareFunc     func([]middleware.Middleware) []middleware.Middleware
	opts               []http.ServerOption
	openapiHandlerOpts []openapiv2.HandlerOption
}

func HttpMiddlewareFunc(f func([]middleware.Middleware) []middleware.Middleware) HttpServerConfigOption {
	return func(o *httpServerConfig) {
		o.middlewareFunc = f
	}
}

func HttpServerOption(opts ...http.ServerOption) HttpServerConfigOption {
	return func(o *httpServerConfig) {
		o.opts = append(o.opts, opts...)
	}
}
func HttpOpenapiHandlerOpts(opts ...openapiv2.HandlerOption) HttpServerConfigOption {
	return func(o *httpServerConfig) {
		o.openapiHandlerOpts = append(o.openapiHandlerOpts, opts...)
	}
}
