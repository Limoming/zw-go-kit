package xutil

import (
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"testing"
	"time"
)

const tz = "Australia/Melbourne"
const layout = LayoutISODateTime

func Test_tz(t *testing.T) {
	tt, err := GetCurrentLocalTime(tz)
	if err != nil {
		t.Error(err)
		return
	}

	fmt.Println(tt)
	fmt.Println(tt.Format(xconstant.TimeParseYMD))
	fmt.Println(tt.Weekday())
	fmt.Println(int(tt.Weekday()))
}

func Test_tz_layout(t *testing.T) {
	withLayout, err := GetCurrentLocalTimeWithLayout(tz, layout)
	if err != nil {
		t.Error(err)
		return
	}

	fmt.Println(withLayout)

}

func Test_UtcToLoc(t *testing.T) {
	b := time.Now().UTC()
	timeLoc, err := FormatUtcToLocal(b, "Asia/Kuala_Lumpur")
	tlS, err := FormatUtcToLocalStr(b, "Asia/Kuala_Lumpur", layout)
	fmt.Println(timeLoc)
	fmt.Println(err)
	fmt.Println(tlS)
}

func Test_UtcToLoc2(t *testing.T) {
	location, _ := time.LoadLocation("Asia/Kuala_Lumpur")
	inLocation, err := time.ParseInLocation(xconstant.TimeParseYMDHMSSSS, "2022-09-03 11:26:27.420", location)
	if err != nil {
		fmt.Println("111111111")
		return
	}
	paidLocTimeStr, err := FormatUtcToLocalStr(inLocation, tz, xconstant.TimeParseYMDHMSSSS)
	fmt.Println(paidLocTimeStr)
}

func Test_GetTimeDayEndTime(t *testing.T) {
	endTime := GetTimeDayEndTime(time.Now())
	fmt.Println(endTime)
	fmt.Println(time.Now().Nanosecond())
}

func TestGetWeekFirstDay(t *testing.T) {
	xxx := time.Date(2023, 11, 13, 0, 0, 0, 0, time.Now().Location())
	fmt.Println(GetWeekFirstDay(xxx))
	fmt.Println(GetWeekFirstDayWithMonday(xxx))
	fmt.Println(GetWeekLastDay(xxx))
	fmt.Println(GetWeekLastDayWithMonday(xxx))
}
