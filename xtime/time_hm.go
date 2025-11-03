package xtime

import (
	"github.com/spf13/cast"
	"strings"
	"time"
)

func HmTo12(hm string) string {
	if hm == "23:59" || hm == "24:00" {
		return "12:00AM"
	}
	hms := strings.Split(hm, ":")
	if len(hms) != 2 {
		return hm
	}

	xTime := time.Date(2024, 1, 1, cast.ToInt(strings.TrimLeft(hms[0], "0")), cast.ToInt(strings.TrimLeft(hms[1], "0")), 0, 0, time.UTC)
	return xTime.Format("03:04PM")
}
