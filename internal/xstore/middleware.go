package xstore

import (
	"context"
	"github.com/go-kratos/kratos/v2/middleware"
	"sync"
)

const xStoreKey = "xStore"

func MiddlewareStore() func(handler middleware.Handler) middleware.Handler {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			return handler(context.WithValue(ctx, xStoreKey, &sync.Map{}), req)
		}
	}
}

func fromContextStoreMap(ctx context.Context) (*sync.Map, bool) {
	if ctx == nil {
		return &sync.Map{}, false
	}
	value := ctx.Value(xStoreKey)
	if value == nil {
		return &sync.Map{}, false
	}
	vv, ok := value.(*sync.Map)
	if !ok {
		return &sync.Map{}, false
	}
	return vv, true
}
