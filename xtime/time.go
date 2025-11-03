package xtime

import (
	"github.com/pkg/errors"
	"time"
)

func TimezoneToLocation(tz string) (*time.Location, error) {
	location, err := time.LoadLocation(tz)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return location, nil
}
func CityTimezoneToLocation(tz string) *time.Location {
	location, err := time.LoadLocation(tz)
	if err != nil {
		location = time.UTC
	}
	return location
}
