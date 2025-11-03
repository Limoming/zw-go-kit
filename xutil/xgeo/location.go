package xgeo

import (
	"strconv"
	"strings"
)

// LocationSplit 字符串经纬度拆分
func LocationSplit(location string) (lat float64, lng float64) {
	lat, lng, _ = LocationSplitVerify(location)
	return lat, lng
}

// LocationSplitVerify 字符串经纬度拆分
func LocationSplitVerify(location string) (lat float64, lng float64, succeed bool) {
	locationSplit := strings.Split(location, ",")
	if len(locationSplit) != 2 {
		return lat, lng, false
	}
	lat, latParseFloatError := strconv.ParseFloat(strings.TrimSpace(locationSplit[0]), 64)
	if latParseFloatError != nil {
		return lat, lng, false
	}
	lng, lngParseFloatError := strconv.ParseFloat(strings.TrimSpace(locationSplit[1]), 64)
	if lngParseFloatError != nil {
		return lat, lng, false
	}
	return lat, lng, true
}

// LocationInRange 经纬度是否在范围内
func LocationInRange(location string, ranges string) bool {
	lat, lng, succeed := LocationSplitVerify(location)
	if !succeed {
		return false
	}
	return InRange(lat, lng, ranges)
}

// InRange 经纬度是否在范围内
func InRange(lat float64, lng float64, ranges string) bool {
	ranges = strings.ReplaceAll(ranges, "\r", "")
	ranges = strings.ReplaceAll(ranges, "\t", "")
	ranges = strings.ReplaceAll(ranges, "\n", "")
	locationArr := strings.Split(ranges, ";")

	flag := false
	l := len(locationArr)
	j := l - 1
	for i, nowLocation := range locationArr {
		sx, sy, succeed := LocationSplitVerify(nowLocation)
		if !succeed {
			return false
		}
		tx, ty, succeed := LocationSplitVerify(locationArr[j])
		if !succeed {
			return false
		}
		// 点与多边形顶点重合
		if (sx == lng && sy == lat) || (tx == lng && ty == lat) {
			return true
		}
		// 判断线段两端点是否在射线两侧
		if (sy < lat && lat <= ty) || (sy >= lat && lat > ty) {
			x := sx + (lat-sy)*(tx-sx)/(ty-sy)
			if x == lng {
				return true
			}
			if x > lng {
				flag = !flag
			}
		}
		j = i
	}
	return flag
}
