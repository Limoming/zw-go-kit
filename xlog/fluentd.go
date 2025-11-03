package xlog

import (
	"context"
	"github.com/fluent/fluent-logger-golang/fluent"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xheader"
	"github.com/infinitas-plus/zw-go-kit/xid"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
	"github.com/mitchellh/mapstructure"
	"time"
)

const (
	OrderingLogTag           = "log.audit.ordering"
	OrderingLogApplicationId = "ordering"

	DeviceLogTag           = "log.audit.device"
	DeviceLogApplicationId = "device"
)

var deviceLogType = &LogType{
	logFunction: &LogFunction{
		id:   "device",
		name: "设备",
		tags: []string{},
	},
	id:   "device.info",
	name: "设备信息保存",
}

type AuditLogEvent struct {
	Tag           string            `json:"tag,omitempty" mapstructure:"tag"`                     // Tag
	Id            string            `json:"id,omitempty" mapstructure:"id"`                       // 事件ID
	RequestId     string            `json:"requestId,omitempty" mapstructure:"requestId"`         // 请求ID
	OperatorName  string            `json:"operatorName,omitempty" mapstructure:"operatorName"`   // 操作员名称
	OperatorType  string            `json:"operatorType,omitempty" mapstructure:"operatorType"`   // 操作员类型
	OperatorId    string            `json:"operatorId,omitempty" mapstructure:"operatorId"`       // 操作员ID
	ApplicationId string            `json:"applicationId,omitempty" mapstructure:"applicationId"` // 应用ID
	FunctionType  string            `json:"functionType,omitempty" mapstructure:"functionType"`   // 功能板块，比如订单
	LogType       string            `json:"logType,omitempty" mapstructure:"logType"`             // 日志类型，功能板块下的小分类
	DataId        string            `json:"dataId,omitempty" mapstructure:"dataId"`               // 数据id
	Ip            string            `json:"ip,omitempty" mapstructure:"ip"`                       // ip
	Ua            string            `json:"ua,omitempty" mapstructure:"ua"`                       // ua
	Payload       string            `json:"payload,omitempty" mapstructure:"payload"`             // 消息内容
	Metadata      map[string]string `json:"metadata,omitempty" mapstructure:"metadata"`           // 扩展数据
	CreatedAt     int64             `json:"createdAt,omitempty" mapstructure:"createdAt"`         // 创建时间
}

// TdAgent FluentAgent
var TdAgent *fluent.Fluent

func NewFluentAgent(bootStrap *xconfig.Bootstrap) {
	c := bootStrap.Fluent
	config := fluent.Config{
		FluentPort:             c.Port,
		FluentHost:             c.Host,
		WriteTimeout:           10 * time.Second,
		Async:                  true,
		AsyncReconnectInterval: 10 * 60 * 1000, // 10分钟重新连接
	}
	logger, err := fluent.New(config)
	if err != nil {
		panic(err)
	}
	TdAgent = logger
}

func CloseFluentAgent() {
	if TdAgent != nil {
		TdAgent.Close()
	}
}

func AuditLog(ctx context.Context, evt *AuditLogEvent) error {
	if evt.FunctionType == "ordering.order" {
		evt.Tag = "log.audit.ordering.retain"
	}

	m := make(map[string]interface{})
	err := mapstructure.Decode(evt, &m)
	if err != nil {
		return err //nolint:wrapcheck
	}
	m["clientInfo"] = getLogMetaInfo(ctx)
	return fdLog(evt.Tag, m)
}

func fdLog(tag string, m map[string]interface{}) error {
	if TdAgent != nil {
		err := TdAgent.Post(tag, m)
		_metricFluentRequests.WithLabelValues(tag).Inc()
		if err != nil {
			_metricFluentRequests.WithLabelValues(tag, err.Error()).Inc()
			return err //nolint:wrapcheck
		}
	}
	return nil
}

func AuditLogEventId() string {
	return xid.NextObjectId("evt")
}
func AddAuditLog(ctx context.Context, logTag string, applicationId string, logType *LogType, dataId string, payload string, metadata map[string]string) error {
	return AddAuditLogOperator(ctx, logTag, applicationId, GetOperator(ctx), logType, dataId, payload, metadata)
}
func AddAuditLogOperator(ctx context.Context, logTag string, applicationId string, operator xconstant.Operator, logType *LogType, dataId string, payload string, metadata map[string]string) error {
	return AddAuditLogFull(ctx, logTag, applicationId, operator.GetOperatorType(), operator.GetOperatorId(), operator.GetOperatorName(), logType, dataId, payload, MergeMetadata(operator.GetOperatorFixMetadataKvs(), metadata))
}
func AddAuditLogFull(ctx context.Context, logTag string, applicationId string, operatorType xconstant.OperatorType, operatorId string, operatorName string, logType *LogType, dataId string, payload string, metadata map[string]string) error {
	return addAuditLogFull(ctx, logTag, applicationId, operatorType, operatorId, operatorName, logType, dataId, payload, metadata)
}

func addAuditLogFull(ctx context.Context, logTag string, applicationId string, operatorType xconstant.OperatorType, operatorId string, operatorName string, logType *LogType, dataId string, payload string, metadata map[string]string) error {
	return AuditLog(ctx, &AuditLogEvent{
		Tag:           logTag,
		Id:            AuditLogEventId(),
		RequestId:     TraceId(ctx),
		OperatorName:  operatorName,
		OperatorType:  operatorType.String(),
		OperatorId:    operatorId,
		ApplicationId: applicationId,
		FunctionType:  logType.FuncId(),
		LogType:       logType.Id(),
		DataId:        dataId,
		Ip:            xheader.Ip(ctx),
		Ua:            xheader.Ua(ctx),
		Payload:       payload,
		Metadata:      metadata,
		CreatedAt:     time.Now().UnixMilli(),
	})
}

func LogDevice(ctx context.Context) {
	defer func() {
		if p := recover(); p != nil {
			Log().Errorf(context.Background(), "panic msg [%v] stacktrace [%s]", p, xerror.PrintStackInfo())
		}
	}()

	deviceId := xmeta.DeviceId(ctx)
	logType := deviceLogType
	if err := addAuditLogFull(ctx, DeviceLogTag, DeviceLogApplicationId, xconstant.OperatorTypeSystem, xconstant.OperatorTypeSystemOperatorId, "",
		logType, deviceId, "设备信息保存", map[string]string{}); err != nil {
		Log().Errorw(ctx, map[string]string{
			"logFunction": logType.FuncId(),
			"logType":     logType.Id(),
			"deviceId":    deviceId,
			"msg":         "设备信息保存",
		})
	}
}
