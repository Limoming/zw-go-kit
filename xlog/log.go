package xlog

import (
	"context"
	xzap "github.com/go-kratos/kratos/contrib/log/zap/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func logKv() []interface{} {
	return []interface{}{
		//"caller", Caller(3),
		"trace_id", TraceIdLogValuer(),
		"span_id", tracing.SpanID(),
		"mdc", MDCLoggerValuer(),
		"client_info", ClientInfoValuer(),
	}
}

func TraceIdLogValuer() log.Valuer {
	trace.SpanContext{}.WithRemote(true)
	return func(ctx context.Context) interface{} {
		return TraceId(ctx)
	}
}

func WrapZapLogger(level string, opts ...Option) log.Logger {

	logOpt := &option{
		zapOption: []zap.Option{},
	}
	for _, opt := range opts {
		opt.apply(logOpt)
	}
	p, err := newZapLog(level, logOpt.zapOption...)
	if err != nil {
		panic(err)
	}
	return log.With(xzap.NewLogger(p), logKv()...)
}

func convertLevel(level string) zapcore.Level {
	switch level {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}

func newZapLog(level string, opts ...zap.Option) (*zap.Logger, error) {
	zapOption := make([]zap.Option, 0, len(opts)+1)
	if len(opts) == 0 {
		zapOption = append(zapOption, zap.AddCallerSkip(2))
	} else {
		zapOption = append(zapOption, opts...)
	}
	var loggerConfig zap.Config
	if !xenv.Production() {
		loggerConfig = zap.NewDevelopmentConfig()
	} else {
		loggerConfig = zap.NewProductionConfig()
	}
	loggerConfig.Level = zap.NewAtomicLevelAt(convertLevel(level))
	logger, err := loggerConfig.Build(zapOption...)
	if err != nil {
		return nil, err //nolint:wrapcheck
	}
	return logger, nil
}

type Option interface {
	apply(*option)
}

// optionFunc wraps a func so it satisfies the Option interface.
type optionFunc func(*option)

func (f optionFunc) apply(o *option) {
	f(o)
}

type option struct {
	zapOption []zap.Option
}

func AddZapOption(opts ...zap.Option) Option {
	return optionFunc(func(o *option) {
		o.zapOption = append(o.zapOption, opts...)
	})
}
