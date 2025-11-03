package xlog

import (
	"context"
	"fmt"
	xzap "github.com/go-kratos/kratos/contrib/log/zap/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/pkg/errors"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"os"
)

var logLevelStore = "info"
var defaultLogHelperStore HelperBiz
var defCoreLogHelperStore HelperCore

var runEnvProduction = false
var zapDevLog *zap.Logger

func InitLogHelper(l string) error {
	zapDevLog, _ = zap.NewDevelopment(zap.AddStacktrace(zapcore.DPanicLevel), zap.AddCallerSkip(1))
	runEnvProduction = xenv.Production()
	logLevelStore = l
	log.SetLogger(WrapZapLogger(logLevelStore, AddZapOption(zap.AddCallerSkip(1))))
	zapLog, err := newZapLog(logLevelStore, zap.AddCallerSkip(3))
	if err != nil {
		return err
	}
	zapLog2, err := newZapLog(logLevelStore, zap.AddCallerSkip(3), zap.AddStacktrace(zapcore.DPanicLevel))
	if err != nil {
		return err
	}
	defaultLogHelperStore = newHelperBiz("meta_data", xzap.NewLogger(zapLog), logKv()...)
	httpLogHelperStore = newHelperCore("http", xzap.NewLogger(zapLog), logKv()...)
	httpLog2HelperStore = newHelperCore("http", xzap.NewLogger(zapLog2), logKv()...)
	mqLogHelperStore = newHelperCore("mq", xzap.NewLogger(zapLog), logKv()...)
	defCoreLogHelperStore = newHelperCore("def_code", xzap.NewLogger(zapLog), logKv()...)
	return nil
}

func NewHelperBiz(key string, callerSkip int, opts ...zap.Option) HelperBiz {
	zapLog, err := newZapLog(logLevelStore, append([]zap.Option{zap.AddCallerSkip(callerSkip)}, opts...)...)
	if err != nil {
		return Log()
	}
	return newHelperBiz(key, xzap.NewLogger(zapLog), logKv()...)
}
func NewHelperCore(key string, callerSkip int, opts ...zap.Option) HelperCore {
	zapLog, err := newZapLog(logLevelStore, append([]zap.Option{zap.AddCallerSkip(callerSkip)}, opts...)...)
	if err != nil {
		return defCoreLogHelperStore
	}
	return newHelperCore(key, xzap.NewLogger(zapLog), logKv()...)
}

func Log() HelperBiz {
	return defaultLogHelperStore
}

func LogLevel() string {
	return logLevelStore
}

func TraceId(ctx context.Context) string {
	if span := trace.SpanContextFromContext(ctx); span.HasTraceID() {
		return span.TraceID().String()
	}
	return TraceIdWithContextHeader(ctx)
}
func TraceIdWithContextHeader(ctx context.Context) string {
	if info, ok := transport.FromServerContext(ctx); ok {
		traceparent := info.RequestHeader().Get("Traceparent")
		if len(traceparent) > 0 {
			h := propagation.HeaderCarrier{}
			h.Set("traceparent", traceparent)
			if span := trace.SpanContextFromContext(propagation.TraceContext{}.Extract(ctx, h)); span.HasTraceID() {
				return fmt.Sprintf(" traceId: %s", span.TraceID().String())
			}
		}
	}
	return ""
}
func SpanId(ctx context.Context) string {
	if span := trace.SpanContextFromContext(ctx); span.HasSpanID() {
		return span.SpanID().String()
	}
	return ""
}

const (
	bizTypeKeyName    = "bizType"
	bizSubTypeKeyName = "bizSubType"
	bizKeyKeyName     = "bizKey"
	bizParamsKeyName  = "bizParams"
)

type LogBizInfo struct {
	bizType    string
	bizSubType string
	bizKey     interface{}
	kv         []interface{}
}

func kvParam(paramName string, kv []interface{}) []interface{} {
	if len(kv) == 1 {
		kv2 := make([]interface{}, 0, 2)
		kv2 = append(kv2, paramName)
		kv2 = append(kv2, kv...)
		return kv2
	}

	return kv
}

func NewLogBizInfo(bizType string, bizSubType string, bizKey interface{}, kv ...interface{}) *LogBizInfo {
	return &LogBizInfo{
		bizType:    bizType,
		bizSubType: bizSubType,
		bizKey:     bizKey,
		kv:         kvParam("bizParam", kv),
	}
}
func NewLogBizInfo2(bizType string, bizKey interface{}, kv ...interface{}) *LogBizInfo {
	return NewLogBizInfo(bizType, "", nil, kv)
}

func NewLogBizInfo3(bizType string, kv ...interface{}) *LogBizInfo {
	return NewLogBizInfo2(bizType, nil, kv)
}

func MergeMetadata(ms ...map[string]string) map[string]string {
	r := make(map[string]string, 10)
	for _, m2 := range ms {
		for k, v := range m2 {
			r[k] = v
		}
	}
	return r
}

type Helper interface {
	FuncDebug(ctx context.Context, f func())

	// Debugf logs a message at debug level.
	Debugf(ctx context.Context, format string, a ...interface{})
	// Debugw logs a message at debug level.
	Debugw(ctx context.Context, a map[string]string)

	// Infof logs a message at info level.
	Infof(ctx context.Context, format string, a ...interface{})

	// Infow logs a message at info level.
	Infow(ctx context.Context, a map[string]string)

	// Warn logs a message at warnf level.
	Warn(ctx context.Context, msg string, err error)

	// Warnf logs a message at warnf level.
	Warnf(ctx context.Context, format string, a ...interface{})

	// Warnw logs a message at warnf level.
	Warnw(ctx context.Context, a map[string]string)

	// Error logs a message at error level.
	Error(ctx context.Context, msg string, err error)

	// Errorf logs a message at error level.
	Errorf(ctx context.Context, format string, a ...interface{})

	// Errorw logs a message at error level.
	Errorw(ctx context.Context, a map[string]string)

	// Fatalf logs a message at fatal level.
	Fatalf(ctx context.Context, format string, a ...interface{})

	// Fatalw logs a message at fatal level.
	Fatalw(ctx context.Context, a map[string]string)
}
type HelperBiz interface {
	Helper
}

var _ HelperBiz = (*helper)(nil)
var _ Helper = (*helper)(nil)
var _ HelperCore = (*helper)(nil)

type helper struct {
	logger    *xzap.Logger
	kv        []interface{}
	hasValuer bool
	msgKey    string
	wKey      string
}

// newHelperBiz new a logger helper.
func newHelperBiz(key string, logger *xzap.Logger, kv ...interface{}) HelperBiz {
	return &helper{
		logger:    logger,
		kv:        kv,
		hasValuer: containsValuer(kv),
		msgKey:    "msg",
		wKey:      key,
	}
}

// newHelperBiz new a logger helper.
func newHelperCore(key string, logger *xzap.Logger, kv ...interface{}) HelperCore {
	return &helper{
		logger:    logger,
		kv:        kv,
		hasValuer: containsValuer(kv),
		msgKey:    "msg",
		wKey:      key,
	}
}

func containsValuer(keyvals []interface{}) bool {
	for i := 1; i < len(keyvals); i += 2 {
		if _, ok := keyvals[i].(log.Valuer); ok {
			return true
		}
	}
	return false
}
func bindValues(ctx context.Context, keyvals []interface{}) {
	for i := 1; i < len(keyvals); i += 2 {
		if v, ok := keyvals[i].(log.Valuer); ok {
			keyvals[i] = v(ctx)
		}
	}
}

// Log Print log by level and keyvals.
func (h *helper) Log(ctx context.Context, level log.Level, keyvals ...interface{}) {

	kvs := make([]interface{}, 0, len(h.kv)+len(keyvals))
	kvs = append(kvs, h.kv...)
	kvs = append(kvs, keyvals...)
	if h.hasValuer {
		bindValues(ctx, kvs)
	}
	_ = h.logger.Log(level, kvs...)
}

func (h *helper) FuncDebug(ctx context.Context, f func()) {
	if logLevelStore == "debug" {
		f()
	}
}

// Debugf logs a message at debug level.
func (h *helper) Debugf(ctx context.Context, format string, a ...interface{}) {
	msg := format
	if len(a) > 0 {
		msg = fmt.Sprintf(format, a...)
	}
	h.Log(ctx, log.LevelDebug, h.msgKey, msg)
}

// Debugw logs a message at debug level.
func (h *helper) Debugw(ctx context.Context, a map[string]string) {
	h.Log(ctx, log.LevelDebug, h.wKey, a)
}

// Infof logs a message at info level.
func (h *helper) Infof(ctx context.Context, format string, a ...interface{}) {
	msg := format
	if len(a) > 0 {
		msg = fmt.Sprintf(format, a...)
	}
	h.Log(ctx, log.LevelInfo, h.msgKey, msg)
}

// Infow logs a message at info level.
func (h *helper) Infow(ctx context.Context, a map[string]string) {
	h.Log(ctx, log.LevelInfo, h.wKey, a)
}

func (h *helper) Warn(ctx context.Context, msg string, err error) {
	h.Log(ctx, log.LevelWarn, h.msgKey, msg, "error", fmt.Sprintf("%+v", err))
	_, sErr := lastIsStackTracerError(0, []interface{}{err})
	if sErr != nil {
		errorMsg := xerror.ErrorStackMsg("[ERROR Trace]", sErr, "\n")
		zapDevLog.Error(errorMsg)
	}
}

// Warnf logs a message at warnf level.
func (h *helper) Warnf(ctx context.Context, format string, a ...interface{}) {
	msg := format
	if len(a) > 0 {
		msg = fmt.Sprintf(format, a...)
	}
	h.Log(ctx, log.LevelWarn, h.msgKey, msg)
}

// Warnw logs a message at warnf level.
func (h *helper) Warnw(ctx context.Context, a map[string]string) {
	h.Log(ctx, log.LevelWarn, h.wKey, a)
}

// Errorw logs a message at error level.
func (h *helper) Error(ctx context.Context, msg string, err error) {
	h.Log(ctx, log.LevelError, h.msgKey, msg, "error", fmt.Sprintf("%+v", err))
	_, sErr := lastIsStackTracerError(0, []interface{}{err})
	if sErr != nil {
		errorMsg := xerror.ErrorStackMsg("[ERROR Trace]", sErr, "\n")
		zapDevLog.Error(errorMsg)
	}
}

// Errorf logs a message at error level.
func (h *helper) Errorf(ctx context.Context, format string, a ...interface{}) {
	msg := format
	if len(a) > 0 {
		msg = fmt.Sprintf(format, a...)
	}
	_, sErr := lastIsStackTracerError(0, a)
	h.Log(ctx, log.LevelError, h.msgKey, msg)
	if sErr != nil {
		errorMsg := xerror.ErrorStackMsg("[ERROR Trace]", sErr, "\n")
		zapDevLog.Error(errorMsg)
	}
}

// Errorw logs a message at error level.
func (h *helper) Errorw(ctx context.Context, a map[string]string) {
	if err, ok := a["error"]; ok {
		h.Log(ctx, log.LevelError, h.wKey, a, "error", err)
	} else {
		h.Log(ctx, log.LevelError, h.wKey, a)
	}
}

// Fatalf logs a message at fatal level.
func (h *helper) Fatalf(ctx context.Context, format string, a ...interface{}) {
	msg := format
	if len(a) > 0 {
		msg = fmt.Sprintf(format, a...)
	}
	h.Log(ctx, log.LevelFatal, h.msgKey, msg)
	os.Exit(1)
}

// Fatalw logs a message at fatal level.
func (h *helper) Fatalw(ctx context.Context, a map[string]string) {
	h.Log(ctx, log.LevelFatal, h.wKey, a)
	os.Exit(1)
}

func (h *helper) FuncDebugw2(ctx context.Context, f func() map[string]interface{}) {
	if logLevelStore == "debug" {
		keyvals := f()
		h.Log(ctx, log.LevelDebug, h.wKey, keyvals)
	}
}

func (h *helper) Debugw2(ctx context.Context, a map[string]interface{}) {
	h.Log(ctx, log.LevelDebug, h.wKey, a)
}

func (h *helper) Infow2(ctx context.Context, a map[string]interface{}) {
	h.Log(ctx, log.LevelInfo, h.wKey, a)
}

func (h *helper) Warnw2(ctx context.Context, a map[string]interface{}) {
	h.Log(ctx, log.LevelWarn, h.wKey, a)
}

func (h *helper) Errorw2(ctx context.Context, a map[string]interface{}, err string) {
	h.Log(ctx, log.LevelError, h.wKey, a, "error", err)
}

func (h *helper) Fatalw2(ctx context.Context, a map[string]interface{}) {
	h.Log(ctx, log.LevelFatal, h.wKey, a)
	os.Exit(1)
}

type stackTracerError interface {
	Error() string
	StackTrace() errors.StackTrace
	Unwrap() error
}

func lastIsStackTracerError(l int, a []interface{}) ([]interface{}, error) {
	if runEnvProduction {
		return a, nil
	}
	aLen := len(a)
	var sErr stackTracerError
	if aLen > l {
		lastIndex := aLen - 1
		if s, ok := a[lastIndex].(stackTracerError); ok {
			uErr := s.Unwrap()
			a = a[0:lastIndex]
			a = append(a, uErr)
			sErr = s
		}
	}

	return a, sErr
}
