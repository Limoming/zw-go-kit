package robot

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
	"time"
)

var autoSkipContextCanceled = true

func AutoSkipContextCanceled(s bool) {
	autoSkipContextCanceled = s
}

var skipContextCanceled = false

func SkipContextCanceled(s bool) {
	skipContextCanceled = s
}

func MiddlewareFunc(serviceName xconstant.ServiceName) func(handler middleware.Handler) middleware.Handler {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			start := time.Now()
			rst, err := handler(ctx, req)
			if err == nil {
				return rst, err
			}
			var code int32 = 500
			if se := errors.FromError(err); se != nil {
				code = se.Code
			}

			if code == 500 {
				elapsed := time.Since(start)
				elapsedSeconds := int64(elapsed.Seconds())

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
				errIsContextCanceled := isContextCanceled(err)
				if !errIsContextCanceled || sendContextCanceled(elapsedSeconds, headerTimeSeconds) {
					var (
						operation string
					)
					if info, ok := transport.FromServerContext(ctx); ok {
						operation = info.Operation()
					}

					headerTime := ""
					if headerTimeSeconds != 0 {
						headerTime = fmt.Sprintf("[%ds]", headerTimeSeconds)
					}

					build := NewCardMsgBuild(ctx).
						TitleColorRed(fmt.Sprintf("服务器异常[%ds]%s", elapsedSeconds, headerTime)).
						AddElementMarkdown(fmt.Sprintf("**operation:** %s", operation)).
						AddElementMarkdown(fmt.Sprintf("**req:** %+v", req)).
						AddElementHr().
						AddNote(xerror.ErrorStackMsg("", err, ""))
					_ = Robot.SendCard(build)
				}
			}
			return rst, err
		}
	}
}

func isContextCanceled(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return true
	}
	errArr := xerror.Unwrap(err)
	for _, err2 := range errArr {
		if errors.Is(err2, context.Canceled) {
			return true
		}
	}
	return false
}

func sendContextCanceled(elapsedSeconds int64, headerTimeSeconds int64) bool {
	if skipContextCanceled {
		return false
	}

	if autoSkipContextCanceled {
		return elapsedSeconds > 10
		// if elapsedSeconds > 10 {
		// 	return true
		// }
		//
		// if headerTimeSeconds > 30 {
		// 	return true
		// }
		// return false
	}
	return true
}
