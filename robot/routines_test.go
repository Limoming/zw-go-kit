package robot

import (
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"testing"
)

func TestRecover(t *testing.T) {
	defer Recover("test")
	_ = xlog.InitLogHelper("info")
	panic("test")
}
