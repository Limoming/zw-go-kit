package xtime

import (
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"testing"
)

func Test_GetCurrentCityTime(t *testing.T) {
	tt := GetCurrentCityTime(tz)

	fmt.Println(tt)
	fmt.Println(tt.Format(xconstant.TimeParseYMD))
	fmt.Println(tt.Weekday())
	fmt.Println(int(tt.Weekday()))
}
