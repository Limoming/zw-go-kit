package xclient

import (
	"context"
	"errors"
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/google/go-querystring/query"
	pkgerrors "github.com/pkg/errors"
	"net/url"
	"reflect"
	"time"
)

func RestClientDefaultResponseMiddleware(client *resty.Client, response *resty.Response) error {
	if response.IsError() {
		return pkgerrors.WithStack(errors.New(response.String()))
	}
	return nil
}

type ErrorResultConstructor func() interface{}

type RestClient struct {
	Schema      string
	Name        string
	Port        int32
	endpoint    string
	httpClient  *resty.Client
	errorResult ErrorResultConstructor
}

type Request struct {
	Uri    string
	Params interface{}
	Data   interface{}
	Dest   interface{}
	Header map[string]string
}

func newHttpClient() *resty.Client {
	client := resty.New()
	client.OnAfterResponse(RestClientDefaultResponseMiddleware)
	client.SetTimeout(10 * time.Second)
	return client
}

func NewRestClient(schema string, name string, port int32, errorResult ErrorResultConstructor) *RestClient {
	endpoint := fmt.Sprintf("%s://%s:%d", schema, name, port)
	client := newHttpClient()
	return &RestClient{
		Schema:      schema,
		Name:        name,
		Port:        port,
		endpoint:    endpoint,
		httpClient:  client,
		errorResult: errorResult,
	}
}

func NewWithClient(schema string, name string, port int32, errorResult ErrorResultConstructor, httpClient *resty.Client) *RestClient {
	endpoint := fmt.Sprintf("%s://%s:%d", schema, name, port)
	return &RestClient{
		Schema:      schema,
		Name:        name,
		Port:        port,
		endpoint:    endpoint,
		httpClient:  httpClient,
		errorResult: errorResult,
	}
}

func EmptyError() interface{} {
	return &struct {
	}{}
}

func (r *RestClient) GetRestyClient() *resty.Client {
	return r.httpClient
}

func (r *RestClient) GetEndpoint() string {
	return r.endpoint
}

func (r *RestClient) GetServiceName() string {
	return r.GetName()
}

func (r *RestClient) GetName() string {
	return r.Name
}

func (r *RestClient) GetServicePort() int32 {
	return r.Port
}

func (r *RestClient) GetUrl(uri string) string {
	return r.endpoint + uri
}

func (r *RestClient) Debug(debug bool) *RestClient {
	r.httpClient.Debug = debug
	return r
}

func MapInterfaceValueToString(mapInterface map[string]interface{}) map[string]string {
	mapString := make(map[string]string)
	for key, value := range mapInterface {
		strKey := fmt.Sprintf("%v", key)
		strValue := fmt.Sprintf("%v", value)
		mapString[strKey] = strValue
	}
	return mapString
}

func GetMapToUrlValues(params interface{}) (url.Values, error) {
	if params == nil {
		return url.Values{}, nil
	}
	switch m := params.(type) {
	case url.Values:
		return params.(url.Values), nil
	case map[string]string:
		mv := make(url.Values)
		for k, v := range m {
			mv.Add(k, v)
		}
		return mv, nil
	case map[string]interface{}:
		mv := make(url.Values)
		for k, v := range m {
			value := reflect.ValueOf(v)
			if value.Kind() == reflect.Slice {
				l := value.Len()
				for i := 0; i < l; i++ {
					interValue := value.Index(i).Interface()
					mv.Add(k, fmt.Sprintf("%v", interValue))
				}
			} else {
				mv.Add(k, fmt.Sprintf("%v", v))
			}
		}
		return mv, nil
	default:
		values, err := query.Values(params)
		if err != nil {
			return nil, pkgerrors.WithStack(err)
		}
		return values, nil
	}
}

func (r *RestClient) Get(ctx context.Context, req *Request) error {
	mv, err := GetMapToUrlValues(req.Params)
	if err != nil {
		return err
	}
	header := buildHeader(ctx, req.Header)

	_, err = r.httpClient.R().
		EnableTrace().
		SetQueryParamsFromValues(mv).
		SetResult(req.Dest).
		SetHeaders(header).
		SetError(r.errorResult()).
		Get(r.GetUrl(req.Uri))
	if err != nil {
		return pkgerrors.WithStack(err)
	}
	return nil
}

func (r *RestClient) PostForm(ctx context.Context, req *Request) error {
	mv, err := GetMapToUrlValues(req.Data)
	if err != nil {
		return err
	}
	header := buildHeader(ctx, req.Header)
	_, err = r.httpClient.R().
		EnableTrace().
		SetFormDataFromValues(mv).
		SetResult(req.Dest).
		SetError(r.errorResult()).
		SetHeaders(header).
		Post(r.GetUrl(req.Uri))
	if err != nil {
		return pkgerrors.WithStack(err)
	}
	return nil
}

func (r *RestClient) PostJson(ctx context.Context, req *Request) error {
	header := buildHeader(ctx, req.Header)
	_, err := r.httpClient.R().
		EnableTrace().
		SetBody(req.Data).
		SetResult(req.Dest).
		SetHeaders(header).
		SetError(r.errorResult()).
		Post(r.GetUrl(req.Uri))
	if err != nil {
		return pkgerrors.WithStack(err)
	}
	return nil
}

func (r *RestClient) PutForm(ctx context.Context, req *Request) error {
	mv, err := GetMapToUrlValues(req.Data)
	if err != nil {
		return err
	}
	header := buildHeader(ctx, req.Header)
	_, err = r.httpClient.R().
		EnableTrace().
		SetFormDataFromValues(mv).
		SetResult(req.Dest).
		SetHeaders(header).
		SetError(r.errorResult()).
		Put(r.GetUrl(req.Uri))
	if err != nil {
		return pkgerrors.WithStack(err)
	}
	return nil
}

func (r *RestClient) PutJson(ctx context.Context, req *Request) error {
	header := buildHeader(ctx, req.Header)
	_, err := r.httpClient.R().
		EnableTrace().
		SetBody(req.Data).
		SetResult(req.Dest).
		SetHeaders(header).
		SetError(r.errorResult()).
		Put(r.GetUrl(req.Uri))
	if err != nil {
		return pkgerrors.WithStack(err)
	}
	return nil
}

func (r *RestClient) Delete(ctx context.Context, req *Request) error {
	header := buildHeader(ctx, req.Header)
	_, err := r.httpClient.R().
		EnableTrace().
		SetResult(req.Dest).
		SetHeaders(header).
		SetError(r.errorResult()).
		Put(r.GetUrl(req.Uri))
	if err != nil {
		return pkgerrors.WithStack(err)
	}
	return nil
}

func buildHeader(ctx context.Context, h map[string]string) map[string]string {
	header := make(map[string]string)
	for k, v := range h {
		header[k] = v
	}
	return header
}
