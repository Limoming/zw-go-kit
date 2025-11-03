package xclient

import (
	"context"
	"fmt"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xcontainer"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/pkg/errors"
	"go.uber.org/dig"
	"time"
)

// ClientRegister client注册
type ClientRegister interface {
	Register(constructor ...interface{}) error
}

type clientRegisterOption struct {
	m    []middleware.Middleware
	opts []http.ClientOption
}

type ClientRegisterOption interface {
	applyOption(*clientRegisterOption)
}

type httpClientRegister struct {
	s *dig.Scope
}

func (r *httpClientRegister) Register(constructors ...interface{}) error {
	for _, constructor := range constructors {
		err := r.s.Provide(constructor, dig.Export(true))
		if err != nil {
			return errors.WithStack(err)
		}
	}
	return nil
}

func NewHttpClientRegister(serverName string, serverPort int, registerOpts ...ClientRegisterOption) (ClientRegister, error) {
	s := xcontainer.Container().Scope(serverName + "HttpClientRegister")
	err := s.Provide(func(c *xconfig.Bootstrap, appInfo *xconfig.AppInfo) (*http.Client, error) {
		registerOption := &clientRegisterOption{}
		for _, opt := range registerOpts {
			opt.applyOption(registerOption)
		}

		endpoint := fmt.Sprintf("http://%s", serverName)
		timeout := time.Millisecond * 5000
		if xenv.Local() {
			endpoint = fmt.Sprintf("http://127.0.0.1:%d", serverPort)
			timeout = 0
		}

		if c.Server != nil && c.Server.Http != nil && c.Server.Http.Timeout != nil {
			timeout = time.Duration(*c.Server.Http.Timeout) * time.Millisecond
		}
		if c.HttpClient != nil {
			if config, ok := c.HttpClient[serverName]; ok && len(config.Endpoint) > 0 {
				endpoint = config.Endpoint
				if config.Timeout != nil && *config.Timeout >= 0 {
					timeout = time.Millisecond * time.Duration(*config.Timeout)
				}
			}
		}
		middlewares := append(appInfo.ClientMiddleware, registerOption.m...)
		clientOpts := []http.ClientOption{
			http.WithMiddleware(
				middlewares...,
			),
			http.WithEndpoint(endpoint),
			http.WithTimeout(timeout),
		}
		clientOpts = append(clientOpts, registerOption.opts...)
		newClient, err := http.NewClient(
			context.Background(),
			clientOpts...,
		)
		if err != nil {
			return nil, errors.WithStack(err)
		}
		return newClient, nil
	})
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return &httpClientRegister{
		s: s,
	}, nil
}

func ClientMiddleware(m ...middleware.Middleware) ClientRegisterOption {
	return &clientMiddlewareOption{
		m: m,
	}
}

type clientMiddlewareOption struct {
	m []middleware.Middleware
}

func (o *clientMiddlewareOption) applyOption(opt *clientRegisterOption) {
	opt.m = append(opt.m, o.m...)
}

func ClientOption(opts ...http.ClientOption) ClientRegisterOption {
	return &clientOption{
		opts: opts,
	}
}

type clientOption struct {
	opts []http.ClientOption
}

func (o *clientOption) applyOption(opt *clientRegisterOption) {
	opt.opts = append(opt.opts, o.opts...)
}
