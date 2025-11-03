package xutil

import (
	"github.com/jinzhu/now"
	"time"
)

// 标准时间和日期格式
// https://juejin.cn/post/6844904126078271501
const (
	LayoutISODate             = "2006-01-02"
	LayoutISODateYearAndMonth = "2006-01"
	LayoutUSDate              = "January 2, 2006"
	LayoutISODateTime         = "2006-01-02 15:04:05"
	LayoutUSDateTime          = "January 2, 2006 15:04:05"
)

type Nanosecond int

const (
	NanosecondMax = Nanosecond(999999999)
	Nanosecond999 = Nanosecond(999)
	Nanosecond0   = Nanosecond(0)
)

// GetUTCTimestampSecondsWithTime 获取UTC时间戳，单位秒
func GetUTCTimestampSecondsWithTime() int64 {
	return time.Now().Unix()
}

// GetUTCTimestampMs 获取UTC时间戳，单位毫秒
func GetUTCTimestampMs() int64 {
	return time.Now().UnixNano() / 1e6
}

// GetUTCTimestampMsWith 获取UTC时间戳，单位毫秒
func GetUTCTimestampMsWith(t time.Time) int64 {
	return t.UnixNano() / 1e6
}

// GetUTCTimestampNano 获取UTC时间戳，单位纳秒
func GetUTCTimestampNano() int64 {
	return time.Now().UnixNano()
}

func ParseInLocation(value string, location string) (time.Time, error) {
	loadLocation, err := time.LoadLocation(location)
	if err != nil {
		return time.Time{}, err //nolint:wrapcheck
	}
	return now.ParseInLocation(loadLocation, value) //nolint:wrapcheck
}

// GetCurrentLocalTime ß获取当前的时间的本地时间
func GetCurrentLocalTime(tz string) (time.Time, error) {
	location, err := time.LoadLocation(tz)
	if err != nil {
		return time.Time{}, err //nolint:wrapcheck
	}
	return time.Now().In(location), nil
}

// GetTodayStartUtcTime 获取本地当天0点的utc时间
func GetTodayStartUtcTime(tz string) (time.Time, error) {
	location, err := time.LoadLocation(tz)
	if err != nil {
		return time.Time{}, err //nolint:wrapcheck
	}
	currentLocalTime := time.Now().In(location)
	todayStartLocalTime := time.Date(currentLocalTime.Year(), currentLocalTime.Month(), currentLocalTime.Day(), 0, 0, 0, 0, location)
	return todayStartLocalTime.UTC(), nil
}

// GetTodayEndUtcTime 获取本地当天23.59.59点的utc时间
func GetTodayEndUtcTime(tz string, nanosecond ...Nanosecond) (time.Time, error) {
	location, err := time.LoadLocation(tz)
	if err != nil {
		return time.Time{}, err //nolint:wrapcheck
	}
	currentLocalTime := time.Now().In(location)
	newNanosecond := 0
	if len(nanosecond) > 0 {
		newNanosecond = int(nanosecond[0])
	}
	todayEndLocalTime := time.Date(currentLocalTime.Year(), currentLocalTime.Month(), currentLocalTime.Day(), 23, 59, 59, newNanosecond, location)
	return todayEndLocalTime.UTC(), nil
}

// GetTimeDayStartTime 获取时间当天0点的时间
func GetTimeDayStartTime(inTime time.Time) time.Time {
	todayStartLocalTime := time.Date(inTime.Year(), inTime.Month(), inTime.Day(), 0, 0, 0, 0, inTime.Location())
	return todayStartLocalTime
}

// GetTimeDayEndTime 获取时间当天23.59.59点的时间
func GetTimeDayEndTime(inTime time.Time, nanosecond ...Nanosecond) time.Time {
	newNanosecond := 0
	if len(nanosecond) > 0 {
		newNanosecond = int(nanosecond[0])
	}
	todayStartLocalTime := time.Date(inTime.Year(), inTime.Month(), inTime.Day(), 23, 59, 59, newNanosecond, inTime.Location())
	return todayStartLocalTime
}

// GetWeekFirstDay 获取时间本周开始时间0点的时间(星期天)
func GetWeekFirstDay(date time.Time) time.Time {
	weekday := date.Weekday()
	year, month, day := date.Date()
	currentZeroDay := time.Date(year, month, day, 0, 0, 0, 0, date.Location())
	return currentZeroDay.AddDate(0, 0, int(-1*weekday))
}

// GetWeekLastDay 获取时间本周结束时间23.59点的时间(星期六)
func GetWeekLastDay(inTime time.Time) time.Time {
	firstDay := GetWeekFirstDay(inTime)
	return firstDay.Add(7*24*time.Hour - time.Second)
}

// GetWeekFirstAndLastDay 获取时间本周开始时间0点的时间(星期天)和结束时间23.59点的时间(星期六)
func GetWeekFirstAndLastDay(inTime time.Time) (time.Time, time.Time) {
	firstDay := GetWeekFirstDay(inTime)
	return firstDay, firstDay.Add(7*24*time.Hour - time.Second)
}

// GetWeekFirstDayWithMonday 获取时间本周开始时间0点的时间(星期一)
func GetWeekFirstDayWithMonday(date time.Time) time.Time {
	offset := time.Monday - date.Weekday()
	if offset > 0 {
		offset = -6
	}
	year, month, day := date.Date()
	currentZeroDay := time.Date(year, month, day, 0, 0, 0, 0, date.Location())
	return currentZeroDay.AddDate(0, 0, int(offset))
}

// GetWeekLastDayWithMonday 获取时间本周结束时间23.59点的时间(星期天)
func GetWeekLastDayWithMonday(date time.Time) time.Time {
	return GetWeekFirstDayWithMonday(date).Add(7*24*time.Hour - time.Second)
}

// GetWeekFirstAndLastDayWithMonday 获取时间本周开始时间0点的时间(星期一)和结束时间23.59点的时间(星期天)
func GetWeekFirstAndLastDayWithMonday(inTime time.Time) (time.Time, time.Time) {
	firstDay := GetWeekFirstDayWithMonday(inTime)
	return firstDay, firstDay.Add(7*24*time.Hour - time.Second)
}

// GetCurrentLocalTimeWithLayout 获取指定格式当前的时间的本地时间
func GetCurrentLocalTimeWithLayout(tz, layout string) (string, error) {
	localTime, err := GetCurrentLocalTime(tz)
	if err != nil {
		return "", err
	}
	return localTime.Format(layout), nil
}

// GetLocalTimeFromTimestamp 时间戳转换为本地时间
func GetLocalTimeFromTimestamp(timeStampSeconds int64, tz string) (time.Time, error) {
	location, err := time.LoadLocation(tz)
	if err != nil {
		return time.Time{}, err //nolint:wrapcheck
	}

	return time.Unix(timeStampSeconds, 0).In(location), nil
}

// GetLocalTimeFromTimestampWithLayout 时间戳转换为指定格式的本地时间
func GetLocalTimeFromTimestampWithLayout(timeStampSeconds int64, tz, layout string) (string, error) {
	unixTime, err := GetLocalTimeFromTimestamp(timeStampSeconds, tz)
	if err != nil {
		return "", err
	}
	return unixTime.Format(layout), nil
}

// ParseLocalStrToUtc 解析本地时间字符串为utc时间对象
func ParseLocalStrToUtc(value string, location string) (time.Time, error) {
	inLocation, err := ParseInLocation(value, location)
	if err != nil {
		return time.Time{}, err
	}
	return inLocation.UTC(), nil
}

// FormatUtcToLocalStr 解析utc时间对象为本地时间字符串
func FormatUtcToLocalStr(value time.Time, location, layout string) (string, error) {
	loadLocation, err := time.LoadLocation(location)
	if err != nil {
		return "", err //nolint:wrapcheck
	}
	localStr := value.In(loadLocation).Format(layout)
	return localStr, nil
}

// FormatUtcToLocalStrDef
// @Description: UTC 时间转本地时间
// @param value utc 时间
// @param timezone 时区
// @param layout 时间格式
// @return string
func FormatUtcToLocalStrDef(value time.Time, timezone, layout string) string {
	loadLocation, err := time.LoadLocation(timezone)
	if err != nil {
		return ""
	}
	localStr := value.In(loadLocation).Format(layout)
	return localStr
}

func FormatUtcToLocal(value time.Time, location string) (time.Time, error) {
	loadLocation, err := time.LoadLocation(location)
	if err != nil {
		return time.Time{}, err //nolint:wrapcheck
	}
	return value.In(loadLocation), nil
}
