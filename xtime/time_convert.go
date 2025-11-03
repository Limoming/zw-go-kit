package xtime

import (
	"time"
)

type Nanosecond int

const (
	NanosecondMax = Nanosecond(999999999)
	Nanosecond999 = Nanosecond(999)
	Nanosecond0   = Nanosecond(0)
)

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
	weekday := time.Duration(date.Weekday())
	year, month, day := date.Date()
	currentZeroDay := time.Date(year, month, day, 0, 0, 0, 0, date.Location())
	return currentZeroDay.Add(-1 * weekday * 24 * time.Hour)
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

// GetWeekFirstAndLastDay2 获取时间本周开始时间0点的时间(星期一)和结束时间23.59点的时间(星期日)
func GetWeekFirstAndLastDay2(inTime time.Time) (time.Time, time.Time) {
	firstDay := GetWeekFirstDay(inTime)
	if inTime.Weekday() == 0 {
		firstDay = firstDay.AddDate(0, 0, -6)
	} else {
		firstDay = firstDay.AddDate(0, 0, 1)
	}

	return firstDay, firstDay.Add(7*24*time.Hour - time.Second)
}

// SettingTime 设置时间的时分秒纳秒  -1表示不修改
func SettingTime(date time.Time, hour, min, sec, nsec int) time.Time {
	return SettingDateTime(date, -1, -1, -1, hour, min, sec, nsec)
}

// SettingDate 设置时间的年月日  -1表示不修改
func SettingDate(date time.Time, year int, month int, day int) time.Time {
	return SettingDateTime(date, year, month, day, -1, -1, -1, -1)
}

// SettingDateTime 设置时间的年月日时分秒纳秒  -1表示不修改
func SettingDateTime(date time.Time, year int, month int, day, hour, min, sec, nsec int) time.Time {
	if year == -1 {
		year = date.Year()
	}
	if month == -1 {
		month = int(date.Month())
	}
	if day == -1 {
		day = date.Day()
	}
	if hour == -1 {
		hour = date.Hour()
	}
	if min == -1 {
		min = date.Minute()
	}
	if sec == -1 {
		sec = date.Second()
	}
	if nsec == -1 {
		nsec = date.Nanosecond()
	}
	return time.Date(year, time.Month(month), day, hour, min, sec, nsec, date.Location())
}

// ConvertTimeToCityZoneTime 转换时间为城市时区的时间
func ConvertTimeToCityZoneTime(value time.Time, cityTimezone string) time.Time {
	return value.In(CityTimezoneToLocation(cityTimezone))
}

// ConvertTimeToZoneTime 转换时间为指定时区的时间
func ConvertTimeToZoneTime(value time.Time, timezone string) (time.Time, error) {
	loadLocation, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, err //nolint:wrapcheck
	}
	return value.In(loadLocation), nil
}
