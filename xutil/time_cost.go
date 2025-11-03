package xutil

import (
	"fmt"
	"github.com/emirpasic/gods/sets/hashset"
	"runtime"
	"strconv"
	"time"
)

var timeCostOpen = false
var timeCostShowKey = hashset.New()

func InitTimeCostConfig(open bool, showKey []string) {
	timeCostOpen = open
	if timeCostOpen {
		for _, s := range showKey {
			timeCostShowKey.Add(s)
		}
	}
}

func timeCost(timeKey string) func() {
	execNme := "exec"
	if _, file, line, ok := runtime.Caller(2); ok {
		execNme = file + ":" + strconv.FormatInt(int64(line), 10)
	}

	start := time.Now()
	return func() {
		tc := time.Since(start)
		fmt.Printf("%s timeKey: %s 执行耗时: %s \n", execNme, timeKey, tc.String())
	}
}

func TimeCostTemp() func() {
	return timeCost("temp")
}
func TimeCost(showKey string) func() {
	if !timeCostOpen || timeCostShowKey.Size() == 0 || !timeCostShowKey.Contains(showKey) {
		return func() {

		}
	}
	return timeCost(showKey)
}
func TimeCostShow(show bool, showKey string) func() {
	if !show {
		return func() {

		}
	}
	return timeCost(showKey)
}

func TimeCostPrint(show bool, start time.Time) {
	if !show {
		return
	}
	execNme := "exec"
	if _, file, line, ok := runtime.Caller(1); ok {
		execNme = file + ":" + strconv.FormatInt(int64(line), 10)
	}

	tc := time.Since(start)
	fmt.Printf("%s 执行耗时: %s \n", execNme, tc.String())
}

func TimeCostFunc(show bool, f func() error) error {
	if !show {
		return f()
	}
	execNme := "exec"
	if _, file, line, ok := runtime.Caller(1); ok {
		execNme = file + ":" + strconv.FormatInt(int64(line), 10)
	}
	start := time.Now()
	err := f()
	tc := time.Since(start)
	fmt.Printf("%s 执行耗时: %s \n", execNme, tc.String())
	return err
}
