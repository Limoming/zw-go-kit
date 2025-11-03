package xtime

import (
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"testing"
)

func TestStrToUtcTime(t *testing.T) {
	utcTime, err := StrToUtcTime("2019-01-01 00:00:00")
	if err != nil {
		return
	}
	fmt.Println(utcTime)
}

func TestStrToCityZoneTime(t *testing.T) {
	utcTime, err := StrToCityZoneTime("2019-01-01 00:00:00", tz)
	if err != nil {
		return
	}
	fmt.Println(utcTime)
}

func TestStrToCityZoneTimeWithLayout(t *testing.T) {
	utcTime, err := StrToCityZoneTimeWithLayout("2019-01-01 12:00", tz, layout)
	if err != nil {
		return
	}
	fmt.Println(utcTime)
}

func TestStrDMYToYMDTimeE(t *testing.T) {
	tmp, err := StrDMYToYMDTimeE("28/02/2023", xconstant.TimeParseDMY)
	if err != nil {
		return
	}

	fmt.Println(tmp)

}

func TestDateSlash(t *testing.T) {
	s := "2023-06-12"
	fmt.Println(StrDateToDMYDate(s))
	s = "2023-06-12 12:12:00"
	fmt.Println(StrDateToDMYDate(s))
	s = "12:12:00"
	fmt.Println(StrDateToDMYDate(s))
	s = "2023/06/12 12:12:00"
	fmt.Println(StrDateToDMYDate(s))
	s = "06-15"
	fmt.Println(StrDateToDMYDate(s))
	s = "2023-06"
	fmt.Println(StrDateToDMYDate(s))
	s = "2023-06-08 12:13"
	fmt.Println(StrDateToDMYDate(s))
}
func TestDateSlash2(t *testing.T) {
	s := "2023-06-12"
	fmt.Println(StrDateToDMYDate2(s, true))
	s = "2023-06-12 12:12:00"
	fmt.Println(StrDateToDMYDate2(s, true))
	s = "12:12:00"
	fmt.Println(StrDateToDMYDate2(s, true))
	s = "2023/06/12 12:12:00"
	fmt.Println(StrDateToDMYDate2(s, true))
	s = "06-15"
	fmt.Println(StrDateToDMYDate2(s, true))
	s = "2023-06"
	fmt.Println(StrDateToDMYDate2(s, true))
	s = "2023-06-08 12:13"
	fmt.Println(StrDateToDMYDate2(s, true))
}
