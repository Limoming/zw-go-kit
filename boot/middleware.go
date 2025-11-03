package boot

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-kratos/kratos/v2/encoding"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/infinitas-plus/zw-go-kit/robot"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xheader"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xroutines"
	"github.com/spf13/cast"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/protobuf/proto"
	"strings"
	"time"
)

var ktJson = encoding.GetCodec("json")

func logExtractError(prefix string, err error) (log.Level, string) {
	if err != nil {
		return log.LevelError, xerror.ErrorStackMsg(prefix, err, "")
	}
	return log.LevelInfo, ""
}

type serverLogFileContent interface {
	GetFileContent() []byte
}

func logExtractArgs(req interface{}) string {
	if stringer, ok := req.(fmt.Stringer); ok {
		if _, ok = stringer.(serverLogFileContent); ok {
			return "文件上传"
		}
		return stringer.String()
	}

	if jsonStr, err := json.Marshal(req); err == nil {
		return string(jsonStr)
	}
	return fmt.Sprintf("%+v", req)
}

func serverLogDevMiddleware() middleware.Middleware {
	var serverLogDev, _ = zap.NewDevelopment(zap.AddStacktrace(zapcore.DPanicLevel))
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			var (
				code      int32
				reason    string
				operation string
			)
			headerMap := map[string]string{}
			startTime := time.Now()
			if info, ok := transport.FromServerContext(ctx); ok {
				operation = info.Operation()
				headerObj := info.RequestHeader()
				if headerObj != nil {
					headerKeys := headerObj.Keys()
					if len(headerKeys) > 0 {
						headerMap = make(map[string]string, len(headerKeys))
						for _, headerKey := range headerKeys {
							if "Authorization" == headerKey {
								headerMap[headerKey] = "***"
							} else {
								headerMap[headerKey] = headerObj.Get(headerKey)
							}

						}
					}
				}
			}
			reply, err = handler(ctx, req)
			if operation == "/api_common.file.File/UploadFile" {
				return
			}
			_, stack := logExtractError("\nstack:", err)
			if se := errors.FromError(err); se != nil {
				code = se.Code
				reason = se.Reason

				notFoundStack := false
				if code == 400 && reason == xerror.NotFound {
					notFoundStack = true
					if len(se.Metadata) > 0 {
						if se.Metadata["stack"] == "true" {
							notFoundStack = false
						}
					}
				}

				stackArr := strings.Split(stack, "\n")
				if notFoundStack && len(stackArr) > 6 {
					stack = strings.Join(stackArr[0:5], "\n")
				} else if len(stackArr) > 16 {
					stack = strings.Join(stackArr[0:16], "\n")
				}
			}

			headerStr, _ := json.Marshal(headerMap)
			reqStr := ""
			if _, ok := req.(proto.Message); ok {
				rStr, _ := ktJson.Marshal(req)
				reqStr = "\nrequest body: " + string(rStr)
			}
			traceId := ""
			if tmpTraceId := xlog.TraceId(ctx); len(tmpTraceId) > 0 {
				traceId = fmt.Sprintf(" traceId: %s", tmpTraceId)
			}
			replyStr := ""
			if _, ok := reply.(proto.Message); ok {
				rStr, _ := ktJson.Marshal(reply)
				replyStr = "\nresponse body: " + string(rStr)
			}
			logStr := fmt.Sprintf("Request Log\n%s code: %d reason: %s contextCanceled: %s 请求耗时: %s%s\nheader: %s%s%s%s", operation, code, reason, xconstant.YesOrNo(errors.Is(err, context.Canceled)), time.Since(startTime).String(), traceId, headerStr, reqStr, replyStr, stack)
			if len(stack) > 0 {
				serverLogDev.Error(logStr)
			} else {
				serverLogDev.Info(logStr)
			}
			return
		}
	}
}

func serverLogProdMiddleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			var (
				code      int32
				reason    string
				kind      string
				operation string
			)
			startTime := time.Now()
			if info, ok := transport.FromServerContext(ctx); ok {
				kind = info.Kind().String()
				operation = info.Operation()
			}
			reply, err = handler(ctx, req)
			if operation == "/api_common.file.File/UploadFile" {
				return
			}

			if se := errors.FromError(err); se != nil {
				code = se.Code
				reason = se.Reason
				notFoundStack := false
				if code == 400 && reason == xerror.NotFound {
					notFoundStack = true
					if len(se.Metadata) > 0 {
						if se.Metadata["stack"] == "true" {
							notFoundStack = false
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

				_, stack := logExtractError("", err)
				logKv := map[string]interface{}{
					"kind":              "server",
					"component":         kind,
					"operation":         operation,
					"args":              logExtractArgs(req),
					"code":              code,
					"reason":            reason,
					"latency":           time.Since(startTime).Seconds(),
					"contextCanceled":   xconstant.YesOrNo(errors.Is(err, context.Canceled)),
					"headerTimeSeconds": fmt.Sprintf("%ds", headerTimeSeconds),
				}
				if xheader.ExtractHeader != nil {
					logKv["ip"] = xheader.Ip(ctx)
					logKv["ua"] = xheader.Ua(ctx)
				}
				if notFoundStack {
					stackArr := strings.Split(stack, "\n")
					if len(stackArr) > 6 {
						stack = strings.Join(stackArr[0:5], "\n")
					}
					xlog.HttpLog2().Errorw2(ctx, logKv, stack)
				} else {
					xlog.HttpLog().Errorw2(ctx, logKv, stack)
				}

			}
			return
		}
	}
}

func serverLogMiddleware() middleware.Middleware {
	if xenv.Production() {
		return serverLogProdMiddleware()
	}
	return serverLogDevMiddleware()
}

func clientLogMiddleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			var (
				code      int32
				reason    string
				kind      string
				operation string
			)
			startTime := time.Now()
			if info, ok := transport.FromClientContext(ctx); ok {
				kind = info.Kind().String()
				operation = info.Operation()
			}
			reply, err = handler(ctx, req)
			notFoundStack := false
			if se := errors.FromError(err); se != nil {
				code = se.Code
				reason = se.Reason
				if code == 400 && reason == xerror.NotFound {
					notFoundStack = true
					if len(se.Metadata) > 0 {
						if se.Metadata["stack"] == "true" {
							notFoundStack = false
						}
					}
				}
			}

			level, stack := logExtractError("", err)

			logKv := map[string]interface{}{
				"kind":      "client",
				"component": kind,
				"operation": operation,
				"args":      logExtractArgs(req),
				"code":      code,
				"reason":    reason,
				"latency":   time.Since(startTime).Seconds(),
			}
			if level == log.LevelError {
				if notFoundStack {
					stackArr := strings.Split(stack, "\n")
					if len(stackArr) > 6 {
						stack = strings.Join(stackArr[0:5], "\n")
					}
					xlog.HttpLog2().Errorw2(ctx, logKv, stack)
				} else {
					xlog.HttpLog().Errorw2(ctx, logKv, stack)
				}
			} else {
				logKv["stack"] = stack
				xlog.HttpLog().Infow2(ctx, logKv)
			}
			return
		}
	}
}
func recoveryMiddlewareHandler(ctx context.Context, serviceName xconstant.ServiceName, start time.Time, req interface{}, rerr interface{}) {
	defer xroutines.Recover()

	var (
		endpoint  string
		operation string
	)
	if info, ok := transport.FromServerContext(ctx); ok {
		endpoint = info.Endpoint()
		operation = info.Operation()
	} else if info, ok = transport.FromClientContext(ctx); ok {
		endpoint = info.Endpoint()
		operation = info.Operation()
	}
	rerrStr := fmt.Sprintf("%v", rerr)
	reqStr := fmt.Sprintf("%+v", req)
	stack := xerror.PrintStackInfo()
	xlog.Log().Errorf(ctx, fmt.Sprintf("%s: %s\n%s\n", rerrStr, reqStr, stack))
	if !xenv.Local() {
		elapsed := time.Since(start)
		elapsedSeconds := uint32(elapsed.Seconds())
		build := robot.NewCardMsgBuild(ctx).
			TitleColorRed(fmt.Sprintf("服务器异常[panic][%ds]", elapsedSeconds)).
			AddElementMarkdown(fmt.Sprintf("**endpoint:** %s", endpoint)).
			AddElementMarkdown(fmt.Sprintf("**operation:** %s", operation)).
			AddElementMarkdown(fmt.Sprintf("**req:** %s", reqStr)).
			AddElementHr().
			AddNote(rerrStr).
			AddElementHr().
			AddNote(stack)
		_ = robot.Robot.SendCard(build)
	}

}
func recoveryMiddleware(serviceName xconstant.ServiceName) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			defer func(start time.Time) {
				if rerr := recover(); rerr != nil {
					recoveryMiddlewareHandler(ctx, serviceName, start, req, rerr)
					err = recovery.ErrUnknownRequest
				}
			}(time.Now())
			return handler(ctx, req)
		}
	}
}
func clientMiddlewareErrorStack() func(handler middleware.Handler) middleware.Handler {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			reply, err = handler(ctx, req)
			err = xerror.WithStackSkipLen(err, 5, 8)
			return reply, err
		}
	}
}

func clientMiddlewareFrom(serviceName xconstant.ServiceName) func(handler middleware.Handler) middleware.Handler {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			if tr, ok := transport.FromClientContext(ctx); ok {
				header := tr.RequestHeader()
				oldClientFrom := header.Get(xheader.ClientFrom)
				newClientFrom := make([]string, 0, 2)
				if len(oldClientFrom) > 0 {
					newClientFrom = append(newClientFrom, oldClientFrom)
				}
				newClientFrom = append(newClientFrom, serviceName.String())
				header.Set(xheader.ClientFrom, strings.Join(newClientFrom, " -> "))
			}
			return handler(ctx, req)
		}
	}
}
