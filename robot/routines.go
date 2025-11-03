package robot

import (
	"context"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xlog"
)

func cleanupRun(cleanups ...func()) {
	defer func() {
		if p := recover(); p != nil {
			msg := fmt.Sprintf("panic msg [%v] stacktrace [%s]", p, xerror.PrintStackInfo())
			xlog.Log().Errorf(context.Background(), msg)
		}
	}()
	for _, cleanup := range cleanups {
		cleanup()
	}
}

func Recover(title string, cleanups ...func()) {
	cleanupRun(cleanups...)

	if p := recover(); p != nil {
		msg := fmt.Sprintf("panic msg [%v] stacktrace [%s]", p, xerror.PrintStackInfo())
		xlog.Log().Errorf(context.Background(), msg)
		if !xenv.Local() {
			build := NewCardMsgBuild(context.Background()).
				TitleColorRed(fmt.Sprintf("%s[panic]", title)).
				AddNote(msg)
			_ = Robot.SendCard(build)
		}
	}
}
func RecoverPanic(title string, panicHandler func(rerr interface{}), cleanups ...func()) {
	cleanupRun(cleanups...)

	if p := recover(); p != nil {
		msg := fmt.Sprintf("panic msg [%v] stacktrace [%s]", p, xerror.PrintStackInfo())
		xlog.Log().Errorf(context.Background(), msg)
		if !xenv.Local() {
			build := NewCardMsgBuild(context.Background()).
				TitleColorRed(fmt.Sprintf("%s[panic]", title)).
				AddNote(msg)
			_ = Robot.SendCard(build)
		}
		panicHandler(p)
	}
}
