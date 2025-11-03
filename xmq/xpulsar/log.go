package xpulsar

import (
	"context"
	"fmt"
	"github.com/apache/pulsar-client-go/pulsar"
	log2 "github.com/apache/pulsar-client-go/pulsar/log"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/infinitas-plus/zw-go-kit/xlog"
)

func NewConsumerLogInterceptor() pulsar.ConsumerInterceptor {
	return &logConsumeInterceptor{}
}

type logConsumeInterceptor struct {
}

func (x *logConsumeInterceptor) BeforeConsume(message pulsar.ConsumerMessage) {
	xlog.Log().Infof(context.Background(), "[Pulsar consumer log:BeforeConsume] ProducerName[%s], ConsumerName:[%s], Topic:[%s], msgID:[%v], Payload:[%s],"+
		" MessageKey:[%s], PublishTime:[%v], RedeliveryCount:[%v], GetReplicatedFrom:[%s]", message.ProducerName(), message.Name(), message.Topic(), message.ID(), string(message.Payload()), message.Key(), message.PublishTime(), message.RedeliveryCount(), message.GetReplicatedFrom())
}

func (x *logConsumeInterceptor) OnAcknowledge(consumer pulsar.Consumer, msgID pulsar.MessageID) {
	xlog.Log().Infof(context.Background(), "[Pulsar consumer log:OnAcknowledge] ConsumerName:[%s], msgID:[%v]", consumer.Name(), msgID)
}

func (x *logConsumeInterceptor) OnNegativeAcksSend(consumer pulsar.Consumer, msgIDs []pulsar.MessageID) {
	xlog.Log().Infof(context.Background(), "[Pulsar consumer log:OnNegativeAcksSend] ConsumerName:[%s], msgID:[%v]", consumer.Name(), msgIDs)
}

func NewProduceInterceptor(logger *log.Helper) pulsar.ProducerInterceptor {
	return &logProduceInterceptor{logger: logger}
}

type logProduceInterceptor struct {
	logger *log.Helper
}

func (x *logProduceInterceptor) BeforeSend(producer pulsar.Producer, message *pulsar.ProducerMessage) {
	xlog.Log().Infof(context.Background(), "[Pulsar producer log:BeforeSend] ProducerName:[%s], Topic:[%s], Payload:[%s]", producer.Name(), producer.Topic(), string(message.Payload))
}

func (x *logProduceInterceptor) OnSendAcknowledgement(producer pulsar.Producer, message *pulsar.ProducerMessage, msgID pulsar.MessageID) {
	xlog.Log().Infof(context.Background(), "[Pulsar producer log:OnSendAcknowledgement] Producer:[%s], Topic:[%s], Payload:[%s], msgID:[%v]", producer.Name(), producer.Topic(), string(message.Payload), msgID)
}

type Logger struct {
	logger  log.Logger
	msgKey  string
	keyvals []interface{}
}

func NewLogger(level string, opts ...xlog.Option) *Logger {
	x := xlog.WrapZapLogger(level, opts...)
	return &Logger{logger: x, msgKey: "msg", keyvals: []interface{}{}}
}

func (l *Logger) withKeyVals(_ int, keyvals ...interface{}) *Logger {
	return &Logger{logger: l.logger, msgKey: "msg", keyvals: append(l.keyvals, keyvals...)}
}

func (l *Logger) SubLogger(fields log2.Fields) log2.Logger {
	kv := make([]interface{}, 0, len(fields)*2)
	for k, v := range fields {
		kv = append(kv, k, v)
	}
	return l.withKeyVals(0, kv...)
}

func (l *Logger) WithFields(fields log2.Fields) log2.Entry {
	kv := make([]interface{}, 0, len(fields)*2)
	for k, v := range fields {
		kv = append(kv, k, v)
	}
	return l.withKeyVals(0, kv...)
}

func (l *Logger) WithField(name string, value interface{}) log2.Entry {
	return l.withKeyVals(0, name, value)
}

func (l *Logger) WithError(err error) log2.Entry {
	return l.withKeyVals(0, "error", err)
}

func (l *Logger) Log(level log.Level, keyvals ...interface{}) {
	_ = l.logger.Log(level, append(l.keyvals, keyvals...)...)
}

func (l *Logger) Debug(args ...interface{}) {
	// l.Log(log.LevelDebug, l.msgKey, fmt.Sprint(args...))
}

func (l *Logger) Info(args ...interface{}) {
	l.Log(log.LevelInfo, l.msgKey, fmt.Sprint(args...))
}

func (l *Logger) Warn(args ...interface{}) {
	l.Log(log.LevelWarn, l.msgKey, fmt.Sprint(args...))
}

func (l *Logger) Error(args ...interface{}) {
	l.Log(log.LevelError, l.msgKey, fmt.Sprint(args...))
}

func (l *Logger) Debugf(format string, args ...interface{}) {
	// l.Log(log.LevelDebug, l.msgKey, fmt.Sprintf(format, args...))
}

func (l *Logger) Infof(format string, args ...interface{}) {
	l.Log(log.LevelInfo, l.msgKey, fmt.Sprintf(format, args...))
}

func (l *Logger) Warnf(format string, args ...interface{}) {
	l.Log(log.LevelWarn, l.msgKey, fmt.Sprintf(format, args...))
}

func (l *Logger) Errorf(format string, args ...interface{}) {
	l.Log(log.LevelError, l.msgKey, fmt.Sprintf(format, args...))
}
