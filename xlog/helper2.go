package xlog

import "context"

var httpLogHelperStore HelperCore
var httpLog2HelperStore HelperCore
var mqLogHelperStore HelperCore

func HttpLog() HelperCore {
	return httpLogHelperStore
}
func HttpLog2() HelperCore {
	return httpLog2HelperStore
}
func MqLog() HelperCore {
	return mqLogHelperStore
}

type HelperCore interface {
	FuncDebugw2(ctx context.Context, f func() map[string]interface{})

	// Debugw2 logs a message at debug level.
	Debugw2(ctx context.Context, a map[string]interface{})

	// Infow2 logs a message at info level.
	Infow2(ctx context.Context, a map[string]interface{})

	// Warnw2 logs a message at warnf level.
	Warnw2(ctx context.Context, a map[string]interface{})

	// Errorw2 logs a message at error level.
	Errorw2(ctx context.Context, a map[string]interface{}, err string)

	// Fatalw2 logs a message at fatal level.
	Fatalw2(ctx context.Context, a map[string]interface{})
}
