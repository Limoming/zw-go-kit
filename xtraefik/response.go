package xtraefik

import (
	"encoding/json"
	pkgerrors "github.com/pkg/errors"
	nethttp "net/http"
)

//func errStack(handler middleware.Handler) middleware.Handler {
//	return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
//		reply, err = handler(ctx, req)
//		err = xerror.WithStackSkipLen(err, 5, 8)
//		return reply, err
//	}
//}

func WriteErrorResponse(err error, w nethttp.ResponseWriter) {
	originalErr := pkgerrors.Cause(err)
	result := Status{
		Code:    500,
		Reason:  ReasonInternalServer,
		Message: originalErr.Error(),
	}
	if ce, ok := originalErr.(*Error); ok { //nolint:errorlint
		result = ce.Status
	}

	bytes, _ := json.Marshal(&result)
	w.WriteHeader(int(result.Code))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(bytes)
}
