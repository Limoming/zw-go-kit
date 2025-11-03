package xclient

import (
	"context"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xmetric"
	"net/http"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	clientOpts := []khttp.ClientOption{
		khttp.WithEndpoint("https://www.sms123.net"),
		khttp.WithMiddleware(tracing.Client(), xmetric.Client(), func(handler middleware.Handler) middleware.Handler {
			return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
				reply, err = handler(ctx, req)
				if err != nil {
					println(err)
				}
				return
			}
		}),
		// 被调用方200响应体包含错误，所以重写。
		khttp.WithResponseDecoder(Sms123HttpClientResponseDecoder),
		khttp.WithTimeout(20 * time.Second),
	}
	client, err := khttp.NewClient(context.Background(), clientOpts...)
	if err != nil {
		return
	}
	httpClient := NewSms123HttpClient(client)
	req := RecipientRequest{
		ApiKey:         "123",
		Recipients:     "345",
		MessageContent: "678",
		ReferenceID:    "123456789",
	}
	recipient, err := httpClient.SingleRecipient(context.Background(), &req)
	println(recipient, err)
}

type Sms123HttpClient struct {
	cc *khttp.Client
}

func NewSms123HttpClient(client *khttp.Client) *Sms123HttpClient {
	return &Sms123HttpClient{client}
}

const Sms123Ok = "ok"
const Sms123Error = "error"

func Sms123HttpClientResponseDecoder(ctx context.Context, res *http.Response, out interface{}) error {
	err := khttp.DefaultResponseDecoder(ctx, res, out)
	if err != nil {
		return err
	}
	resp := out.(*RecipientResponse)
	if resp.Status == Sms123Error {
		return xerror.NewBadReasonRequest(resp.MsgCode, resp.StatusMsg)
	}
	return nil
}

type RecipientRequest struct {
	ApiKey         string `json:"apiKey,omitempty" form:"apiKey"`
	Recipients     string `json:"recipients" form:"recipients"`
	MessageContent string `json:"messageContent" form:"messageContent"`
	ReferenceID    string `json:"referenceID" form:"referenceID"`
}

type RecipientResponse struct {
	Status      string `json:"status"`
	MsgCode     string `json:"msgCode"`
	StatusMsg   string `json:"statusMsg"`
	ReferenceID string `json:"referenceID"`
	Balance     string `json:"balance"`
	Data        string `json:"data"`
}

func (c *Sms123HttpClient) SingleRecipient(ctx context.Context, in *RecipientRequest, opts ...khttp.CallOption) (*RecipientResponse, error) {
	var out RecipientResponse
	path := "/api/send.php"
	opts = append(opts, khttp.Operation("/Sms123/SingleRecipient"))
	opts = append(opts, khttp.PathTemplate(path))
	err := c.cc.Invoke(ctx, "GET", path, nil, &out, opts...)
	if err != nil {
		return nil, err
	}
	return &out, err
}
