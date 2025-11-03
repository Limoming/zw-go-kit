package xerror

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-kratos/kratos/v2/errors"
	werrors "github.com/pkg/errors"
	"runtime"
	"strings"
)

func PrintStackInfo() string {
	buf := make([]byte, 1<<11)
	n := runtime.Stack(buf, false)
	stackInfo := string(buf[:n])
	return stackInfo
}

func ErrorStackMsg(prefix string, err error, suffix string) string {
	if err == nil {
		return ""
	}

	errMsg := fmt.Sprintf("%+v", err)
	if len(errMsg) < 300 {
		return fmt.Sprintf("%s%s%s", prefix, errMsg, suffix)
	}

	errMsgArr := strings.SplitN(errMsg, "github.com/go-kratos/kratos/v2/middleware/validate", 2)
	if len(errMsgArr) > 1 {
		return fmt.Sprintf("%s%s%s", prefix, errMsgArr[0], suffix)
	}
	errMsgArr = strings.SplitN(errMsg, "github.com/infinitas-plus/zw-go-kit/xi18n.Middleware", 2)
	if len(errMsgArr) > 1 {
		return fmt.Sprintf("%s%s%s", prefix, errMsgArr[0], suffix)
	}

	errMsgArr = strings.Split(errMsg, "\n")
	if len(errMsgArr) > 17 {
		return fmt.Sprintf("%s%s%s", prefix, strings.Join(errMsgArr[:17], "\n"), suffix)
	}
	return fmt.Sprintf("%s%s%s", prefix, errMsg, suffix)
}

func NewInternalServer(format string, args ...interface{}) error {
	err := errors.InternalServer(InternalServer, fmt.Sprintf(format, args...))
	return werrors.WithStack(err)
}

func NewServiceUnavailable(format string, args ...interface{}) error {
	err := errors.ServiceUnavailable(ServiceUnavailable, fmt.Sprintf(format, args...))
	return werrors.WithStack(err)
}

func NewGatewayTimeout(format string, args ...interface{}) error {
	err := errors.GatewayTimeout(GatewayTimeout, fmt.Sprintf(format, args...))
	return werrors.WithStack(err)
}

func NewNotFoundBadRequest(format string, args ...interface{}) error {
	err := errors.BadRequest(NotFound, fmt.Sprintf(format, args...))
	return werrors.WithStack(err)
}

func NewBadRequestSystemError(ctx context.Context) error {
	err := errors.BadRequest(BadRequest, "Service Busy, Please try again")
	return werrors.WithStack(err)
}
func NewBadRequestDataOldError(ctx context.Context) error {
	err := errors.BadRequest(BadRequest, "Data outdated, please refresh the page")
	return werrors.WithStack(err)
}
func NewBadRequestIllegalRequest(ctx context.Context) error {
	err := errors.BadRequest(Forbidden, "Forbidden Request")
	return werrors.WithStack(err)
}

func NewBadRequest(format string, args ...interface{}) error {
	err := errors.BadRequest(BadRequest, fmt.Sprintf(format, args...))
	return werrors.WithStack(err)
}

func NewBadReasonRequest(reason string, format string, args ...interface{}) error {
	err := errors.BadRequest(reason, fmt.Sprintf(format, args...))
	return werrors.WithStack(err)
}
func IsBadRequestReason(err error, reason string) bool {
	return errors.Code(err) == StatusBadRequest && errors.Reason(err) == reason
}

func NewUnauthorized(format string, args ...interface{}) error {
	err := errors.Unauthorized(Unauthorized, fmt.Sprintf(format, args...))
	return werrors.WithStack(err)
}

func IsUnauthorized(err error) bool {
	return errors.Code(err) == StatusUnauthorized && errors.Reason(err) == Unauthorized
}

func NewUnauthorizedByReason(reason string, format string, args ...interface{}) error {
	err := errors.Unauthorized(reason, fmt.Sprintf(format, args...))
	return werrors.WithStack(err)
}

func NewForbidden(format string, args ...interface{}) error {
	err := errors.Forbidden(Forbidden, fmt.Sprintf(format, args...))
	return werrors.WithStack(err)
}

func NewTokenInvalid(format string, args ...interface{}) error {
	err := errors.Unauthorized(TokenInvalid, fmt.Sprintf(format, args...))
	return werrors.WithStack(err)
}

func IsTokenInvalid(err error) bool {
	return errors.Code(err) == StatusUnauthorized && errors.Reason(err) == TokenInvalid
}

func NewTokenExpired(format string, args ...interface{}) error {
	err := errors.Unauthorized(TokenExpired, fmt.Sprintf(format, args...))
	return werrors.WithStack(err)
}

func IsTokenExpired(err error) bool {
	return errors.Code(err) == StatusUnauthorized && errors.Reason(err) == TokenExpired
}

func NewTokenNotExist(format string, args ...interface{}) error {
	err := errors.Unauthorized(TokenNotExist, fmt.Sprintf(format, args...))
	return werrors.WithStack(err)
}

func IsTokenNotExist(err error) bool {
	return errors.Code(err) == StatusUnauthorized && errors.Reason(err) == TokenNotExist
}

func New(code int, reason, message string) error {
	return werrors.WithStack(errors.New(code, reason, message))
}

func NewWithMd(code int, reason, message string, md map[string]string) error {
	return werrors.WithStack(errors.New(code, reason, message).WithMetadata(md))
}

func WithStack(err *errors.Error) error {
	if err == nil {
		return werrors.WithStack(errors.InternalServer(InternalServer, ""))
	}
	return werrors.WithStack(err)
}

func FromError(err error) *errors.Error {
	return errors.FromError(err)
}

func FromOpenApiError(err error) error {
	if se, ok := err.(interface { //nolint:errorlint
		Body() []byte
	}); ok {
		body := se.Body()

		var s errors.Status
		e := json.Unmarshal(body, &s)
		if e != nil {
			return NewInternalServer(e.Error())
		}

		// 不可识别的错误，比如网关返回的错误404
		// not found route
		if s.Code == 0 {
			return NewInternalServer(string(body))
		}

		ne := errors.New(int(s.Code), s.Reason, s.Message)
		_ = ne.WithMetadata(s.Metadata)
		_ = ne.WithCause(err)
		return ne
	}
	return err
}

type unwrap interface {
	Unwrap() error
}

func Unwrap(err error) []error {
	if err == nil {
		return []error{}
	}
	if e, ok := err.(unwrap); ok { //nolint:errorlint
		ue := e.Unwrap()
		if ue != nil {
			return append(Unwrap(ue), err)
		}
		return []error{err}
	}
	return []error{err}
}
