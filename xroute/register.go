package xroute

import (
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xcontainer"
	"github.com/infinitas-plus/zw-go-kit/xroutines"
	pkgErrors "github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/spf13/cast"
	"go.uber.org/dig"
	"sync"
	"time"
)

var _defBuckets = []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10}
var (
	serverOnce                   sync.Once
	_metricServerDurationSeconds = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "route_server",
		Subsystem: "requests",
		Name:      "duration_sec",
		Help:      "server requests duration(sec).",
		Buckets:   _defBuckets,
	}, []string{"kind", "operation"})
	_metricServerRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "route_server",
		Subsystem: "requests",
		Name:      "code_total",
		Help:      "The total number of processed requests",
	}, []string{"kind", "operation", "code", "reason"})
)

func InitMetric() {
	serverOnce.Do(func() {
		prometheus.MustRegister(_metricServerDurationSeconds, _metricServerRequests)
	})
}

type Builder interface {
	GET(path string, handler func(ctx http.Context) error) Builder
	POST(path string, handler func(ctx http.Context) error) Builder
	PUT(path string, handler func(ctx http.Context) error) Builder
	DELETE(path string, handler func(ctx http.Context) error) Builder
	Build() []*Router
}

var _ Builder = (*builder)(nil)

type builder struct {
	routers []*Router
}

func (b *builder) GET(path string, handler func(ctx http.Context) error) Builder {
	b.routers = append(b.routers, &Router{
		Method:  GET,
		Path:    path,
		Handler: handler,
	})
	return b
}

func (b *builder) POST(path string, handler func(ctx http.Context) error) Builder {
	b.routers = append(b.routers, &Router{
		Method:  POST,
		Path:    path,
		Handler: handler,
	})
	return b
}

func (b *builder) PUT(path string, handler func(ctx http.Context) error) Builder {
	b.routers = append(b.routers, &Router{
		Method:  PUT,
		Path:    path,
		Handler: handler,
	})
	return b
}

func (b *builder) DELETE(path string, handler func(ctx http.Context) error) Builder {
	b.routers = append(b.routers, &Router{
		Method:  DELETE,
		Path:    path,
		Handler: handler,
	})
	return b
}

func (b *builder) Build() []*Router {
	return b.routers
}

func NewBuilder() Builder {
	return &builder{}
}

func RecoverHandler(h func(ctx http.Context) error) func(ctx http.Context) error {
	return func(ctx http.Context) error {
		defer xroutines.Recover()
		startTime := time.Now()
		var (
			err    error
			code   int
			reason string
		)
		defer func(kind, operation string, startTime time.Time) {
			_metricServerDurationSeconds.WithLabelValues(kind, operation).Observe(time.Since(startTime).Seconds())
			_metricServerRequests.WithLabelValues(kind, operation, cast.ToString(code), reason).Inc()
		}("http", ctx.Request().URL.Path, startTime)
		err = h(ctx)
		if err != nil {
			if se := errors.FromError(err); se != nil {
				code = int(se.Code)
				reason = se.Reason
			}
			return err
		}
		return nil
	}
}

func RegisterRoute(constructors ...interface{}) (err error) {
	InitMetric()
	var routers []*Router
	c := xcontainer.Container()
	err = c.Invoke(func(bootstrap *xconfig.AppInfo) error {
		as := new(Builder)
		for i, constructor := range constructors {
			s := c.Scope("RegisterRoute" + cast.ToString(i))
			err = s.Provide(constructor, dig.As(as), dig.Export(false))
			if err != nil {
				return pkgErrors.WithStack(err)
			}
			err = s.Invoke(func(e Builder) error {
				routers = append(routers, e.Build()...)
				return nil
			})
			if err != nil {
				return pkgErrors.WithStack(err)
			}
		}
		return nil
	})

	if err != nil {
		return
	}

	err = c.Invoke(func(httpServer *http.Server) {
		route := httpServer.Route("/")
		for _, handler := range routers {
			h := RecoverHandler(handler.Handler)
			if handler.Method == POST {
				route.POST(handler.Path, h)
			} else if handler.Method == PUT {
				route.PUT(handler.Path, h)
			} else if handler.Method == DELETE {
				route.DELETE(handler.Path, h)
			} else {
				route.GET(handler.Path, h)
			}
		}
	})
	if err != nil {
		return
	}

	return
}
