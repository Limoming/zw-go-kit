package xtime

import (
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/kit-protobuf/common"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"testing"
)

func TestDateSlotOverlap(t *testing.T) {
	fmt.Println(DateSlotOverlap("2023-06-01", "2023-06-01", "2023-06-01", "2023-06-01"))
	fmt.Println(DateSlotOverlap("2023-06-01", "2023-06-01", "2023-06-02", "2023-06-08"))
	fmt.Println(DateSlotOverlap("2023-06-02", "2023-06-08", "2023-06-01", "2023-06-01"))
}

func TestDateSlot(t *testing.T) {
	dateSlot := []*common.DateSlot{
		{
			StartDate: "2023-06-08",
			EndDate:   "2023-06-08",
		},
	}
	fmt.Println(ValidateDateSlot(dateSlot...))

	dateSlot = []*common.DateSlot{
		{
			StartDate: "2023-06-08",
			EndDate:   "2023-06-08",
		},
		{
			StartDate: "2023-06-07",
			EndDate:   "2023-06-08",
		},
	}
	fmt.Println(ValidateDateSlot(dateSlot...))

}

func TestNowWeekDayInWeekDaysAndNextWeekday(t *testing.T) {
	inWeek, nextWeekday := NowWeekDayInWeekDaysAndNextWeekday(xconstant.WeekSunday, []string{xconstant.WeekSunday, xconstant.WeekMonday, xconstant.WeekTuesday, xconstant.WeekWednesday, xconstant.WeekThursday, xconstant.WeekFriday, xconstant.WeekSaturday})
	fmt.Println(inWeek, nextWeekday)
	inWeek, nextWeekday = NowWeekDayInWeekDaysAndNextWeekday(xconstant.WeekSunday, []string{xconstant.WeekMonday, xconstant.WeekTuesday, xconstant.WeekWednesday, xconstant.WeekThursday, xconstant.WeekFriday, xconstant.WeekSaturday})
	fmt.Println(inWeek, nextWeekday)
	inWeek, nextWeekday = NowWeekDayInWeekDaysAndNextWeekday(xconstant.WeekSaturday, []string{xconstant.WeekMonday, xconstant.WeekTuesday, xconstant.WeekWednesday, xconstant.WeekThursday, xconstant.WeekFriday})
	fmt.Println(inWeek, nextWeekday)
	inWeek, nextWeekday = NowWeekDayInWeekDaysAndNextWeekday(xconstant.WeekTuesday, []string{xconstant.WeekMonday})
	fmt.Println(inWeek, nextWeekday)
}

func TestTimeSlotOverlap(t *testing.T) {
	overlap := TimeSlotOverlap([]*common.TimeSlot{{StartTime: "00:00", EndTime: "12:00"}, {StartTime: "14:00", EndTime: "18:00"}}, []*common.TimeSlot{{StartTime: "12:00", EndTime: "14:00"}, {StartTime: "18:00", EndTime: "24:00"}})
	fmt.Println(overlap)
}
