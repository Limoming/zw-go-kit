package xmq

import (
	"context"
	"github.com/apache/pulsar-client-go/pulsar"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xcontainer"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xmq/pubsub"
	"github.com/infinitas-plus/zw-go-kit/xmq/xpulsar"
	"github.com/pkg/errors"
	"go.uber.org/dig"
)

func RegisterEvent(f func(register EventRegister) (EventRegister, error)) error {
	register, err := f(newEventRegister())
	if err != nil {
		return err
	}
	c := xcontainer.Container()
	err = c.Invoke(func(i *Ingester, bootstrap *xconfig.AppInfo) error {
		as := new(pubsub.Event)
		for _, eventInfo := range register.getEvents() {
			s := c.Scope(eventInfo.topic + "RegisterEvent")
			err = s.Provide(eventInfo.constructor, dig.As(as), dig.Export(false))
			if err != nil {
				return errors.WithStack(err)
			}
			err = s.Invoke(func(e pubsub.Event) error {
				eventOption := &eventRegisterEventOption{}
				for _, opt := range eventInfo.opts {
					opt.applyOption(eventOption)
				}
				return registerEvent(i, e, bootstrap.ServiceName, eventInfo.topic, eventOption.workerNum, eventOption.slowSeconds)
			})
			if err != nil {
				return errors.WithStack(err)
			}
		}
		return nil
	})

	if err != nil {
		return errors.WithStack(err)
	}

	return nil
}

func registerEvent(i *Ingester, e pubsub.Event, serviceName xconstant.ServiceName, topic string, workerNum int, slowSeconds uint32) error {
	config, workerNums := i.consumerConfig(serviceName.String(), topic, workerNum)
	if workerNums == 0 {
		workerNums = 5
	}
	if workerNums > 32 {
		workerNums = 32
	}
	if slowSeconds == 0 {
		slowSeconds = 20
	}
	config.MessageChannel = make(chan pulsar.ConsumerMessage, workerNums)
	//config.ReceiverQueueSize = workerNums * 2
	xlog.Log().Infof(context.Background(), "[SUB]name [%s] workerNum: [%d] config [%+v] ", topic, workerNums, config)
	consumer, err := xpulsar.NewConsumer(i.client, config)
	if err != nil {
		return err
	}

	h := newHandler(
		i.ms, e, topic, slowSeconds,
	)
	for index := 0; index < workerNums; index++ {
		i.tasks = append(i.tasks, newListener(
			consumer, config.MessageChannel, index, topic, slowSeconds*3, h,
		))
	}
	return nil
}

type EventRegister interface {
	Register(topic string, constructor interface{}, opts ...EventRegisterEventOption) EventRegister
	getEvents() []*eventRegisterEventInfo
}
type eventRegister struct {
	events []*eventRegisterEventInfo
}

func newEventRegister() EventRegister {
	return &eventRegister{
		events: make([]*eventRegisterEventInfo, 0, 10),
	}
}

func (e *eventRegister) Register(topic string, constructor interface{}, opts ...EventRegisterEventOption) EventRegister {
	e.events = append(e.events, &eventRegisterEventInfo{
		topic:       topic,
		constructor: constructor,
		opts:        opts,
	})
	return e
}
func (e *eventRegister) getEvents() []*eventRegisterEventInfo {
	return e.events
}

type eventRegisterEventInfo struct {
	topic       string
	constructor interface{}
	opts        []EventRegisterEventOption
}

type EventRegisterEventOption interface {
	applyOption(*eventRegisterEventOption)
}
type eventRegisterEventOption struct {
	workerNum   int
	slowSeconds uint32
}

// EventWorkerNum 设置消费者的worker数量 0或不设置为 5
func EventWorkerNum(workerNum int) EventRegisterEventOption {
	return &workerNumEventRegisterEventOption{
		workerNum: workerNum,
	}
}

// EventSlowSeconds 设置消费者的慢消息时间 超过时间会进行提醒  0或不设置为 20s
func EventSlowSeconds(slowSeconds uint32) EventRegisterEventOption {
	return &slowSecondsEventRegisterEventOption{
		slowSeconds: slowSeconds,
	}
}

type workerNumEventRegisterEventOption struct {
	workerNum int
}

func (o *workerNumEventRegisterEventOption) applyOption(opt *eventRegisterEventOption) {
	opt.workerNum = o.workerNum
}

type slowSecondsEventRegisterEventOption struct {
	slowSeconds uint32
}

func (o *slowSecondsEventRegisterEventOption) applyOption(opt *eventRegisterEventOption) {
	opt.slowSeconds = o.slowSeconds
}
