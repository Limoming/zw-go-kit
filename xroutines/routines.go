package xroutines

import (
	"context"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xlog"
)

func GoSafe(fn func(), cleanups ...func()) {
	go RunSafe(fn, cleanups...)
}

func RunSafe(fn func(), cleanups ...func()) {
	defer Recover(cleanups...)
	fn()
}

func Recover(cleanups ...func()) {
	for _, cleanup := range cleanups {
		cleanup()
	}

	if p := recover(); p != nil {
		xlog.Log().Errorf(context.Background(), "panic msg [%v] stacktrace [%s]", p, xerror.PrintStackInfo())
	}
}
func RecoverPanic(panicHandler func(rerr interface{}), cleanups ...func()) {
	for _, cleanup := range cleanups {
		cleanup()
	}

	if p := recover(); p != nil {
		xlog.Log().Errorf(context.Background(), "panic msg [%v] stacktrace [%s]", p, xerror.PrintStackInfo())
		panicHandler(p)
	}
}
func RecoverCallback(recoverCallback func(), cleanups ...func()) {
	for _, cleanup := range cleanups {
		cleanup()
	}

	if p := recover(); p != nil {
		xlog.Log().Errorf(context.Background(), "panic msg [%v] stacktrace [%s]", p, xerror.PrintStackInfo())
		recoverCallback()
	}
}
