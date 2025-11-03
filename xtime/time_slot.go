package xtime

import (
	"context"
	"encoding/json"
	"fmt"
	mapset "github.com/deckarep/golang-set/v2"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/infinitas-plus/zw-go-kit/kit-protobuf/common"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/samber/lo"
	"sort"
	"strings"
)

func DateSlotOverlap(startDate1 string, endDate1 string, startDate2 string, endDate2 string) bool {
	if startDate1 <= startDate2 && startDate2 <= endDate1 {
		return true
	}
	if startDate1 <= endDate2 && endDate2 <= endDate1 {
		return true
	}
	if startDate2 <= startDate1 && startDate1 <= endDate2 {
		return true
	}
	if startDate2 <= endDate1 && endDate1 <= endDate2 {
		return true
	}

	return false
}

func WeekDaysOverlap(a []string, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return true
	}
	for _, aa := range a {
		for _, bb := range b {
			if aa == bb {
				return true
			}
		}
	}
	return false
}

func WeekDaysToStr(weekDays []string) string {
	return strings.Join(weekDays, ",")
}
func StrToWeekDays(str string) []string {
	if len(str) == 0 {
		return []string{}
	}
	return strings.Split(str, ",")
}
func NowWeekDayInWeekDaysStr(nowWeekDay string, weekDaysStr string) bool {
	if len(weekDaysStr) == 0 {
		return true
	}
	return NowWeekDayInWeekDays(nowWeekDay, StrToWeekDays(weekDaysStr))
}
func NowWeekDayInWeekDays(nowWeekDay string, weekDays []string) bool {
	if len(weekDays) == 0 {
		return true
	}
	for _, day := range weekDays {
		if day == nowWeekDay {
			return true
		}
	}
	return false
}

// NowWeekDayInWeekDaysAndNextWeekday 判断当前星期几是否在指定星期几中，如果不在，返回下一个星期几
func NowWeekDayInWeekDaysAndNextWeekday(nowWeekDay string, weekDays []string) (bool, string) {
	if len(weekDays) == 0 || NowWeekDayInWeekDays(nowWeekDay, weekDays) {
		weekNum := xconstant.WeekToNumMap[nowWeekDay]
		return true, NextWeekday(xconstant.WeekToWeekday[(weekNum+1)%7], weekDays)
	}

	return false, NextWeekday(nowWeekDay, weekDays)
}

// NextWeekday 判断当前星期几是否在指定星期几中，如果不在，返回下一个星期几
func NextWeekday(nowWeekDay string, weekDays []string) string {
	hasWeekDays := mapset.NewSet(weekDays...)
	if len(weekDays) == 0 {
		hasWeekDays.Append(xconstant.WeekToWeekday...)
	}

	weekNum := xconstant.WeekToNumMap[nowWeekDay]
	for index, w := range xconstant.WeekToWeekday {
		if !hasWeekDays.ContainsAny(w) {
			continue
		}
		if index > weekNum {
			return w
		}
	}
	for _, w := range xconstant.WeekToWeekday {
		if !hasWeekDays.ContainsAny(w) {
			continue
		}
		return w
	}
	return xconstant.WeekSunday
}

type TimeSlot struct {
	StartTime string `json:"startTime,omitempty"`
	EndTime   string `json:"endTime,omitempty"`
}

func TimeSlotIs24(timeSlots []*TimeSlot) bool {
	if len(timeSlots) == 0 {
		return true
	}
	if len(timeSlots) > 1 {
		return false
	}
	if timeSlots[0].StartTime != "00:00" {
		return false
	}
	if timeSlots[0].EndTime != "23:59" && timeSlots[0].EndTime != "24:00" {
		return false
	}
	return true
}

func NowInTimeSlot(nowHm string, timeSlots []*TimeSlot) bool {
	if len(timeSlots) == 0 {
		return true
	}

	for _, slot := range timeSlots {
		if slot.StartTime <= nowHm && nowHm < slot.EndTime {
			return true
		}
	}
	return false
}

func NowInTimeSlotRet(nowHm string, timeSlots []*TimeSlot) (bool, *TimeSlot) {
	if len(timeSlots) == 0 {
		return true, &TimeSlot{
			StartTime: "00:00",
			EndTime:   "23:59",
		}
	}

	for _, slot := range timeSlots {
		if slot.StartTime <= nowHm && nowHm < slot.EndTime {
			return true, slot
		}
	}
	return false, nil
}

// NowInTimeSlotAndNextTime 判断当前时间是否在指定时间段中，如果不在，返回下一个时间段
func NowInTimeSlotAndNextTime(nowHm string, reqTimeSlots []*TimeSlot) (bool, *TimeSlot) {
	if len(reqTimeSlots) == 0 {
		return true, nil
	}

	timeSlots := make([]*TimeSlot, 0, len(reqTimeSlots))
	timeSlots = append(timeSlots, reqTimeSlots...)
	sort.Slice(timeSlots, func(i, j int) bool {
		return timeSlots[i].StartTime < timeSlots[j].StartTime
	})

	for _, slot := range timeSlots {
		if slot.StartTime <= nowHm && nowHm < slot.EndTime {
			return true, nil
		}
		if nowHm < slot.StartTime {
			return false, slot
		}
	}
	return false, timeSlots[0]
}

func NowInCommonTimeSlot(nowHm string, timeSlots []*common.TimeSlot) bool {
	if len(timeSlots) == 0 {
		return true
	}

	for _, slot := range timeSlots {
		if slot.StartTime <= nowHm && nowHm < slot.EndTime {
			return true
		}
	}
	return false
}

func TimeSlotOverlap(a []*common.TimeSlot, b []*common.TimeSlot) bool {
	if len(a) == 0 || len(b) == 0 {
		return true
	}
	for _, aSlot := range a {
		for _, bSlot := range b {
			if bSlot.StartTime <= aSlot.StartTime && aSlot.StartTime < bSlot.EndTime {
				return true
			}
			if bSlot.StartTime < aSlot.EndTime && aSlot.EndTime <= bSlot.EndTime {
				return true
			}
			if aSlot.StartTime <= bSlot.StartTime && bSlot.StartTime < aSlot.EndTime {
				return true
			}
			if aSlot.StartTime < bSlot.EndTime && bSlot.EndTime <= aSlot.EndTime {
				return true
			}
		}
	}
	return false
}
func TimeSlotToStr(timeSlots []*TimeSlot) string {
	if len(timeSlots) == 0 {
		return "[]"
	}

	bytes, err := json.Marshal(timeSlots)
	if err != nil {
		xlog.Log().Errorf(context.Background(), "json.Marshal timeSlots: %+v error: %+v", timeSlots, err)
		return "[]"
	}

	return string(bytes)
}
func PbTimeSlotToTimeSlot(timeSlots []*common.TimeSlot) []*TimeSlot {
	if len(timeSlots) == 0 {
		return []*TimeSlot{}
	}

	data := make([]*TimeSlot, 0, len(timeSlots))
	for _, slot := range timeSlots {
		data = append(data, &TimeSlot{
			StartTime: slot.StartTime,
			EndTime:   slot.EndTime,
		})
	}

	return data
}
func TimeSlotToPbTimeSlot(timeSlots []*TimeSlot) []*common.TimeSlot {
	if len(timeSlots) == 0 {
		return []*common.TimeSlot{}
	}

	data := make([]*common.TimeSlot, 0, len(timeSlots))
	for _, slot := range timeSlots {
		data = append(data, &common.TimeSlot{
			StartTime: slot.StartTime,
			EndTime:   slot.EndTime,
		})
	}
	return data
}
func PbTimeSlotToStr(timeSlots []*common.TimeSlot) string {
	data := PbTimeSlotToTimeSlot(timeSlots)
	return TimeSlotToStr(data)
}

func StrToTimeSlot(jsonStr string) []*TimeSlot {
	if len(jsonStr) <= 2 {
		return []*TimeSlot{}
	}
	var timeSlots []*TimeSlot
	err := json.Unmarshal([]byte(jsonStr), &timeSlots)
	if err != nil {
		xlog.Log().Errorf(context.Background(), "json.Unmarshal jsonStr: %+v error: %+v", jsonStr, err)
		return []*TimeSlot{}
	}

	return timeSlots
}
func StrToPbTimeSlot(jsonStr string) []*common.TimeSlot {
	slots := StrToTimeSlot(jsonStr)
	return TimeSlotToPbTimeSlot(slots)
}

func CityNowInTimeSlotStr(cityNowTimeStr string, jsonStr string) bool {
	if len(jsonStr) <= 2 {
		return true
	}
	return CityNowInTimeSlot(cityNowTimeStr, StrToTimeSlot(jsonStr))
}
func CityNowInTimeSlot(cityNowTimeStr string, timeSlots []*TimeSlot) bool {
	if len(timeSlots) == 0 {
		return true
	}
	for _, slot := range timeSlots {
		if slot.StartTime <= slot.EndTime {
			if slot.StartTime <= cityNowTimeStr && cityNowTimeStr < slot.EndTime {
				return true
			}
		} else {
			if slot.EndTime <= cityNowTimeStr || cityNowTimeStr < slot.StartTime {
				return true
			}
		}
	}

	return false
}

func ValidateTimeSlot(timeSlot ...*common.TimeSlot) error {
	if len(timeSlot) == 0 {
		return nil
	}
	for _, slot := range timeSlot {
		if slot.StartTime >= slot.EndTime {
			return errors.BadRequest("VALIDATOR", "The start time must be smaller than the end time ")
		}
	}
	if len(timeSlot) > 1 {
		for i := 0; i < len(timeSlot); i++ {
			x := timeSlot[i]
			for j := i + 1; j < len(timeSlot); j++ {
				y := timeSlot[j]
				if y.StartTime <= x.StartTime && x.StartTime < y.EndTime {
					return errors.BadRequest("VALIDATOR", "The time slot is overlapping")
				}
				if y.StartTime < x.EndTime && x.EndTime <= y.EndTime {
					return errors.BadRequest("VALIDATOR", "The time slot is overlapping")
				}
				if x.StartTime < y.StartTime && y.EndTime < x.EndTime {
					return errors.BadRequest("VALIDATOR", "The time slot is overlapping")
				}
			}
		}
	}
	return nil
}

func ValidateDateSlot(dateSlot ...*common.DateSlot) error {
	if len(dateSlot) == 0 {
		return nil
	}
	for _, slot := range dateSlot {
		if slot.StartDate > slot.EndDate {
			return errors.BadRequest("VALIDATOR", "The start date must be smaller than the end date ")
		}
	}
	if len(dateSlot) > 1 {
		for i := 0; i < len(dateSlot); i++ {
			x := dateSlot[i]
			for j := i + 1; j < len(dateSlot); j++ {
				y := dateSlot[j]
				if y.StartDate <= x.StartDate && x.StartDate < y.EndDate {
					return errors.BadRequest("VALIDATOR", "The date slot is overlapping")
				}
				if y.StartDate < x.EndDate && x.EndDate <= y.EndDate {
					return errors.BadRequest("VALIDATOR", "The date slot is overlapping")
				}
				if x.StartDate < y.StartDate && y.EndDate < x.EndDate {
					return errors.BadRequest("VALIDATOR", "The date slot is overlapping")
				}
			}
		}
	}
	return nil
}

func SlotTimeTo12(timeSlot ...*TimeSlot) []string {
	if len(timeSlot) == 0 {
		return []string{}
	}

	times := make([]string, 0, len(timeSlot))
	for _, item := range timeSlot {
		times = append(times, fmt.Sprintf("%s-%s", HmTo12(item.StartTime), HmTo12(item.EndTime)))
	}

	return lo.Map(timeSlot, func(item *TimeSlot, _ int) string {
		return fmt.Sprintf("%s-%s", HmTo12(item.StartTime), HmTo12(item.EndTime))
	})
}
