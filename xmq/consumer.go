package xmq

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/apache/pulsar-client-go/pulsar"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/infinitas-plus/zw-go-kit/robot"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xmq/pubsub"
	"github.com/infinitas-plus/zw-go-kit/xmq/xpulsar"
	"github.com/infinitas-plus/zw-go-kit/xroutines"
	"sync"
	"time"
)

const consumerLogBizTye = "MqConsumer"

var _ pubsub.EventMsg = (*eventMsg)(nil)

type eventMsg struct {
	pubsub.Msg
}

func (e *eventMsg) PayloadToData(i interface{}) error {
	return json.Unmarshal(e.Payload(), i)
}

func (i *Ingester) consumerConfig(appName string, name string, n int) (pulsar.ConsumerOptions, int) {
	options := pulsar.ConsumerOptions{
		Topic:            wrapTopic(name),
		SubscriptionName: appName,
		Type:             pulsar.Shared,
		AckWithResponse:  true,
		//Interceptors:     pulsar.ConsumerInterceptors{xpulsar.NewConsumerLogInterceptor()},
	}
	workerNums := n
	if i.config.Subs == nil {
		return options, workerNums
	}
	c, ok := (*i.config.Subs)[name]
	if !ok {
		return options, workerNums
	}
	if c.Name != "" {
		options.Name = c.Name
	}
	if c.Topic != "" {
		options.Topic = c.Topic
	}
	if c.SubscriptionName != "" {
		options.SubscriptionName = c.SubscriptionName
	}
	if c.WorkerNums > 0 {
		workerNums = c.WorkerNums
	}
	return options, workerNums
}

func workerHandler(m []middleware.Middleware, event pubsub.Event) middleware.Handler {
	hc := func(ctx context.Context, req interface{}) (interface{}, error) {
		err := event.Handle(ctx, req.(pubsub.EventMsg))
		return nil, err
	}
	if len(m) == 0 {
		return hc
	}
	return middleware.Chain(m...)(hc)
}

func newHandler(ms []middleware.Middleware, e pubsub.Event, topic string, slowSeconds uint32) pubsub.Handler {
	return &handler{
		handler:         workerHandler(ms, e),
		topic:           topic,
		slowSeconds:     slowSeconds,
		msgHandlerTitle: fmt.Sprintf("[%s] Listener msg handler exec", topic),
	}
}

var _ pubsub.Handler = (*handler)(nil)

type handler struct {
	handler         middleware.Handler
	topic           string
	slowSeconds     uint32
	msgHandlerTitle string
}

func (h *handler) Handle(msg pubsub.Msg) {
	defer robot.Recover(h.msgHandlerTitle)
	start := time.Now()
	topic := h.topic
	publishTime := msg.PublishTime()
	sendStartTime := publishTime.UnixMilli()
	msgTransferTime := time.Since(publishTime).Milliseconds()

	// 构建上下文
	ctx := transport.NewServerContext(context.Background(), &Transport{
		endpoint:    topic,
		operation:   topic,
		reqHeader:   msg.Header(),
		replyHeader: headerCarrier{},
	})

	//打印开始日志
	xlog.MqLog().Infow2(ctx, map[string]interface{}{
		"component":       consumerLogBizTye,
		"topic":           topic,
		"key":             msg.Key(),
		"status":          "start",
		"msgId":           msg.MsgId(),
		"dataStr":         string(msg.Payload()),
		"fullData":        msg.FullData(),
		"header":          msg.Header(),
		"redeliveryCount": msg.RedeliveryCount(),
		"sendStartTime":   sendStartTime,
		"msgTransferTime": msgTransferTime,
		"msg":             fmt.Sprintf("consumer sqs %s start", topic),
	})

	// 开始执行业务
	_, err := h.handler(ctx, &eventMsg{Msg: msg})

	// 慢消息通知
	elapsed := time.Since(start)
	elapsedSeconds := uint32(elapsed.Seconds())
	if err != nil {
		// 打印业务结束错误日志
		xlog.MqLog().Errorw2(ctx, map[string]interface{}{
			"component": consumerLogBizTye,
			"topic":     topic,
			"key":       msg.Key(),
			"status":    "error",
			"msgId":     msg.MsgId(),
			"elapsed":   elapsed.Milliseconds(),
			"msg":       fmt.Sprintf("consumer sqs %s error", topic),
		}, fmt.Sprintf("%+v", err))
		if msg.RedeliveryCount() >= 10 {
			redeliveryRobotEnd(ctx, topic, msg, elapsedSeconds, err)
			ackWithErrorNotify(ctx, topic, msg)
		} else {
			if msg.RedeliveryCount() >= 2 {
				redeliveryRobot(ctx, topic, msg, elapsedSeconds, err)
			} else if elapsedSeconds >= h.slowSeconds {
				slowRobot(ctx, topic, msg, elapsedSeconds, err)
			}
			msg.NAck()
		}
	} else {
		if elapsedSeconds >= h.slowSeconds {
			slowRobot(ctx, topic, msg, elapsedSeconds, nil)
		}
		// 打印业务结束日志
		xlog.MqLog().Infow2(ctx, map[string]interface{}{
			"component": consumerLogBizTye,
			"topic":     topic,
			"key":       msg.Key(),
			"status":    "success",
			"msgId":     msg.MsgId(),
			"elapsed":   elapsed.Milliseconds(),
			"msg":       fmt.Sprintf("consumer sqs %s end", topic),
		})
		ackWithErrorNotify(ctx, topic, msg)
	}
}

func ackWithErrorNotify(ctx context.Context, topic string, msg pubsub.Msg) {
	// 首先只打印错误，以定位错误，暂不NAck重新消费
	err := msg.Ack()
	if err != nil {
		xlog.MqLog().Infow2(ctx, map[string]interface{}{
			"component": consumerLogBizTye,
			"topic":     topic,
			"key":       msg.Key(),
			"status":    "success",
			"msgId":     msg.MsgId(),
			"msg":       fmt.Sprintf("ack error %v", err),
		})
		xlog.Log().Warn(ctx, "pulsar ack error", err)
	}
}

func newListener(c pubsub.Consumer, messageChannel chan pulsar.ConsumerMessage, index int, topic string, slowSeconds uint32, handler pubsub.Handler) pubsub.Task {
	if slowSeconds < 600 {
		slowSeconds = 600
	}
	nowTime := time.Now()
	runStatusMsg := &sync.Map{}
	runStatusMsg.Store(pubsub.TaskStatusKey, pubsub.TaskStatusInit)
	runStatusMsg.Store(pubsub.TaskMessageStartTime, nowTime)
	runStatusMsg.Store(pubsub.TaskMessageEndTime, nowTime)
	return &listener{
		closeCh:         make(chan struct{}),
		runStatusMsg:    runStatusMsg,
		c:               c,
		messageChannel:  messageChannel,
		topic:           topic,
		index:           index,
		listenerId:      fmt.Sprintf("%s-%d", topic, index),
		slowSeconds:     float64(slowSeconds),
		handler:         handler,
		msgHandlerTitle: fmt.Sprintf("[%s] Listener[%d] msg handler", topic, index),
	}
}

type WorkerStatus struct {
	StartTime time.Time
}

var _ pubsub.Task = (*listener)(nil)

type listener struct {
	closeCh         chan struct{}
	runStatusMsg    *sync.Map
	c               pubsub.Consumer
	messageChannel  chan pulsar.ConsumerMessage
	topic           string
	index           int
	listenerId      string
	slowSeconds     float64
	handler         pubsub.Handler
	msgHandlerTitle string
}

func (l *listener) subMsgExec(msg pubsub.Msg) {
	defer robot.Recover(l.msgHandlerTitle, func() {
		l.runStatusMsg.Store(pubsub.TaskMessageEndTime, time.Now())
	})
	_workerMsgCountTotal.WithLabelValues(l.topic, l.listenerId).Inc()
	l.runStatusMsg.Store(pubsub.TaskMessageStartTime, time.Now())
	// 消费Consume消息
	l.handler.Handle(msg)
}
func (l *listener) subMsg() bool {
	defer robot.Recover(l.msgHandlerTitle)
	select {
	case <-l.closeCh:
		xlog.Log().Infof(context.Background(), "close, [%s] listener", l.topic)
		return true
	case msg, ok := <-l.messageChannel:
		if !ok {
			xlog.Log().Infof(context.Background(), "close, [%s] listener", l.topic)
			return true
		}
		l.subMsgExec(xpulsar.NewMsg(msg.Message, msg.Consumer))
	}
	return false
}

func (l *listener) Run() {
	go func(l *listener) {
		defer robot.Recover(l.msgHandlerTitle, func() {
			_workersCountTotal.WithLabelValues(l.topic).Dec()
			l.runStatusMsg.Store(pubsub.TaskStatusKey, pubsub.TaskStatusStop)
		})
		_workersCountTotal.WithLabelValues(l.topic).Inc()
		l.runStatusMsg.Store(pubsub.TaskStatusKey, pubsub.TaskStatusRunning)
		for {
			if l.subMsg() {
				return
			}
		}
	}(l)
}

func (l *listener) Close() {
	xroutines.RunSafe(func() {
		l.c.Close()
	})
	xroutines.RunSafe(func() {
		close(l.closeCh)
	})
}

func (l *listener) Id() string {
	return l.listenerId
}

func (l *listener) getStatus() pubsub.TaskStatus {
	value, _ := l.runStatusMsg.Load(pubsub.TaskStatusKey)
	return value.(pubsub.TaskStatus)
}

func (l *listener) Running() bool {
	defer xroutines.Recover()
	status := l.getStatus()
	return status == pubsub.TaskStatusRunning
}
func (l *listener) Status() (pubsub.TaskStatus, string) {
	defer xroutines.Recover()
	status := l.getStatus()
	if status != pubsub.TaskStatusRunning {
		return status, fmt.Sprintf("%s status %s", l.Id(), string(status))
	}
	startTimeInterface, _ := l.runStatusMsg.Load(pubsub.TaskMessageStartTime)
	endTimeInterface, _ := l.runStatusMsg.Load(pubsub.TaskMessageEndTime)
	if startTimeInterface != nil && endTimeInterface != nil {
		startTime := startTimeInterface.(time.Time)
		endTime := endTimeInterface.(time.Time)
		if startTime.After(endTime) {
			runSeconds := time.Since(startTime).Seconds()
			if runSeconds > l.slowSeconds {
				return pubsub.TaskStatusRunningSlow, fmt.Sprintf("%s 任务运行时长 %d seconds，config slowSeconds %d", l.Id(), int(runSeconds), int(l.slowSeconds))
			}
		}
	}
	return status, ""
}
func (l *listener) StatusStr() []string {
	defer xroutines.Recover()
	status := l.getStatus()

	startTimeStr := ""
	endTimeStr := ""
	lastRunTimeSeconds := -1
	startTimeInterface, _ := l.runStatusMsg.Load(pubsub.TaskMessageStartTime)
	endTimeInterface, _ := l.runStatusMsg.Load(pubsub.TaskMessageEndTime)
	if startTimeInterface != nil && endTimeInterface != nil {
		startTime := startTimeInterface.(time.Time)
		endTime := endTimeInterface.(time.Time)

		startTimeStr = startTime.Format("2006-01-02 15:04:05")
		endTimeStr = endTime.Format("2006-01-02 15:04:05")

		if startTime.After(endTime) {
			lastRunTimeSeconds = int(time.Since(startTime).Seconds())
		}
	}
	return []string{
		fmt.Sprintf("topic(%s)[index:%d](%s)[%s][%s][%d]", l.topic, l.index, status, startTimeStr, endTimeStr, lastRunTimeSeconds),
	}
}
