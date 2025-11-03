package xutil

import (
	"fmt"
	"github.com/spf13/cast"
	"testing"
	"time"
)

func Test_TimeCost(t *testing.T) {
	InitTimeCostConfig(true, []string{"test"})
	defer TimeCost("test")()

	TimeCostPrint(true, time.Now())
}
func TestCast(t *testing.T) {
	fmt.Println(len(cast.ToString([]string{"111", "222"})))
}
