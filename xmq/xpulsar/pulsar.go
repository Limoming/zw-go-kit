package xpulsar

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/apache/pulsar-client-go/pulsar"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xmq/pubsub"
	pkgerrors "github.com/pkg/errors"
	"sync"
	"time"
)

func NewMsg(message pulsar.Message,
	consumer pulsar.Consumer) pubsub.Msg {
	return &msg{
		Message:  message,
		Consumer: consumer,
	}
}

type msg struct {
	pulsar.Message
	pulsar.Consumer
}

func (m *msg) Ack() error {
	return m.Consumer.Ack(m.Message) //nolint:wrapcheck
}

func (m *msg) NAck() {
	m.Consumer.Nack(m.Message)
}

func (m *msg) PublishTime() time.Time {
	return m.Message.PublishTime()
}
func (m *msg) Payload() []byte {
	return m.Message.Payload()
}
func (m *msg) Header() map[string]string {
	return m.Message.Properties()
}
func (m *msg) Key() string {
	return m.Message.Key()
}

func (m *msg) MsgId() string {
	return fmt.Sprintf("%s", m.Message.ID())
}
func (m *msg) FullData() string {
	bytes, _ := json.Marshal(m.Message)
	return string(bytes)
}
func (m *msg) RedeliveryCount() uint32 {
	return m.Message.RedeliveryCount()
}
func (m *msg) IsReplicated() bool {
	return m.Message.IsReplicated()
}

func NewProducer(client pulsar.Client, options pulsar.ProducerOptions) (pubsub.Producer, error) {
	p, err := client.CreateProducer(options)
	if err != nil {
		return nil, pkgerrors.WithStack(err)
	}
	return &producer{p: p}, nil
}

type producer struct {
	p    pulsar.Producer
	once sync.Once
}

func (p *producer) Close() {
	p.once.Do(func() {
		p.p.Close()
	})
}

func (p *producer) Send(ctx context.Context, key string, payload []byte, deliverAfter time.Duration, header map[string]string) (string, error) {
	send, err := p.p.Send(ctx, &pulsar.ProducerMessage{
		Payload:      payload,
		Key:          key,
		DeliverAfter: deliverAfter,
		Properties:   header,
	})
	if err != nil {
		return "", pkgerrors.WithStack(err)
	}
	return fmt.Sprintf("%s", send), nil
}

func (p *producer) SendSync(ctx context.Context, key string, payload []byte, deliverAfter time.Duration, header map[string]string, callback func(msgId string, err error)) error {
	if callback == nil {
		return xerror.NewInternalServer("callback is nil")
	}
	p.p.SendAsync(ctx, &pulsar.ProducerMessage{
		Payload: payload,
		Key:     key,
		// OrderingKey:  key,
		DeliverAfter: deliverAfter,
		Properties:   header,
	}, func(id pulsar.MessageID, message *pulsar.ProducerMessage, err error) {
		if err != nil {
			callback("", err)
			return
		}
		callback(fmt.Sprintf("%s", id), nil)
	})
	return nil
}

func NewConsumer(c pulsar.Client, options pulsar.ConsumerOptions) (pubsub.Consumer, error) {
	s, err := c.Subscribe(options)
	if err != nil {
		return nil, pkgerrors.WithStack(err)
	}
	return &consumer{
		c: s,
	}, nil

}

type consumer struct {
	c         pulsar.Consumer
	closeOnce sync.Once
}

func (c *consumer) Consume(ctx context.Context) (pubsub.Msg, error) {
	receive, err := c.c.Receive(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck
	}
	return &msg{
		Message:  receive,
		Consumer: c.c,
	}, nil
}

func (c *consumer) Close() {
	c.closeOnce.Do(func() {
		c.c.Close()
	})
}
