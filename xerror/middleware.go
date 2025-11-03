package xerror

import (
	"context"
	werror "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware"
	redis3 "github.com/go-redis/redis/v8"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

func Middleware() func(handler middleware.Handler) middleware.Handler {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			reply, err = handler(ctx, req)
			if err == nil {
				return reply, err
			}

			if _, ok := err.(*werror.Error); ok { //nolint:errorlint
				return reply, err
			}

			errArr := Unwrap(err)
			needReturn, returnErr := dbNotFound(err, errArr)
			if needReturn {
				return reply, returnErr
			}
			needReturn, returnErr = redisNil(err, errArr)
			if needReturn {
				return reply, returnErr
			}

			return reply, err
		}
	}
}

func dbNotFound(err error, errArr []error) (bool, error) {
	for _, err2 := range errArr {
		if _, ok := err2.(*werror.Error); ok { //nolint:errorlint
			return true, err
		}
		if errors.Is(err2, gorm.ErrRecordNotFound) {
			return true, werror.BadRequest(NotFound, err.Error()).WithCause(err).WithMetadata(map[string]string{
				"stack": "true",
			})
		}
	}
	return false, nil
}

func redisNil(err error, errArr []error) (bool, error) {
	for _, err2 := range errArr {
		if _, ok := err2.(*werror.Error); ok { //nolint:errorlint
			return true, err
		}
		if errors.Is(err2, redis3.Nil) {
			return true, werror.BadRequest(NotFound, err.Error()).WithCause(err).WithMetadata(map[string]string{
				"stack": "true",
			})
		}
	}
	return false, nil
}
