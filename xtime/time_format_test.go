package xtime

import (
	"context"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/internal/xstore"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xheader"
	"sync"
	"testing"
	"time"
)

func Test_FormatCurrentCityTimeToZoneStr(t *testing.T) {
	withLayout := FormatCurrentCityTimeToZoneStr(tz, layout)

	fmt.Println(withLayout)
}

func Test_FormatToCityZoneStr(t *testing.T) {
	z1 := FormatToCityZoneStr(time.Now(), "Asia/Kuala_Lumpur", xconstant.TimeParseYMDHMSSSS)
	z2 := FormatToCityZoneStr(time.Now(), "Asia/Kuala_Lumpur", "January, 2006")
	z3 := FormatToCityZoneStr(time.Now(), "Asia/Kuala_Lumpur", "January 2006")

	fmt.Println(z1)
	fmt.Println(z2)
	fmt.Println(z3)
}

func Test_FormatToZoneStr(t *testing.T) {
	b := time.Now().UTC()
	tlS, err := FormatToZoneStr(b, "Asia/Kuala_Lumpur", layout)
	fmt.Println(err)
	fmt.Println(tlS)
}

func Test_FormatToZoneStr2(t *testing.T) {
	location, _ := time.LoadLocation("Asia/Kuala_Lumpur")
	inLocation, err := time.ParseInLocation(xconstant.TimeParseYMDHMSSSS, "2022-09-03 11:26:27.420", location)
	if err != nil {
		fmt.Println("111111111")
		return
	}
	paidLocTimeStr, err := FormatToZoneStr(inLocation, tz, xconstant.TimeParseYMDHMSSSS)
	fmt.Println(paidLocTimeStr)
}

func TestFormatToClientStr(t *testing.T) {
	ctx := context.WithValue(context.Background(), "xStore", &sync.Map{})
	xstore.Store(ctx, "metaCache", xheader.MetaExtension{
		"timeZone": "Asia/Kuala_Lumpur",
	})
	fmt.Println(FormatToClientStr(ctx, time.Now(), xconstant.TimeParseYMDHMS))
	fmt.Println(FormatToClientStr(ctx, time.Now(), xconstant.TimeParseYMDHM))
	fmt.Println(FormatToClientStr(ctx, time.Now(), xconstant.TimeParseYMD))

	xstore.Store(ctx, "metaCache", xheader.MetaExtension{
		"timeZone": "Australia/Melbourne",
	})

	fmt.Println(FormatToClientStr(ctx, time.Now(), xconstant.TimeParseYMDHMS))
	fmt.Println(FormatToClientStr(ctx, time.Now(), xconstant.TimeParseYMDHM))
	fmt.Println(FormatToClientStr(ctx, time.Now(), xconstant.TimeParseYMD))
}
