package xmq

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/apache/pulsar-client-go/pulsar"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xmq/pubsub"
	"github.com/infinitas-plus/zw-go-kit/xmq/xpulsar"
	"github.com/infinitas-plus/zw-go-kit/xroutines"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"time"
)

var defaultProducers ProducerClient

const producerLogBizTye = "MqProducer"

type ProducerClient interface {
	Send(ctx context.Context, name string, key string, data interface{}, deliverAfter time.Duration) (string, error)
	SendSync(ctx context.Context, name string, key string, data interface{}, deliverAfter time.Duration, callback func(msgId string, err error)) error
}

func Send(ctx context.Context, name string, key string, data interface{}, deliverAfter time.Duration) (string, error) {
	return Producer().Send(ctx, name, key, data, deliverAfter)
}
func SendSync(ctx context.Context, name string, key string, data interface{}, deliverAfter time.Duration, callback func(msgId string, err error)) error {
	return Producer().SendSync(ctx, name, key, data, deliverAfter, callback)
}
func SendSyncRetry(ctx context.Context, name string, key string, data interface{}, deliverAfter time.Duration, retryMaxTimeSecond uint, callback func(msgId string, err error)) error {
	return sendSyncRetry(ctx, name, key, data, deliverAfter, time.Now(), retryMaxTimeSecond, callback)
}
func sendSyncRetry(ctx context.Context, name string, key string, data interface{}, deliverAfter time.Duration, startTime time.Time, retryMaxTimeSecond uint, callback func(msgId string, err error)) error {
	return Producer().SendSync(ctx, name, key, data, deliverAfter, func(msgId string, err error) {
		if err != nil && time.Since(startTime).Seconds() < float64(retryMaxTimeSecond) {
			time.Sleep(3 * time.Second)
			_ = sendSyncRetry(ctx, name, key, data, deliverAfter, startTime, retryMaxTimeSecond, callback)
			return
		}
		callback(msgId, err)
	})
}

func Producer() ProducerClient {
	return defaultProducers
}

func producerSendHandler(m []middleware.Middleware) middleware.Handler {
	hc := func(ctx context.Context, req interface{}) (interface{}, error) {
		var header map[string]string
		if otr, ok := transport.FromClientContext(ctx); ok {
			tr := otr.(*Transport)
			header = tr.header()
		}
		producerInfo := req.(*TransportProducerInfo)
		var (
			msg []byte
			err error
		)
		if d, ok := producerInfo.Data.(Encoder); ok {
			msg = d.Encode(ctx)
		} else {
			msg, err = json.Marshal(producerInfo.Data)
		}
		if err != nil {
			return "", err
		}
		return producerInfo.Producer.Send(ctx, producerInfo.Key, msg, producerInfo.DeliverAfter, header)
	}
	if len(m) == 0 {
		return hc
	}
	return middleware.Chain(m...)(hc)
}
func producerSendSyncHandler(m []middleware.Middleware) middleware.Handler {
	hc := func(ctx context.Context, req interface{}) (interface{}, error) {
		var header map[string]string
		if otr, ok := transport.FromClientContext(ctx); ok {
			tr := otr.(*Transport)
			header = tr.header()
		}
		producerInfo := req.(*TransportProducerSyncInfo)
		name := producerInfo.Name
		key := producerInfo.Key
		data := producerInfo.Data
		deliverAfter := producerInfo.DeliverAfter
		var (
			msg []byte
			err error
		)
		if d, ok := data.(Encoder); ok {
			msg = d.Encode(ctx)
		} else {
			msg, err = json.Marshal(data)
		}
		if err != nil {
			return "", err
		}
		err = producerInfo.Producer.SendSync(ctx, key, msg, deliverAfter, header, func(msgId string, err error) {
			daraStr := EncoderDataStr(ctx, data)
			elapsed := time.Since(producerInfo.StartTime)
			if err != nil {
				mqSendError(ctx, name, int(elapsed.Seconds()), err)
				xlog.MqLog().Errorw2(ctx, map[string]interface{}{
					"component":    producerLogBizTye,
					"topic":        name,
					"key":          key,
					"sendType":     "sync",
					"status":       "error",
					"dataStr":      daraStr,
					"deliverAfter": deliverAfter,
					"elapsed":      elapsed.Milliseconds(),
					"msg":          fmt.Sprintf("send sqs sync %s error", name),
				}, fmt.Sprintf("%+v", err))
			} else {
				xlog.MqLog().Infow2(ctx, map[string]interface{}{
					"component":    producerLogBizTye,
					"topic":        name,
					"key":          key,
					"sendType":     "sync",
					"status":       "success",
					"dataStr":      daraStr,
					"deliverAfter": deliverAfter,
					"msgId":        msgId,
					"elapsed":      elapsed.Milliseconds(),
					"msg":          fmt.Sprintf("send sqs sync %s success", name),
				})
			}
			producerInfo.Callback(msgId, err)
		})
		return nil, err
	}
	if len(m) == 0 {
		return hc
	}
	return middleware.Chain(m...)(hc)
}

type Producers struct {
	p               map[string]pubsub.Producer
	client          pulsar.Client
	logger          *log.Helper
	sendHandler     middleware.Handler
	sendSyncHandler middleware.Handler
}

type Encoder interface {
	Encode(ctx context.Context) []byte
}

func NewProducer(c *xconfig.Bootstrap, ms []middleware.Middleware, topics ...string) (*Producers, error) {
	client := newClient(c.PubSub)
	p := make(map[string]pubsub.Producer)

	for _, topic := range topics {
		if _, ok := p[topic]; !ok {
			producer, err := xpulsar.NewProducer(client, pulsar.ProducerOptions{
				Topic: wrapTopic(topic),
				//Interceptors: pulsar.ProducerInterceptors{xpulsar.NewProduceInterceptor(log.NewHelper(logger))},
			})
			if err != nil {
				return nil, err
			}
			p[topic] = producer
		}
	}
	rst := &Producers{
		p:               p,
		client:          client,
		logger:          log.NewHelper(xlog.WrapZapLogger(xlog.LogLevel(), xlog.AddZapOption(zap.AddCallerSkip(3), zap.AddStacktrace(zapcore.DPanicLevel)))),
		sendHandler:     producerSendHandler(ms),
		sendSyncHandler: producerSendSyncHandler(ms),
	}
	return rst, nil
}
func InitDefaultProducer(p ProducerClient) {
	defaultProducers = p
}

type TransportProducerInfo struct {
	StartTime    time.Time
	Name         string
	Key          string
	Producer     pubsub.Producer
	Data         interface{}
	DeliverAfter time.Duration
}

type TransportProducerSyncInfo struct {
	StartTime    time.Time
	Name         string
	Key          string
	Producer     pubsub.Producer
	Data         interface{}
	DeliverAfter time.Duration
	Callback     func(msgId string, err error)
}

func EncoderDataStr(ctx context.Context, data interface{}) string {
	defer xroutines.Recover()
	var dataStr []byte
	if d, ok := data.(Encoder); ok {
		dataStr = d.Encode(ctx)
	} else {
		dataStr, _ = json.Marshal(data)
	}
	return string(dataStr)
}
func (p *Producers) Send(ctx context.Context, name string, key string, data interface{}, deliverAfter time.Duration) (string, error) {
	start := time.Now()
	producer, ok := p.p[name]
	if !ok {
		mqSendNotProducer(ctx, name)
		return "", xerror.NewNotFoundBadRequest("[%s] producer", name)
	}

	reqHeader := make(map[string]string, 3)

	msgId, err := p.sendHandler(transport.NewClientContext(ctx, &Transport{
		endpoint:    name,
		operation:   name,
		reqHeader:   reqHeader,
		replyHeader: headerCarrier{},
	}), &TransportProducerInfo{
		StartTime:    start,
		Name:         name,
		Key:          key,
		Producer:     producer,
		Data:         data,
		DeliverAfter: deliverAfter,
	})
	daraStr := EncoderDataStr(ctx, data)
	elapsed := time.Since(start)
	if err != nil {
		xlog.MqLog().Errorw2(ctx, map[string]interface{}{
			"component":    producerLogBizTye,
			"topic":        name,
			"key":          key,
			"sendType":     "async",
			"status":       "error",
			"dataStr":      daraStr,
			"deliverAfter": deliverAfter,
			"elapsed":      elapsed.Milliseconds(),
			"msg":          fmt.Sprintf("send sqs %s error", name),
		}, fmt.Sprintf("%+v", err))
		mqSendError(ctx, name, int(elapsed.Seconds()), err)
		return "", err
	}
	xlog.MqLog().Infow2(ctx, map[string]interface{}{
		"component":    producerLogBizTye,
		"topic":        name,
		"key":          key,
		"sendType":     "async",
		"status":       "success",
		"dataStr":      daraStr,
		"deliverAfter": deliverAfter,
		"msgId":        msgId,
		"elapsed":      elapsed.Milliseconds(),
		"msg":          fmt.Sprintf("send sqs %s success", name),
	})
	return msgId.(string), nil
}

func (p *Producers) SendSync(ctx context.Context, name string, key string, data interface{}, deliverAfter time.Duration, callback func(msgId string, err error)) error {
	start := time.Now()
	producer, ok := p.p[name]
	if !ok {
		mqSendNotProducer(ctx, name)
		return xerror.NewNotFoundBadRequest("[%s] producer", name)
	}

	reqHeader := make(map[string]string, 3)

	_, err := p.sendSyncHandler(transport.NewClientContext(ctx, &Transport{
		endpoint:    name,
		operation:   name,
		reqHeader:   reqHeader,
		replyHeader: headerCarrier{},
	}), &TransportProducerSyncInfo{
		StartTime:    start,
		Name:         name,
		Key:          key,
		Producer:     producer,
		Data:         data,
		DeliverAfter: deliverAfter,
		Callback:     callback,
	})
	if err != nil {
		daraStr := EncoderDataStr(ctx, data)
		elapsed := time.Since(start)
		xlog.MqLog().Errorw2(ctx, map[string]interface{}{
			"component":    producerLogBizTye,
			"topic":        name,
			"key":          key,
			"sendType":     "sync",
			"status":       "error",
			"dataStr":      daraStr,
			"deliverAfter": deliverAfter,
			"elapsed":      elapsed.Milliseconds(),
			"msg":          fmt.Sprintf("send sqs sync %s error", name),
		}, fmt.Sprintf("%+v", err))
		mqSendError(ctx, name, int(elapsed.Seconds()), err)
		return err
	}
	return nil
}

func (p *Producers) Start(ctx context.Context) error {
	p.logger.Infof("[PUB] producers starting")
	return nil
}

func (p *Producers) Stop(context.Context) error {
	/*	p.logger.Infof("[PUB] producers stopping")
		p.once.Do(func() {
			for _, v := range p.p {
				v.Close()
			}
			p.client.Close()
		})
		p.logger.Infof("[PUB] producers stopped")*/
	return nil
}
