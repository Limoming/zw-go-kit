package xlog

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport"
	"testing"
)

func TestLog(t *testing.T) {
	logger := WrapZapLogger("info")
	h := log.NewHelper(logger)
	h.Infow("order_id", "1", "span", "1")
	h.Errorf("商家：%s", "23456")
}

func TestLogBiz(t *testing.T) {
	// ctx := mdcLoggerContext(context.Background())
	// _ = InitLogHelper("info")
	// h := Log()

	// h.Info(ctx, "1111")
	// h.Info(ctx, "22222")
	//
	// MDC(ctx, "11", "111")
	// h.Biz("业务1", "业务2", 1).Info(ctx)
	// MDCDelete(ctx, "11")
	// logBizInfo := NewLogBizInfo("业务1", "业务2", 1, "k1", "v1", "k2", "v2")
	// h.BizInfo(logBizInfo, "k3", "v3", "k2", "v22").Info(ctx, "1111")
	// h.BizInfo(logBizInfo, "k3", "v3", "k2", "v22").Error(ctx, xerror.NewBadRequest(""))
}

func TestNewZapLog(t *testing.T) {
	l, _ := newZapLog("debug")

	l.Info("xxx")
	//fmt.Printf("enabled log level err  %+v \n", printStackInfo(100))
}

func TestAuditLog(t *testing.T) {
	// c := &xconfig.Bootstrap{
	// 	Fluent: &xconfig.Fluent{
	// 		Port: 24224,
	// 		Host: "localhost",
	// 	},
	// }
	// NewFluentAgent(c)
	// defer CloseFluentAgent()
	//
	// tag := "log.audit.iam"
	// evt := &AuditLogEvent{
	// 	Tag:           tag,
	// 	Id:            xid.NextObjectId("evt"),
	// 	RequestId:     xid.NextObjectId("r"),
	// 	OperatorId:    "10000",
	// 	ApplicationId: "iam",
	// 	FunctionType:  "users",
	// 	LogType:       "users.list",
	// 	DataId:        xid.NextObjectId("csr"),
	// 	Ip:            "127.0.0.1",
	// 	Ua:            "ua",
	// 	Payload:       "this is payload",
	// 	CreatedAt:     time.Now().UnixMilli(),
	// }
	// err := AuditLog(evt)
	// if err != nil {
	// 	panic(err)
	// }
}

type headerCarrier map[string]string

func (h headerCarrier) Get(key string) string {
	if v, ok := h[key]; ok {
		return v
	}
	return ""
}

func (h headerCarrier) Set(key string, value string) {
	h[key] = value
}

func (h headerCarrier) Keys() []string {
	keys := make([]string, 0, len(h))
	for k, _ := range h {
		keys = append(keys, k)
	}
	return keys
}

type Transport struct {
	endpoint    string
	operation   string
	reqHeader   headerCarrier
	replyHeader headerCarrier
}

func (t Transport) Kind() transport.Kind {
	return "xxx"
}

func (t Transport) Endpoint() string {
	return t.endpoint
}

func (t Transport) Operation() string {
	return t.operation
}

func (t Transport) RequestHeader() transport.Header {
	return t.reqHeader
}

func (t Transport) ReplyHeader() transport.Header {
	return t.replyHeader
}

func TestX(t *testing.T) {
	// h := headerCarrier{}
	// h.Set("Traceparent", "00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01")
	// ctx := transport.NewServerContext(context.Background(), &Transport{
	// 	endpoint:    "",
	// 	operation:   "",
	// 	reqHeader:   h,
	// 	replyHeader: nil,
	// })
	// traceId := GetTraceIdWithContextHeader(ctx)
	// fmt.Println(traceId)
}
