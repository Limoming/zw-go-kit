package xlog

import (
	"context"
	"fmt"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xheader"
	"github.com/spf13/cast"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"strings"
	"sync"
	"time"
)

func MiddlewareErrStack() func(handler middleware.Handler) middleware.Handler {
	var errorLog = NewHelperCore("error_stack", 3)
	var notFoundErrorLog = NewHelperCore("error_stack", 3, zap.AddStacktrace(zapcore.DPanicLevel))
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			rst, err := handler(ctx, req)
			if err == nil {
				return rst, err
			}
			var code int32 = 500
			reason := ""
			message := "Internal Server Error"
			notFoundStack := false
			if se := errors.FromError(err); se != nil {
				code = se.Code
				reason = se.Reason
				message = se.Message
				if code == 400 && reason == xerror.NotFound {
					notFoundStack = true
					if len(se.Metadata) > 0 {
						if se.Metadata["stack"] == "true" {
							notFoundStack = false
						}
					}
				}
			}
			headerTimeSeconds := int64(0)
			if xheader.ExtractHeader != nil {
				startTimestampStr := xheader.Timestamp(ctx)
				if len(startTimestampStr) > 0 {
					startTimestamp := cast.ToInt64(startTimestampStr)
					if startTimestamp > 0 {
						headerTimeSeconds = time.Now().Unix() - (startTimestamp / int64(1000))
					}
				}
			}

			stack := xerror.ErrorStackMsg("", err, "")
			if notFoundStack {
				stackArr := strings.Split(stack, "\n")
				if len(stackArr) > 6 {
					stack = strings.Join(stackArr[0:5], "\n")
				}
				notFoundErrorLog.Errorw2(ctx, map[string]interface{}{
					"code":              cast.ToString(code),
					"reason":            reason,
					"message":           message,
					"contextCanceled":   xconstant.YesOrNo(errors.Is(err, context.Canceled)),
					"headerTimeSeconds": fmt.Sprintf("%ds", headerTimeSeconds),
				}, stack)
			} else {
				errorLog.Errorw2(ctx, map[string]interface{}{
					"code":              cast.ToString(code),
					"reason":            reason,
					"message":           message,
					"contextCanceled":   xconstant.YesOrNo(errors.Is(err, context.Canceled)),
					"headerTimeSeconds": fmt.Sprintf("%ds", headerTimeSeconds),
				}, stack)
			}
			return rst, err
		}
	}
}

const logMdc = "log_mdc"

func MiddlewareMDCLogger() func(handler middleware.Handler) middleware.Handler {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			mdcMap := &sync.Map{}
			if info, ok := transport.FromServerContext(ctx); ok {
				mdcMap.Store("kind", info.Kind().String())
				mdcMap.Store("operation", info.Operation())
			}

			return handler(context.WithValue(ctx, logMdc, mdcMap), req)
		}
	}
}

func fromContextMdcMap(ctx context.Context) (*sync.Map, bool) {
	if ctx == nil {
		return &sync.Map{}, false
	}
	value := ctx.Value(logMdc)
	if value == nil {
		return &sync.Map{}, false
	}
	vv, ok := value.(*sync.Map)
	if !ok {
		return &sync.Map{}, false
	}
	return vv, true
}
