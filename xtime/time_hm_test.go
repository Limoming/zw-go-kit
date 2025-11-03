package xtime

import (
	"fmt"
	"testing"
	"time"
)

func TestHm(t *testing.T) {
	fmt.Println(HmTo12("00:00"))
	fmt.Println(HmTo12("08:00"))
	fmt.Println(HmTo12("12:00"))
	fmt.Println(HmTo12("13:00"))
	fmt.Println(HmTo12("23:30"))
	fmt.Println(HmTo12("24:00"))
}

func TestAm(t *testing.T) {
	l, _ := time.LoadLocation("Asia/Chongqing")
	x := time.Date(2023, 04, 18, 00, 00, 00, 0, l)
	fmt.Println(x.Format("2006-01-02 3:04:5 am"))
	x = time.Date(2023, 04, 18, 12, 00, 00, 0, l)
	fmt.Println(x.Format("2006-01-02 3:04:5 pm"))
}
