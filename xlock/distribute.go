package xlock

import (
	"context"
	"errors"
	v8 "github.com/go-redis/redis/v8"
	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v8"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	xErrors "github.com/pkg/errors"
	"time"
)

type Locker interface {
	// TryLockContext 重试到tries次数，并返回锁的状态，和锁context
	TryLockContext(ctx context.Context, key string, lockTimeSecond int64, tries int) (locked bool, lockerContext LockerContext)
	// TryLockWithTries 重试到tries次数，并返回锁的状态，和锁context
	TryLockWithTries(ctx context.Context, key string, expireSecond int64, tries int, fn func(locked bool, lockerContext LockerContext) error) (err error)
	// TryLockWithTriesTime 重试到triesTimeSecond时间，并返回锁的状态，和锁context
	TryLockWithTriesTime(ctx context.Context, key string, expireSecond int64, triesTimeSecond int64, fn func(locked bool, lockerContext LockerContext) error) (err error)
	// ReTryLock 重试直到锁成功(非ErrFailed) 返回锁context（如果 err方法不为nil 也表示锁失败）
	ReTryLock(ctx context.Context, key string, expireSecond int64, fn func(lockerContext LockerContext) error) (err error)
}

// TryLockContext 重试到tries次数，并返回锁的状态，和锁context
func TryLockContext(ctx context.Context, key string, lockTimeSecond int64, tries int) (locked bool, lockerContext LockerContext) {
	return distributeLocker.TryLockContext(ctx, key, lockTimeSecond, tries)
}

// TryLockWithTries 重试到tries次数，并返回锁的状态，和锁context
func TryLockWithTries(ctx context.Context, key string, expireSecond int64, tries int, fn func(locked bool, lockerContext LockerContext) error) (err error) {
	return distributeLocker.TryLockWithTries(ctx, key, expireSecond, tries, fn)
}

// TryLockWithTriesTime 重试到triesTimeSecond时间，并返回锁的状态，和锁context
func TryLockWithTriesTime(ctx context.Context, key string, expireSecond int64, triesTimeSecond int64, fn func(locked bool, lockerContext LockerContext) error) (err error) {
	return distributeLocker.TryLockWithTriesTime(ctx, key, expireSecond, triesTimeSecond, fn)
}

// ReTryLock 重试直到锁成功(非ErrFailed) 返回锁context（如果 err方法不为nil 也表示锁失败）
func ReTryLock(ctx context.Context, key string, expireSecond int64, fn func(lockerContext LockerContext) error) (err error) {
	return distributeLocker.ReTryLock(ctx, key, expireSecond, fn)
}

// TryLockWithTriesRet 重试到tries次数，并返回锁的状态，和锁context
func TryLockWithTriesRet[T any](ctx context.Context, key string, expireSecond int64, tries int, fn func(locked bool, lockerContext LockerContext) (T, error)) (T, error) {
	var ret T
	err := distributeLocker.TryLockWithTries(ctx, key, expireSecond, tries, func(locked bool, lockerContext LockerContext) error {
		var err error
		ret, err = fn(locked, lockerContext)
		return err
	})
	return ret, err
}

// TryLockWithTriesRet2 重试到tries次数，并返回锁的状态，和锁context
func TryLockWithTriesRet2[T any, T2 any](ctx context.Context, key string, expireSecond int64, tries int, fn func(locked bool, lockerContext LockerContext) (T, T2, error)) (T, T2, error) {
	var ret T
	var ret2 T2
	err := distributeLocker.TryLockWithTries(ctx, key, expireSecond, tries, func(locked bool, lockerContext LockerContext) error {
		var err error
		ret, ret2, err = fn(locked, lockerContext)
		return err
	})
	return ret, ret2, err
}

// TryLockWithTriesTimeRet 重试到triesTimeSecond时间，并返回锁的状态，和锁context
func TryLockWithTriesTimeRet[T any](ctx context.Context, key string, expireSecond int64, triesTimeSecond int64, fn func(locked bool, lockerContext LockerContext) (T, error)) (T, error) {
	var ret T
	err := distributeLocker.TryLockWithTriesTime(ctx, key, expireSecond, triesTimeSecond, func(locked bool, lockerContext LockerContext) error {
		var err error
		ret, err = fn(locked, lockerContext)
		return err
	})
	return ret, err
}

// TryLockWithTriesTimeRet2 重试到triesTimeSecond时间，并返回锁的状态，和锁context
func TryLockWithTriesTimeRet2[T any, T2 any](ctx context.Context, key string, expireSecond int64, triesTimeSecond int64, fn func(locked bool, lockerContext LockerContext) (T, T2, error)) (T, T2, error) {
	var ret T
	var ret2 T2
	err := distributeLocker.TryLockWithTriesTime(ctx, key, expireSecond, triesTimeSecond, func(locked bool, lockerContext LockerContext) error {
		var err error
		ret, ret2, err = fn(locked, lockerContext)
		return err
	})
	return ret, ret2, err
}

// ReTryLockRet 重试直到锁成功(非ErrFailed) 返回锁context（如果 err方法不为nil 也表示锁失败）
func ReTryLockRet[T any](ctx context.Context, key string, expireSecond int64, fn func(lockerContext LockerContext) (T, error)) (T, error) {
	var ret T
	err := distributeLocker.ReTryLock(ctx, key, expireSecond, func(lockerContext LockerContext) error {
		var err error
		ret, err = fn(lockerContext)
		return err
	})
	return ret, err
}

// ReTryLockRet2 重试直到锁成功(非ErrFailed) 返回锁context（如果 err方法不为nil 也表示锁失败）
func ReTryLockRet2[T any, T2 any](ctx context.Context, key string, expireSecond int64, fn func(lockerContext LockerContext) (T, T2, error)) (T, T2, error) {
	var ret T
	var ret2 T2
	err := distributeLocker.ReTryLock(ctx, key, expireSecond, func(lockerContext LockerContext) error {
		var err error
		ret, ret2, err = fn(lockerContext)
		return err
	})
	return ret, ret2, err
}

type distribute struct {
	rs *redsync.Redsync
}

var distributeLocker Locker

func NewDistributeLocker(client *v8.Client) Locker {
	distributeLocker = &distribute{
		rs: redsync.New(goredis.NewPool(client)),
	}
	return distributeLocker
}

func (d *distribute) ReTryLock(ctx context.Context, key string, expireSecond int64, fn func(lockerContext LockerContext) error) (err error) {
	if fn == nil {
		return xerror.NewBadRequest("fn is empty")
	}
	expiry := redsync.WithExpiry(time.Duration(expireSecond) * time.Second)
	mutex := d.rs.NewMutex(key, expiry)
	defer func() {
		if errors.Is(err, redsync.ErrFailed) { //nolint:errorlint
			return
		}
		_, _ = mutex.Unlock()
	}()
	// spin
	for {
		if err = mutex.LockContext(ctx); errors.Is(err, redsync.ErrFailed) { //nolint:errorlint
			continue
		}
		break
	}
	return fn(newLockerContext(mutex, err))
}
func (d *distribute) TryLockContext(ctx context.Context, key string, lockTime int64, tries int) (locked bool, lockerContext LockerContext) {
	if tries < 1 {
		tries = 1
	}
	expiryOption := redsync.WithExpiry(time.Duration(lockTime) * time.Second)
	triesOption := redsync.WithTries(tries)
	mutex := d.rs.NewMutex(key, expiryOption, triesOption)
	if err := mutex.LockContext(ctx); err != nil {
		return false, newErrorLockerContext(err)
	}
	return true, newOkLockerContext(mutex)
}

func (d *distribute) TryLockWithTries(ctx context.Context, key string, expire int64, tries int, fn func(locked bool, lockerContext LockerContext) error) (err error) {
	if fn == nil {
		return xerror.NewBadRequest("fn is empty")
	}
	if tries < 1 {
		tries = 1
	}
	expiryOption := redsync.WithExpiry(time.Duration(expire) * time.Second)
	triesOption := redsync.WithTries(tries)
	mutex := d.rs.NewMutex(key, expiryOption, triesOption)
	defer func() {
		if errors.Is(err, redsync.ErrFailed) { //nolint:errorlint
			return
		}
		_, _ = mutex.Unlock()
	}()
	if err = mutex.LockContext(ctx); err != nil {
		return fn(false, newErrorLockerContext(err))
	}
	return fn(true, newOkLockerContext(mutex))
}

func (d *distribute) TryLockWithTriesTime(ctx context.Context, key string, expireSecond int64, triesTimeSecond int64, fn func(locked bool, lockerContext LockerContext) error) (err error) {
	if fn == nil {
		return xerror.NewBadRequest("fn is empty")
	}
	if triesTimeSecond < 1 {
		triesTimeSecond = 1
	}
	expiryOption := redsync.WithExpiry(time.Duration(expireSecond) * time.Second)
	triesOption := redsync.WithTries(int(triesTimeSecond) * 10)
	retryDelayOption := redsync.WithRetryDelay(time.Millisecond * 100)
	mutex := d.rs.NewMutex(key, expiryOption, triesOption, retryDelayOption)
	defer func() {
		if errors.Is(err, redsync.ErrFailed) { //nolint:errorlint
			return
		}
		_, _ = mutex.Unlock()
	}()
	if err = mutex.LockContext(ctx); err != nil {
		return fn(false, newErrorLockerContext(err))
	}
	return fn(true, newOkLockerContext(mutex))
}

type LockerContext interface {
	// UnlockContext 解锁
	UnlockContext(ctx context.Context) bool
	// UnlockContextErr 解锁
	UnlockContextErr(ctx context.Context) (bool, error)
	// ExtendContext 续期
	ExtendContext(ctx context.Context) bool
	// ExtendContextErr 续期
	ExtendContextErr(ctx context.Context) (bool, error)
	// Err 错误信息, 锁失败时返回信息（返回 locked =true 永远为nil）
	Err() error
}
type lockerContext struct {
	mutex *redsync.Mutex
	err   error
}

func newLockerContext(mutex *redsync.Mutex, err error) LockerContext {
	return &lockerContext{
		mutex: mutex,
		err:   err,
	}
}
func newOkLockerContext(mutex *redsync.Mutex) LockerContext {
	return &lockerContext{
		mutex: mutex,
	}
}
func newErrorLockerContext(err error) LockerContext {
	return &lockerContext{
		err: err,
	}
}

func (l *lockerContext) UnlockContext(ctx context.Context) bool {
	status, err := l.UnlockContextErr(ctx)
	if err != nil {
		return false
	}
	return status
}

func (l *lockerContext) UnlockContextErr(_ context.Context) (bool, error) {
	unlockContext, err := l.mutex.Unlock()
	if err != nil {
		return false, xErrors.WithStack(err)
	}
	return unlockContext, nil
}

func (l *lockerContext) ExtendContext(ctx context.Context) bool {
	status, err := l.ExtendContextErr(ctx)
	if err != nil {
		return false
	}
	return status
}

func (l *lockerContext) ExtendContextErr(ctx context.Context) (bool, error) {
	extendContext, err := l.mutex.ExtendContext(ctx)
	if err != nil {
		return false, xErrors.WithStack(err)
	}
	return extendContext, nil
}
func (l *lockerContext) Err() error {
	return l.err
}
