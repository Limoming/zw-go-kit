package xdb

import (
	"github.com/go-kratos/kratos/v2/errors"
	redis3 "github.com/go-redis/redis/v8"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	werrors "github.com/pkg/errors"
	"gorm.io/gorm"
)

func IsRecordNotFoundErrorByResult(result *gorm.DB) bool {
	err := result.Error
	if err == nil {
		return false
	}
	return werrors.Is(err, gorm.ErrRecordNotFound)
}

func GetError(result *gorm.DB) (err error) {
	if IsRecordNotFoundErrorByResult(result) {
		return werrors.WithStack(result.Error)
	}
	return werrors.WithStack(result.Error)
}

func IsRedisNil(err error) bool {
	if err == nil {
		return false
	}
	errArr := xerror.Unwrap(err)
	for _, err2 := range errArr {
		if errors.Is(err2, redis3.Nil) {
			return true
		}
		if e, ok := err2.(*errors.Error); ok { //nolint:errorlint
			if e.Code == int32(xerror.StatusBadRequest) && e.Reason == xerror.NotFound {
				return true
			}
		}
	}
	return false
}

func IsRecordNotFoundErrorByError(err error) bool {
	if err == nil {
		return false
	}
	errArr := xerror.Unwrap(err)
	for _, err2 := range errArr {
		if errors.Is(err2, gorm.ErrRecordNotFound) {
			return true
		}
		if e, ok := err2.(*errors.Error); ok { //nolint:errorlint
			if e.Code == int32(xerror.StatusBadRequest) && e.Reason == xerror.NotFound {
				return true
			}
		}
	}
	return false
}

// WrapRecordNotFoundErrorWithMsg bizMsg i18N biz msg
func WrapRecordNotFoundErrorWithMsg(err error, bizMsg string) error {
	if IsRecordNotFoundErrorByError(err) {
		return werrors.WithStack(errors.BadRequest(xerror.NotFound, bizMsg).WithCause(err))
	}
	if err != nil {
		return err
	}
	return nil
}

// WrapRecordNotFoundErrorWithError x
func WrapRecordNotFoundErrorWithError(err error, notFoundErr error) error {
	if IsRecordNotFoundErrorByError(err) {
		return notFoundErr
	}
	if err != nil {
		return err
	}
	return nil
}
