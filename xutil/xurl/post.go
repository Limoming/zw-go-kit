package xurl

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/pkg/errors"
	"io"
	"net/http"
)

var NotOk = errors.New("code is not 200")

type PostJsonOption func(req *postJsonOption)

func WithReqHandle(handle func(req *http.Request)) PostJsonOption {
	return func(req *postJsonOption) {
		req.reqHandle = handle
	}
}
func WithRespHandle(handle func(code int, body string) bool) PostJsonOption {
	return func(req *postJsonOption) {
		req.respHandle = handle
	}
}

type postJsonOption struct {
	reqHandle  func(req *http.Request)
	respHandle func(code int, body string) bool
}

func PostJsonMessage(url string, data interface{}, opts ...PostJsonOption) error {
	opt := &postJsonOption{}
	for _, o := range opts {
		o(opt)
	}

	bodyJson, err := json.Marshal(data)
	if err != nil {
		xlog.Log().Errorf(context.Background(), "json序列化失败 [%v]", err)
		return errors.WithStack(err)
	}
	client := &http.Client{}
	req, err := http.NewRequest("POST", url, bytes.NewReader(bodyJson))
	if err != nil {
		xlog.Log().Errorf(context.Background(), "构建请求失败 [%v]", err)
		return errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if opt.reqHandle != nil {
		opt.reqHandle(req)
	}
	rsp, err := client.Do(req)
	if err != nil {
		xlog.Log().Errorf(context.Background(), "发送请求失败 [%v]", err)
		return errors.WithStack(err)
	}
	all, _ := io.ReadAll(rsp.Body)
	_ = rsp.Body.Close()
	respHandle := opt.respHandle
	if respHandle == nil {
		respHandle = func(code int, body string) bool {
			return code == http.StatusOK
		}
	}
	if !respHandle(rsp.StatusCode, string(all)) {
		xlog.Log().Errorf(context.Background(), "返回结果不是200 [%d] [%s] %s", rsp.StatusCode, string(all), bodyJson)
		return NotOk
	}
	return nil
}
