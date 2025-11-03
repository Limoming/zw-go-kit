package xlock

import (
	"context"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xdatasource/xredis"
	"github.com/stretchr/testify/assert"
	"sync"
	"testing"
	"time"
)

func TestLock(t *testing.T) {
	c, _ := xredis.NewClient(&xconfig.Bootstrap{
		Data: &xconfig.Data{
			Redis: &xconfig.Redis{
				Addr: "127.0.0.1:6379",
				Db:   0,
			}}})
	write := c.Write()
	locker := NewDistributeLocker(write)

	var count int64
	var wg sync.WaitGroup
	var err error
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer func() {
				wg.Done()
			}()

			err = locker.ReTryLock(context.Background(), "mutex", 10, func(lockerContext LockerContext) error {
				count++
				time.Sleep(time.Second * 1)
				fmt.Println(count)
				return nil
			})
			if err != nil {
				panic(err)
			}
		}()
	}
	wg.Wait()
	assert.Equal(t, count, int64(100), "they should be equal")
	println("exit")

}

func TestLock2(t *testing.T) {
	c, _ := xredis.NewClient(&xconfig.Bootstrap{
		Data: &xconfig.Data{
			Redis: &xconfig.Redis{
				Addr: "127.0.0.1:6379",
				Db:   0,
			}}})
	write := c.Write()
	locker := NewDistributeLocker(write)

	startTime := time.Now()
	locked, _ := locker.TryLockContext(context.Background(), "mutex", 15, 0)
	fmt.Println(locked)
	err := locker.ReTryLock(context.Background(), "mutex", 2, func(lockerContext LockerContext) error {
		fmt.Println("hello")
		return nil
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(time.Now().Sub(startTime))
}
func TestLock3(t *testing.T) {
	c, _ := xredis.NewClient(&xconfig.Bootstrap{
		Data: &xconfig.Data{
			Redis: &xconfig.Redis{
				Addr: "127.0.0.1:6379",
				Db:   0,
			}}})
	write := c.Write()
	locker := NewDistributeLocker(write)

	startTime := time.Now()
	err := locker.TryLockWithTries(context.Background(), "mutex", 30, 0, func(locked bool, _ LockerContext) error {
		fmt.Println(locked, "hello")
		return nil
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(time.Now().Sub(startTime))
}

func TestLock4(t *testing.T) {
	c, _ := xredis.NewClient(&xconfig.Bootstrap{
		Data: &xconfig.Data{
			Redis: &xconfig.Redis{
				Addr: "127.0.0.1:6379",
				Db:   0,
			}}})
	write := c.Write()
	locker := NewDistributeLocker(write)

	startTime := time.Now()
	locker.TryLockContext(context.Background(), "mutex", 15, 1)
	err := locker.TryLockWithTriesTime(context.Background(), "mutex", 30, 5, func(locked bool, _ LockerContext) error {
		fmt.Println(locked, "hello")
		return nil
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(time.Now().Sub(startTime))
}
