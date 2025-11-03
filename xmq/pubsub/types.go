package pubsub

import (
	"context"
	"time"
)

type TaskStatus string

const (
	TaskStatusKey                    = "task_status"
	TaskMessageStartTime             = "task_message_start_time"
	TaskMessageEndTime               = "task_message_end_time"
	TaskStatusInit        TaskStatus = "init"
	TaskStatusRunning     TaskStatus = "Running"
	TaskStatusRunningSlow TaskStatus = "RunningSlow"
	TaskStatusStop        TaskStatus = "Stop"
)

type Task interface {
	Run()
	Close()
	Id() string
	Running() bool
	Status() (TaskStatus, string)
	StatusStr() []string
}

type Handler interface {
	Handle(msg Msg)
}

type EventMsg interface {
	Payload() []byte
	PayloadToData(i interface{}) error
	MsgId() string
	Key() string
	RedeliveryCount() uint32
	IsReplicated() bool
}

type Event interface {
	Handle(ctx context.Context, msg EventMsg) error
}

type Producer interface {
	Send(ctx context.Context, key string, payload []byte, deliverAfter time.Duration, header map[string]string) (string, error)
	SendSync(ctx context.Context, key string, payload []byte, deliverAfter time.Duration, header map[string]string, callback func(msgId string, err error)) error
	Close()
}

type Consumer interface {
	Consume(ctx context.Context) (Msg, error)
	Close()
}

type Msg interface {
  Ack() error
	NAck()
	PublishTime() time.Time
	Payload() []byte
	Header() map[string]string
	Key() string
	MsgId() string
	FullData() string
	RedeliveryCount() uint32
	IsReplicated() bool
}
