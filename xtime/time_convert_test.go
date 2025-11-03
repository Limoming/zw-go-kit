package xtime

import (
	"fmt"
	"testing"
	"time"
)

func Test_GetTimeDayEndTime(t *testing.T) {
	endTime := GetTimeDayEndTime(time.Now())
	fmt.Println(endTime)
	fmt.Println(time.Now().Nanosecond())
}

func Test_GetWeekFirstDay(t *testing.T) {
	endTime := GetWeekFirstDay(time.Now())
	fmt.Println(endTime)
	fmt.Println(time.Now().Nanosecond())
}

func Test_GetWeekFirstDay2(t *testing.T) {
	endTime := GetWeekFirstDay(time.Date(2023, 07, 23, 0, 0, 0, 0, time.UTC))
	fmt.Println(endTime)
	endTime2 := GetWeekFirstDay(time.Date(2023, 07, 29, 0, 0, 0, 0, time.UTC))
	fmt.Println(endTime2)
	endTime3 := GetWeekFirstDay(time.Date(2023, 07, 22, 0, 0, 0, 0, time.UTC))
	fmt.Println(endTime3)
}

func Test_GetWeekFirstDay3(t *testing.T) {
	endTime := GetWeekLastDay(time.Date(2023, 07, 23, 0, 0, 0, 0, time.UTC))
	fmt.Println(endTime)
	endTime2 := GetWeekLastDay(time.Date(2023, 07, 29, 0, 0, 0, 0, time.UTC))
	fmt.Println(endTime2)
	endTime3 := GetWeekLastDay(time.Date(2023, 07, 22, 0, 0, 0, 0, time.UTC))
	fmt.Println(endTime3)
}

func TestGetWeekFirstAndLastDay2(t *testing.T) {
	currentTime := time.Now().UTC()
	currentTime = time.Date(2024, 02, 05, 0, 0, 0, 0, time.UTC)
	a, b := GetWeekFirstAndLastDay2(currentTime)
	fmt.Println(a, b)
}
