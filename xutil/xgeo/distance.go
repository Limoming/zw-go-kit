package xgeo

import (
	"fmt"
	"math"
	"strconv"
)

type DistanceUnit string

const (
	DistanceUnitKilometer DistanceUnit = "km"
	DistanceUnitMile      DistanceUnit = "mile"
)

func (s DistanceUnit) String() string {
	return string(s)
}
func ParseDistanceUnit(s string) DistanceUnit {
	distanceUnit, verify := ParseDistanceUnitVerify(s)
	if verify {
		return distanceUnit
	}
	return DistanceUnitKilometer
}
func ParseDistanceUnitVerify(s string) (DistanceUnit, bool) {
	switch s {
	case "km":
		return DistanceUnitKilometer, true
	case "mile":
		return DistanceUnitMile, true
	default:
		return DistanceUnitKilometer, false
	}
}

// LocationDistance 字符串经纬度计算距离(千米,英里)
func LocationDistance(distanceUnit DistanceUnit, location string, location2 string) float64 {
	distance, _ := LocationDistanceVerify(distanceUnit, location, location2)
	return distance
}

// LocationDistanceVerify 字符串经纬度计算距离(千米,英里)
func LocationDistanceVerify(distanceUnit DistanceUnit, location string, location2 string) (float64, bool) {
	lat1, lng1, locationSplitSucceed := LocationSplitVerify(location)
	if !locationSplitSucceed {
		return 0, false
	}

	lat2, lng2, location2SplitSucceed := LocationSplitVerify(location2)
	if !location2SplitSucceed {
		return 0, false
	}

	return Distance(distanceUnit, lat1, lng1, lat2, lng2), true
}

// Distance 经纬度计算距离(千米,英里)
func Distance(distanceUnit DistanceUnit, lat1 float64, lng1 float64, lat2 float64, lng2 float64) float64 {
	const PI float64 = 3.141592653589793

	radLat1 := PI * lat1 / 180
	radLat2 := PI * lat2 / 180

	theta := lng1 - lng2
	radTheta := PI * theta / 180

	dist := math.Sin(radLat1)*math.Sin(radLat2) + math.Cos(radLat1)*math.Cos(radLat2)*math.Cos(radTheta)

	if dist >= 1 {
		dist = 1
	}

	dist = math.Acos(dist)
	dist = dist * 180 / PI
	dist = dist * 60 * 1.1515
	dist = dist * 1.609344

	if DistanceUnitMile == distanceUnit {
		return KilometersToMiles(dist)
	}

	return dist
}

// KilometersToUnit 公里转单位
func KilometersToUnit(kilometers float64, distanceUnit DistanceUnit) (miles float64) {
	if distanceUnit == DistanceUnitMile {
		return KilometersToMiles(kilometers)
	}
	return kilometers
}

// KilometersToMiles 公里转英里
func KilometersToMiles(kilometers float64) (miles float64) {
	return kilometers * 0.621371
}

// KilometersToMilesUint 公里转英里
func KilometersToMilesUint(kilometers uint) (miles float64) {
	return KilometersToMiles(float64(kilometers))
}

// MilesToKilometers 英里转公里
func MilesToKilometers(miles float64) (kilometers float64) {
	return miles / 0.621371
}

// MilesToKilometersUint 英里转公里
func MilesToKilometersUint(miles uint) (kilometers float64) {
	return MilesToKilometers(float64(miles))
}

// MetersToUnit 米转单位(公里 英里)
func MetersToUnit(meters float64, distanceUnit DistanceUnit) float64 {
	kilometers := MetersToKilometers(meters)
	if distanceUnit == DistanceUnitMile {
		return KilometersToMiles(kilometers)
	}
	return kilometers
}

// MetersToUnitUint 米转单位(公里 英里)
func MetersToUnitUint(meters uint, distanceUnit DistanceUnit) (kilometers float64) {
	return MetersToUnit(float64(meters), distanceUnit)
}

// MetersToKilometers 米转千米
func MetersToKilometers(meters float64) (kilometers float64) {
	return meters / 1000.0
}

// MetersToKilometersUint 米转千米
func MetersToKilometersUint(meters uint) (kilometers float64) {
	return MetersToKilometers(float64(meters))
}

// KilometersToMeters 千米转米
func KilometersToMeters(meters float64) (kilometers float64) {
	return meters * 1000.0
}

// DistanceInt 距离转整形
func DistanceInt(distance float64) uint {
	return uint(math.Floor(distance + 0.5))
}

// DistanceStr 距离转字符串
func DistanceStr(distance float64, n uint) string {
	return fmt.Sprintf("%."+strconv.Itoa(int(n))+"f", distance)
}
