package mr

import (
	"fmt"
	"github.com/spf13/cast"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestForEach(t *testing.T) {
	fmt.Println("开始")
	ForEach(func(source chan<- interface{}) {
		for i := 0; i < 45; i++ {
			fmt.Printf("for each %d\n", i)
			source <- i
			fmt.Printf("for each %d\n", i)
		}
	}, func(item interface{}) {
		fmt.Println(item)
		time.Sleep(time.Second * 100)
	}, WithWorkers(5))
	fmt.Println("结束")
}

func testChan(i int) func() {
	return func() {
		fmt.Println(i)
		time.Sleep(time.Second * 5)
	}
}

func TestChan(t *testing.T) {
	workers := make(chan func(), 0)
	go func() {
		for i := 0; i < 50; i++ {
			var x = i
			x2 := testChan(x)
			workers <- x2
			fmt.Println(i)
		}
	}()
	for {
		select {
		case worker, ok := <-workers:
			if !ok {
				return
			}
			go worker()
		}
	}
}
func TestChan2(t *testing.T) {
	closeCh := make(chan struct{})
	workers := make(chan int, 10)
	go func() {
		for true {
			select {
			case <-closeCh:
				fmt.Println("111")
				return
			case x, _ := <-workers:
				fmt.Println("w1", x)
				time.Sleep(10000 * time.Millisecond)
				fmt.Println("w2", x)
			}
		}
	}()

	for i := 0; i < 50; i++ {
		fmt.Println("f1", i)
		workers <- i
		fmt.Println("f2", i)
	}

	time.Sleep(time.Second * 5)
}

func TestChan3(t *testing.T) {
	workers := make(chan int, 10)
	go func() {
		for i := 0; i < 100; i++ {
			workers <- i
			time.Sleep(time.Second * 1)
		}
	}()
	go func() {
		for i := 0; i < 100; i++ {
			fmt.Println(len(workers))
			time.Sleep(time.Second * 1)
		}
	}()

	for {
		if len(workers) >= 100 {
			break
		}
		time.Sleep(time.Second * 1)
	}
}

func TestChan4(t *testing.T) {
	workers := make(chan int, 10)

	go func() {
		for i := 0; i < 100; i++ {
			fmt.Println("q:" + cast.ToString(i))
			workers <- i
			fmt.Println("h:" + cast.ToString(i))
		}
	}()

	for i := 0; i < 10; i++ {
		go func(i int) {
			fmt.Println("wq:" + cast.ToString(i))
			<-workers
			time.Sleep(time.Second * 100)
			fmt.Println("2h:" + cast.ToString(i))
		}(i)
	}
	time.Sleep(time.Second * 3)

	for len(workers) > 0 {

	}
}
func TestSyncMap(t *testing.T) {
	runStatusMsg := &sync.Map{}
	runStatusMsg.Store("1", "2")
	x, x2 := runStatusMsg.LoadOrStore("1", "1")
	fmt.Println(x, x2)
	x, x2 = runStatusMsg.LoadOrStore("1", "2")
	fmt.Println(x, x2)
}

func TestFF(t *testing.T) {
	var xx []string
	xx = append(xx, "1")
	func() {
		for i := 0; i < 10000; i++ {
			xx = append(xx, "2")
		}
	}()

	fmt.Println(len(xx))
}

type X struct {
	X uint64
}

func TestName(t *testing.T) {
	var xx uint64 = 0
	x := X{
		X: xx,
	}

	for i := 0; i < 1000; i++ {
		go func() {
			atomic.AddUint64(&x.X, 1)
		}()
	}

	time.Sleep(time.Second * 5)
	fmt.Println(x.X)
}
