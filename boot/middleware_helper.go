package boot

import (
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/infinitas-plus/zw-go-kit/internal/xstore"
	"github.com/infinitas-plus/zw-go-kit/robot"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xi18n"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xmetric"
)

func grpcMiddleware(c *xconfig.Bootstrap, serviceName xconstant.ServiceName, out []middleware.Middleware) []middleware.Middleware {
	var middlewares []middleware.Middleware
	middlewares = append(middlewares,
		recoveryMiddleware(serviceName),
		xstore.MiddlewareStore(),
		xlog.MiddlewareMDCLogger(),
		tracing.Server(),
		xmetric.Server(),
		metadata.Server(metadata.WithPropagatedPrefix("x-")),
	)
	if c.Server.EnableReqLog {
		middlewares = append(middlewares, serverLogMiddleware())
	}
	if !xenv.Local() {
		middlewares = append(middlewares, robot.MiddlewareFunc(serviceName))
	}
	middlewares = append(middlewares,
		xlog.MiddlewareErrStack(),
		xerror.Middleware(),
		xi18n.Middleware(),
		validate.Validator(),
	)

	return append(middlewares, out...)
}

func httpMiddleware(c *xconfig.Bootstrap, serviceName xconstant.ServiceName) []middleware.Middleware {
	var middlewares []middleware.Middleware
	middlewares = append(middlewares,
		recoveryMiddleware(serviceName),
		xstore.MiddlewareStore(),
		xlog.MiddlewareMDCLogger(),
		tracing.Server(),
		xmetric.Server(),
		metadata.Server(metadata.WithPropagatedPrefix("x-")),
	)
	if c.Server.EnableReqLog {
		middlewares = append(middlewares, serverLogMiddleware())
	}
	if !xenv.Local() {
		middlewares = append(middlewares, robot.MiddlewareFunc(serviceName))
	}
	middlewares = append(middlewares,
		xlog.MiddlewareErrStack(),
		xerror.Middleware(),
		xi18n.Middleware(),
		validate.Validator(),
	)

	return middlewares
}
func testServerMiddleware(c *xconfig.Bootstrap, serviceName xconstant.ServiceName, out []middleware.Middleware) []middleware.Middleware {
	middlewares := []middleware.Middleware{
		recoveryMiddleware(serviceName),
		xstore.MiddlewareStore(),
		xlog.MiddlewareMDCLogger(),
		tracing.Server(),
		xmetric.Server(),
		metadata.Server(metadata.WithPropagatedPrefix("x-")),
		// robot.MiddlewareFunc(serviceName),
		xlog.MiddlewareErrStack(),
		xerror.Middleware(),
		xi18n.Middleware(),
		validate.Validator(),
	}
	return append(middlewares, out...)
}

func subMiddleware(serviceName xconstant.ServiceName) []middleware.Middleware {
	var middlewares []middleware.Middleware
	middlewares = append(middlewares,
		recoveryMiddleware(serviceName),
		xstore.MiddlewareStore(),
		xlog.MiddlewareMDCLogger(),
		tracing.Server(),
		// xmetric.MqSub(),
		metadata.Server(metadata.WithPropagatedPrefix("x-")),
		xlog.MiddlewareErrStack(),
		xerror.Middleware(),
		xi18n.Middleware(),
	)
	return middlewares
}

func cronMiddleware(serviceName xconstant.ServiceName) []middleware.Middleware {
	var middlewares []middleware.Middleware
	middlewares = append(middlewares,
		recoveryMiddleware(serviceName),
		xstore.MiddlewareStore(),
		xlog.MiddlewareMDCLogger(),
		tracing.Server(),
		metadata.Server(metadata.WithPropagatedPrefix("x-", "cf-connecting-ip")),
		xlog.MiddlewareErrStack(),
		xerror.Middleware(),
		xi18n.Middleware(),
	)
	return middlewares
}

func clientMiddleware(c *xconfig.Bootstrap, serviceName xconstant.ServiceName) []middleware.Middleware {
	middlewares := []middleware.Middleware{
		metadata.Client(metadata.WithPropagatedPrefix("x-")),
		tracing.Client(),
		recoveryMiddleware(serviceName),
		clientMiddlewareErrorStack(),
		xmetric.Client(),
	}
	if c.Server.EnableReqLog {
		//middlewares = append(middlewares, logging.Client(xlog.WrapZapLogger(xlog.LogLevel(), xlog.AddZapOption(zap.AddCallerSkip(9), zap.AddStacktrace(zapcore.DPanicLevel)))))
		middlewares = append(middlewares, clientLogMiddleware())
	}
	middlewares = append(middlewares,
		clientMiddlewareFrom(serviceName),
	)

	return middlewares
}

func pubMiddleware(serviceName xconstant.ServiceName) []middleware.Middleware {
	middlewares := []middleware.Middleware{
		metadata.Client(metadata.WithPropagatedPrefix("x-")),
		tracing.Client(),
		recoveryMiddleware(serviceName),
		// xmetric.Client(),
	}
	return middlewares
}
