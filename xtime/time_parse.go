package xtime

import (
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/jinzhu/now"
	"github.com/pkg/errors"
	"strings"
	"time"
)

// StrToUtcTime 时间字符串转utc时区的时间
func StrToUtcTime(timeStr string) (time.Time, error) {
	location, err := now.With(time.Now().UTC()).Parse(timeStr)
	if err != nil {
		return time.Time{}, errors.WithStack(err)
	}
	return location, nil
}

// StrToCityZoneTime 时间字符串转城市时区的时间
func StrToCityZoneTime(timeStr string, cityTimezone string) (time.Time, error) {
	location, err := now.ParseInLocation(CityTimezoneToLocation(cityTimezone), timeStr)
	if err != nil {
		return time.Time{}, errors.WithStack(err)
	}
	return location, nil
}

// StrToCityZoneTimeWithLayout 时间字符串转城市时区的时间
func StrToCityZoneTimeWithLayout(timeStr string, cityTimezone string, layout string) (time.Time, error) {
	location, err := time.ParseInLocation(layout, timeStr, CityTimezoneToLocation(cityTimezone))
	if err != nil {
		return time.Time{}, errors.WithStack(err)
	}
	return location, nil
}

// StrToZoneTime 时间字符串转指定时区的时间
func StrToZoneTime(timeStr string, location string) (time.Time, error) {
	loadLocation, err := time.LoadLocation(location)
	if err != nil {
		return time.Time{}, errors.WithStack(err)
	}
	retTime, err := now.ParseInLocation(loadLocation, timeStr)
	if err != nil {
		return time.Time{}, errors.WithStack(err)
	}
	return retTime, nil
}

// StrToZoneTimeWithLayout 时间字符串转指定时区的时间
func StrToZoneTimeWithLayout(timeStr string, location string, layout string) (time.Time, error) {
	loadLocation, err := time.LoadLocation(location)
	if err != nil {
		return time.Time{}, errors.WithStack(err)
	}
	retTime, err := time.ParseInLocation(layout, timeStr, loadLocation)
	if err != nil {
		return time.Time{}, errors.WithStack(err)
	}
	return retTime, nil
}

// StrToLocationTimeWithLayout 时间字符串转指定时区的时间
func StrToLocationTimeWithLayout(timeStr string, Location *time.Location, layout string) (time.Time, error) {
	location, err := time.ParseInLocation(layout, timeStr, Location)
	if err != nil {
		return time.Time{}, errors.WithStack(err)
	}
	return location, nil
}

// StrDMYToYMDTime 日月年日期时间转标准年月日日期时间格式 28/02/2023 to 2023-02-28
func StrDMYToYMDTime(timeStr, timeStrFormat string) time.Time {
	parseTime, _ := time.Parse(timeStrFormat, timeStr)
	return parseTime
}

// StrDMYToYMDTimeE 日月年日期时间转标准年月日日期时间格式 28/02/2023 to 2023-02-28
func StrDMYToYMDTimeE(timeStr, timeStrFormat string) (time.Time, error) {
	parseTime, err := time.Parse(timeStrFormat, timeStr)
	if err != nil {
		return time.Time{}, errors.WithStack(err)
	}
	return parseTime, nil
}

// TimestampToCityZoneTime 时间戳转换为城市时区的时间
func TimestampToCityZoneTime(timeStampSeconds int64, cityTimezone string) time.Time {
	return time.Unix(timeStampSeconds, 0).In(CityTimezoneToLocation(cityTimezone))
}

// TimestampToZoneTime 时间戳转换为指定时区的时间
func TimestampToZoneTime(timeStampSeconds int64, tz string) (time.Time, error) {
	location, err := time.LoadLocation(tz)
	if err != nil {
		return time.Time{}, errors.WithStack(err)
	}

	return time.Unix(timeStampSeconds, 0).In(location), nil
}

// StrDateToDMYDate
// @Description: 年-月-日时间 to 日/月/年时间
// @param timeStr
// @return string
func StrDateToDMYDate(timeStr string) string {
	if strings.Contains(timeStr, "-") {
		if len(timeStr) == 10 {
			dates := strings.Split(timeStr, "-")
			return fmt.Sprintf("%s/%s/%s", dates[2], dates[1], dates[0])
		}
		if len(timeStr) == 5 || len(timeStr) == 7 {
			dates := strings.Split(timeStr, "-")
			return fmt.Sprintf("%s/%s", dates[1], dates[0])
		}
		times := strings.Split(timeStr, " ")
		if len(times) != 2 {
			return timeStr
		}
		tmpTimeStr := ""
		tmpDateStr := ""
		for _, s := range times {
			if strings.Contains(s, "-") {
				dates := strings.Split(s, "-")
				tmpDateStr = fmt.Sprintf("%s/%s/%s", dates[2], dates[1], dates[0])
				continue
			}
			tmpTimeStr = s
		}

		return fmt.Sprintf("%s %s", tmpDateStr, tmpTimeStr)
	}

	return timeStr
}

// StrDateToDMYDate2
// @Description: 年-月-日时间 to 时间 日/月/年
// @param timeStr
// @return string
func StrDateToDMYDate2(timeStr string, removeYear ...bool) string {
	if strings.Contains(timeStr, "-") {
		if len(timeStr) == 10 {
			dates := strings.Split(timeStr, "-")
			if len(removeYear) > 0 && removeYear[0] {
				return fmt.Sprintf("%s/%s", dates[2], dates[1])
			}
			return fmt.Sprintf("%s/%s/%s", dates[2], dates[1], dates[0])
		}
		if len(timeStr) == 5 || len(timeStr) == 7 {
			dates := strings.Split(timeStr, "-")
			return fmt.Sprintf("%s/%s", dates[1], dates[0])
		}
		times := strings.Split(timeStr, " ")
		if len(times) != 2 {
			return timeStr
		}
		tmpTimeStr := ""
		tmpDateStr := ""
		for _, s := range times {
			if strings.Contains(s, "-") {
				dates := strings.Split(s, "-")
				if len(removeYear) > 0 && removeYear[0] {
					tmpDateStr = fmt.Sprintf("%s/%s", dates[2], dates[1])
					continue
				}
				tmpDateStr = fmt.Sprintf("%s/%s/%s", dates[2], dates[1], dates[0])
				continue
			}
			tmpTimeStr = s
		}

		return fmt.Sprintf("%s %s", tmpTimeStr, tmpDateStr)
	}

	return timeStr
}
func StrDateToYmd(dateStr string) (success bool, year int, month time.Month, day int) {
	parseTime, err := time.Parse(xconstant.TimeParseYMD, dateStr)
	if err != nil {
		return false, 2024, 1, 1
	}
	return true, parseTime.Year(), parseTime.Month(), parseTime.Day()
}
