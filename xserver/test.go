package xserver

import (
	"context"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xcontainer"
)

const KindTest transport.Kind = "test"

type TestServer interface {
	Run(f func(ctx context.Context) error)
}
type testServer struct {
	middlewares      []middleware.Middleware
	testServerConfig *xconfig.TestServer
}

func (t testServer) Run(f func(ctx context.Context) error) {
	_, err := middleware.Chain(t.middlewares...)(func(ctx context.Context, req interface{}) (interface{}, error) {
		return nil, f(ctx)
	})(transport.NewServerContext(context.Background(), &Transport{
		endpoint:    "test",
		operation:   "test",
		reqHeader:   t.testServerConfig.Header,
		replyHeader: nil,
	}), nil)
	if err != nil {
		panic(err)
	}
}

func RunTest(f func(ctx context.Context) error) {
	err := xcontainer.SimpleInvoke(func(t TestServer) {
		t.Run(f)
	})
	if err != nil {
		panic(err)
	}
}

func NewTestServer(testServerConfig *xconfig.TestServer, out ...middleware.Middleware) TestServer {

	return &testServer{
		middlewares:      out,
		testServerConfig: testServerConfig,
	}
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
	for k := range h {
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
	return KindTest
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
