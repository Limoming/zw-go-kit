package xserver

import (
	"bytes"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/go-kratos/swagger-api/openapiv2"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"io"
	"io/ioutil"
	netHttp "net/http"
	"time"
)

func RequestDecoder(r *netHttp.Request, v interface{}) error {
	codec, ok := http.CodecForRequest(r, "Content-Type")
	if !ok {
		return errors.BadRequest("CODEC", r.Header.Get("Content-Type"))
	}
	data, err := io.ReadAll(r.Body)
	if err != nil {
		return errors.BadRequest("CODEC", err.Error())
	}
	if len(data) == 0 {
		return nil
	}
	r.GetBody = func() (io.ReadCloser, error) {
		return ioutil.NopCloser(bytes.NewReader(data)), nil
	}
	if err = codec.Unmarshal(data, v); err != nil {
		return errors.BadRequest("CODEC", err.Error())
	}
	return nil
}

func NewHTTPServer(c *xconfig.Bootstrap, inOpts []http.ServerOption, middlewares []middleware.Middleware, openapiHandlerOpts []openapiv2.HandlerOption) *http.Server {
	httpLogger := xlog.WrapZapLogger(xlog.LogLevel(), xlog.AddZapOption(zap.AddCallerSkip(3), zap.AddStacktrace(zapcore.DPanicLevel)))
	var opts []http.ServerOption
	opts = append(opts, inOpts...)
	opts = append(opts,
		// http.RequestDecoder(RequestDecoder),
		http.Middleware(
			middlewares...,
		),
		http.Logger(httpLogger),
	)

	if c.Server.Http.Network != "" {
		opts = append(opts, http.Network(c.Server.Http.Network))
	}
	if c.Server.Http.Addr != "" {
		opts = append(opts, http.Address(c.Server.Http.Addr))
	}
	if c.Server.Http.Timeout != nil {
		opts = append(opts, http.Timeout(time.Duration(*c.Server.Http.Timeout)*(time.Millisecond)))
	}

	srv := http.NewServer(opts...)
	srv.Handle("/metrics", promhttp.Handler())
	//将/q/路由放在最前匹配
	h := openapiv2.NewHandler(openapiHandlerOpts...)
	srv.HandlePrefix("/q/", h)
	return srv
}
