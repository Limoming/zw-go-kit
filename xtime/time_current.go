package xtime

import (
	"context"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
	"time"
)

// GetCurrentUTCTimestampSecondsWithTime 获取UTC时间戳，单位秒
func GetCurrentUTCTimestampSecondsWithTime() int64 {
	return time.Now().Unix()
}

// GetCurrentUTCTimestampMs 获取UTC时间戳，单位毫秒
func GetCurrentUTCTimestampMs() int64 {
	return time.Now().UnixNano() / 1e6
}

// GetCurrentUTCTimestampMsWith 获取UTC时间戳，单位毫秒
func GetCurrentUTCTimestampMsWith(t time.Time) int64 {
	return t.UnixNano() / 1e6
}

// GetCurrentUTCTimestampNano 获取UTC时间戳，单位纳秒
func GetCurrentUTCTimestampNano() int64 {
	return time.Now().UnixNano()
}

// GetCurrentCityTime 获取当前城市的时间
func GetCurrentCityTime(cityTimezone string) time.Time {
	return GetCurrentLocationTime(CityTimezoneToLocation(cityTimezone))
}

// GetCurrentClientTime 获取当前客户端时间
func GetCurrentClientTime(ctx context.Context) time.Time {
	location := xmeta.Timezone(ctx)
	loadLocation, err := time.LoadLocation(location)
	if err != nil {
		loadLocation = time.UTC
	}
	return GetCurrentLocationTime(loadLocation)
}

// GetCurrentZoneTime 获取当前时区的时间
func GetCurrentZoneTime(tz string) (time.Time, error) {
	location, err := time.LoadLocation(tz)
	if err != nil {
		return time.Time{}, err //nolint:wrapcheck
	}
	return GetCurrentLocationTime(location), nil
}

// GetCurrentLocationTime 获取当前时区的时间
func GetCurrentLocationTime(location *time.Location) time.Time {
	return time.Now().In(location)
}
