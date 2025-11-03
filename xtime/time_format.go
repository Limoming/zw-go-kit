package xtime

import (
	"context"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
	"time"
)

// FormatToCityZoneStr 格式化时间对象为城市时区时间字符串
func FormatToCityZoneStr(value time.Time, cityTimezone, layout string) string {
	return value.In(CityTimezoneToLocation(cityTimezone)).Format(layout)
}

// FormatCurrentCityTimeToZoneStr 格式化城市时区的当前时间为字符串
func FormatCurrentCityTimeToZoneStr(cityTimezone, layout string) string {
	cityTimezoneToLocation := CityTimezoneToLocation(cityTimezone)
	return GetCurrentLocationTime(cityTimezoneToLocation).Format(layout)
}

// FormatToClientStr 格式化时间对象为设备本地时区时间字符串
func FormatToClientStr(ctx context.Context, value time.Time, layout string) string {
	location := xmeta.Timezone(ctx)
	loadLocation, err := time.LoadLocation(location)
	if err != nil {
		loadLocation = time.UTC
	}
	return value.In(loadLocation).Format(layout)
}

// FormatToZoneStr 格式化时间对象为指定时区时间字符串
func FormatToZoneStr(value time.Time, location, layout string) (string, error) {
	loadLocation, err := time.LoadLocation(location)
	if err != nil {
		return "", err //nolint:wrapcheck
	}
	localStr := value.In(loadLocation).Format(layout)
	return localStr, nil
}

// FormatToLocationStr 格式化时间对象为指定时区时间字符串
func FormatToLocationStr(value time.Time, location *time.Location, layout string) string {
	return value.In(location).Format(layout)
}

// FormatCurrentTimeToZoneStr 格式化指定时区的当前时间为字符串
func FormatCurrentTimeToZoneStr(location, layout string) (string, error) {
	nowTime, err := GetCurrentZoneTime(location)
	if err != nil {
		return "", err
	}
	return nowTime.Format(layout), nil
}

// FormatTimestampToCityZoneStr 格式化时间戳转换为指定格式的城市时区时间
func FormatTimestampToCityZoneStr(timeStampSeconds int64, tz, layout string) string {
	unixTime := TimestampToCityZoneTime(timeStampSeconds, tz)
	return unixTime.Format(layout)
}

// FormatTimestampToZoneStr 格式化时间戳转换为指定格式的指定时区时间
func FormatTimestampToZoneStr(timeStampSeconds int64, tz, layout string) (string, error) {
	unixTime, err := TimestampToZoneTime(timeStampSeconds, tz)
	if err != nil {
		return "", err
	}
	return unixTime.Format(layout), nil
}
