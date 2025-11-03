package xserver

import (
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"time"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(c *xconfig.Bootstrap, middlewares []middleware.Middleware) *grpc.Server {

	grpcLogger := xlog.WrapZapLogger(xlog.LogLevel(), xlog.AddZapOption(zap.AddCallerSkip(3), zap.AddStacktrace(zapcore.DPanicLevel)))
	var opts = []grpc.ServerOption{
		grpc.Middleware(middlewares...),
		grpc.Logger(grpcLogger),
	}

	if c.Server.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Server.Grpc.Network))
	}
	if c.Server.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Server.Grpc.Addr))
	}
	if c.Server.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(time.Duration(*c.Server.Grpc.Timeout)*(time.Millisecond)))
	}
	srv := grpc.NewServer(opts...)
	return srv
}
