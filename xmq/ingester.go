package xmq

import (
	"context"
	"fmt"
	"github.com/apache/pulsar-client-go/pulsar"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xmq/pubsub"
	"github.com/infinitas-plus/zw-go-kit/xroutines"
	"os/user"
	"strings"
	"sync"
	"time"
)

type Ingester struct {
	serviceName      xconstant.ServiceName
	client           pulsar.Client
	config           *xconfig.PubSub
	onceClose        sync.Once
	statusCloseCh    chan struct{}
	robotMessageTime *sync.Map
	tasks            []pubsub.Task
	ms               []middleware.Middleware
}

func NewIngester(serviceName xconstant.ServiceName, c *xconfig.PubSub, ms []middleware.Middleware) *Ingester {
	return &Ingester{
		serviceName:      serviceName,
		client:           newClient(c),
		config:           c,
		ms:               ms,
		statusCloseCh:    make(chan struct{}),
		robotMessageTime: &sync.Map{},
	}
}
func (i *Ingester) StatusStr() []string {
	defer xroutines.Recover()
	var msgArr []string
	msgArr = append(msgArr, fmt.Sprintf("task[%d]", len(i.tasks)))
	for _, task := range i.tasks {
		msgArr = append(msgArr, task.StatusStr()...)
	}
	return msgArr
}
func (i *Ingester) checkStatus() {
	defer xroutines.Recover()
	closeMsg := make([]string, 0, len(i.tasks))
	sendMsg := false
	for _, task := range i.tasks {
		if taskStatus, msg := task.Status(); taskStatus != pubsub.TaskStatusRunning {
			closeMsg = append(closeMsg, msg)
			actual, loaded := i.robotMessageTime.LoadOrStore(task.Id(), time.Now())
			if !loaded || time.Since(actual.(time.Time)) > time.Second*600 {
				i.robotMessageTime.Store(task.Id(), time.Now())
				sendMsg = true
			}
		}
	}
	if sendMsg && len(closeMsg) > 0 {
		msg := strings.Join(closeMsg, "\n")
		xlog.Log().Infof(context.Background(), "[SUB] MQ状态不正常 %s", msg)
		hasCloseTaskRobot(msg)
	}
}

func (i *Ingester) Start(_ context.Context) error {
	xlog.Log().Infof(context.Background(), "[SUB] ingester starting")
	for _, task := range i.tasks {
		task.Run()
	}

	xroutines.GoSafe(func() {
		timer := time.NewTimer(time.Second * 30)
		defer timer.Stop()
		for {
			select {
			case <-i.statusCloseCh:
				return
			case <-timer.C:
				timer.Reset(time.Second * 8)
				i.checkStatus()
			}
		}
	})
	return nil
}

func (i *Ingester) tasksAllStop() bool {
	for _, task := range i.tasks {
		if task.Running() {
			xlog.Log().Infof(context.Background(), "[SUB] ingester stop wait task running")
			return false
		}
	}
	return true
}

func (i *Ingester) Stop(ctx context.Context) error {
	xlog.Log().Infof(context.Background(), "[SUB] ingester stopping")
	i.onceClose.Do(func() {
		xroutines.RunSafe(func() {
			close(i.statusCloseCh)
		})
		for _, t := range i.tasks {
			go t.Close()
		}
		xroutines.RunSafe(func() {
			i.client.Close()
		})
	})
	timer := time.NewTimer(time.Second * 1)
	defer timer.Stop()
	for {
		if i.tasksAllStop() {
			xlog.Log().Infof(context.Background(), "[SUB] ingester stopped")
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err() //nolint:wrapcheck
		case <-timer.C:
			timer.Reset(time.Second * 1)
		}
	}
}

func wrapTopic(topic string) string {
	topicPrefix := ""
	if xenv.Local() {
		osUser, err := user.Current()
		osUserName := "x"
		if err == nil {
			osUserName = osUser.Name
		}
		topicPrefix = fmt.Sprintf("%s.", osUserName)
	}
	return fmt.Sprintf("persistent://infinitas/plus/%s%s", topicPrefix, topic)
}
