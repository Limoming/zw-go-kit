package boot

import (
	"context"
	"fmt"
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/infinitas-plus/zw-go-kit/robot"
	"github.com/infinitas-plus/zw-go-kit/xcache"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xcontainer"
	"github.com/infinitas-plus/zw-go-kit/xcron"
	"github.com/infinitas-plus/zw-go-kit/xdatasource/xdb"
	"github.com/infinitas-plus/zw-go-kit/xdatasource/xelasticsearch"
	"github.com/infinitas-plus/zw-go-kit/xdatasource/xredis"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/infinitas-plus/zw-go-kit/xheader"
	"github.com/infinitas-plus/zw-go-kit/xi18n"
	"github.com/infinitas-plus/zw-go-kit/xid"
	"github.com/infinitas-plus/zw-go-kit/xlock"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xmq"
	"github.com/infinitas-plus/zw-go-kit/xroute"
	"github.com/infinitas-plus/zw-go-kit/xroutines"
	"github.com/infinitas-plus/zw-go-kit/xserver"
	"github.com/infinitas-plus/zw-go-kit/xutil"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
	"go.uber.org/zap"
	"golang.org/x/text/language"
	googleGrpc "google.golang.org/grpc"
	"reflect"
	"time"
)

// Bootstrap 引导boot配置
type Bootstrap func() *xconfig.Bootstrap

// Components 业务组件注入DI
type Components func() error

// Register 服务能力注册
type Register func() error

type CfgOption struct {
	AppCfg       interface{}
	Bootstrap    Bootstrap
	WorkDir      string          // 自定义工作目录 默认无需配置
	AssignPath   string          // 自定义主配置文件  默认无需配置
	ExtendSource []config.Source // 扩展配置文件  默认无需配置
	Provider     interface{}
}

type App struct {
	serviceName xconstant.ServiceName
	servers     []transport.Server
	options     []kratos.Option
	bootstrap   *xconfig.Bootstrap
}

func NewApp(serviceName xconstant.ServiceName, o CfgOption, opts ...Option) *App {
	if len(o.WorkDir) > 0 {
		xenv.SetWorkdir(o.WorkDir)
	}
	conf := config.New(
		config.WithSource(
			append(xconfig.AssignConfigFile(
				func() string {
					return o.AssignPath
				}), o.ExtendSource...)...,
		),
	)
	//defer func(conf config.Config) {
	//	_ = conf.Close()
	//}(conf)
	if err := conf.Load(); err != nil {
		panic(err)
	}

	rv := reflect.ValueOf(o.AppCfg)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		panic("AppCfg filed should be pointer")
	}

	if err := conf.Scan(o.AppCfg); err != nil {
		panic(err)
	}

	bootConfig := o.Bootstrap()
	if bootConfig == nil {
		panic("plz config your bootstrap")
	}

	// install header extractor
	xheader.ExtractHeader = func(ctx context.Context, k string) string {
		if tr, ok := transport.FromServerContext(ctx); ok {
			return tr.RequestHeader().Get(k)
		}
		return ""
	}

	// trace
	if bootConfig.Server.EnableTrace {
		err := setTracerProvider(serviceName.String(), xenv.Env())
		if err != nil {
			panic(err)
		}
	}

	// init log
	err := xlog.InitLogHelper(bootConfig.Server.Level)
	if err != nil {
		panic(err)
	}
	for _, opt := range opts {
		opt(bootConfig)
	}
	if bootConfig.Fluent != nil {
		xlog.NewFluentAgent(bootConfig)
	}

	// init
	robot.InitRobotConfig(xenv.Env(), serviceName)

	c := xcontainer.Container()
	// config into di
	err = c.Provide(func() (*xconfig.Bootstrap, *xconfig.AppInfo) {
		return bootConfig, &xconfig.AppInfo{
			ServiceName:      serviceName,
			ClientMiddleware: clientMiddleware(bootConfig, serviceName),
		}
	})
	if err != nil {
		panic(err)
	}
	if o.Provider == nil {
		panic("plz config your cfg provider")
	}
	// put all config into container
	err = c.Provide(o.Provider)
	if err != nil {
		panic(err)
	}

	//初始化时间统计
	if bootConfig.TimeCost != nil && bootConfig.TimeCost.Enable && len(bootConfig.TimeCost.ShowKey) > 0 {
		xutil.InitTimeCostConfig(bootConfig.TimeCost.Enable, bootConfig.TimeCost.ShowKey)
	}
	return &App{
		serviceName: serviceName,
		bootstrap:   bootConfig,
		options:     []kratos.Option{kratos.StopTimeout(time.Second * 60)},
	}
}

func setTracerProvider(name string, env string) error {
	//url := "http://127.0.0.1:14268/api/traces"
	//// Create the Jaeger exporter
	//exp, err := jaeger.New(jaeger.WithCollectorEndpoint(jaeger.WithEndpoint(url)))
	//if err != nil {
	//	return err
	//}
	tp := tracesdk.NewTracerProvider(
		// Set the sampling rate based on the parent span to 100%
		tracesdk.WithSampler(tracesdk.ParentBased(tracesdk.TraceIDRatioBased(1.0))),
		// Always be sure to batch in production.
		//tracesdk.WithBatcher(exp),
		// Record information about this application in an Resource.
		tracesdk.WithResource(resource.NewSchemaless(
			semconv.ServiceNameKey.String(name),
			attribute.String("env", env),
		)),
	)
	otel.SetTracerProvider(tp)
	return nil
}

func (a *App) Test(testServerConfig *xconfig.TestServer, middlewares ...middleware.Middleware) *App {
	c := xcontainer.Container()

	if a.bootstrap.Server == nil {
		panic("plz config your grpc server")
	}
	if a.bootstrap.Server.Http == nil {
		panic("plz config your grpc server")
	}
	server := xserver.NewTestServer(testServerConfig, testServerMiddleware(a.bootstrap, a.serviceName, middlewares)...)
	err := c.Provide(func() xserver.TestServer {
		return server
	})
	if err != nil {
		panic(err)
	}
	return a
}
func (a *App) GRPC(middlewares ...middleware.Middleware) *App {
	c := xcontainer.Container()
	if a.bootstrap.Server == nil {
		panic("plz config your grpc server")
	}
	if a.bootstrap.Server.Grpc == nil {
		panic("plz config your grpc server")
	}

	server := xserver.NewGRPCServer(a.bootstrap, grpcMiddleware(a.bootstrap, a.serviceName, middlewares))
	a.servers = append(a.servers, server)
	err := c.Provide(func() *grpc.Server {
		return server
	})
	if err != nil {
		panic(err)
	}
	err = c.Provide(func() googleGrpc.ServiceRegistrar {
		return server
	})
	if err != nil {
		panic(err)
	}
	return a
}

func (a *App) HTTP(opt ...HttpServerConfigOption) *App {
	conf := &httpServerConfig{
		middlewareFunc: func(m []middleware.Middleware) []middleware.Middleware { return m },
		opts:           []http.ServerOption{},
	}
	for _, option := range opt {
		option(conf)
	}

	c := xcontainer.Container()

	if a.bootstrap.Server == nil {
		panic("plz config your grpc server")
	}
	if a.bootstrap.Server.Http == nil {
		panic("plz config your grpc server")
	}
	server := xserver.NewHTTPServer(a.bootstrap, conf.opts, conf.middlewareFunc(httpMiddleware(a.bootstrap, a.serviceName)), conf.openapiHandlerOpts)
	a.servers = append(a.servers, server)
	err := c.Provide(func() *http.Server {
		return server
	})
	if err != nil {
		panic(err)
	}
	return a
}

func (a *App) Route(routes ...*xroute.Router) *App {
	if len(a.servers) == 0 {
		panic("plz config server")
	}

	var httpServer *http.Server
	for _, server := range a.servers {
		s, ok := server.(*http.Server)
		if ok {
			httpServer = s
			break
		}
	}

	if httpServer == nil {
		panic("plz config http server")
	}

	xroute.InitMetric()
	route := httpServer.Route("/")
	for _, handler := range routes {
		h := xroute.RecoverHandler(handler.Handler)
		if handler.Method == xroute.POST {
			route.POST(handler.Path, h)
		} else if handler.Method == xroute.PUT {
			route.PUT(handler.Path, h)
		} else if handler.Method == xroute.DELETE {
			route.DELETE(handler.Path, h)
		} else {
			route.GET(handler.Path, h)
		}
	}
	return a
}
func (a *App) Redis() *App {
	c := xcontainer.Container()
	if a.bootstrap.Data == nil {
		panic("plz config your redis")
	}
	if a.bootstrap.Data.Redis == nil {
		panic("plz config your redis")
	}
	err := c.Provide(xredis.NewClient)
	if err != nil {
		panic(err)
	}
	return a
}

func (a *App) Elasticsearch(useElastic bool) *App {
	c := xcontainer.Container()
	if a.bootstrap.Data == nil {
		panic("plz config your elasticsearch")
	}
	if a.bootstrap.Data.Elasticsearch == nil {
		panic("plz config your elasticsearch")
	}
	var err error
	if useElastic {
		err = c.Provide(xelasticsearch.SetupElasticFromConfig)
	} else {
		err = c.Provide(xelasticsearch.SetupElasticSearchFromConfigExtend)
	}
	if err != nil {
		panic(err)
	}
	return a

}

func (a *App) Cache() *App {
	c := xcontainer.Container()
	err := c.Provide(xcache.NewRedisCache)
	if err != nil {
		panic(err)
	}
	return a
}
func (a *App) Lock() *App {
	c := xcontainer.Container()
	err := c.Provide(xlock.NewDistributeLocker)
	if err != nil {
		panic(err)
	}
	return a
}

func (a *App) MySQL() *App {
	c := xcontainer.Container()
	if a.bootstrap.Data == nil {
		panic("plz config your mysql")
	}
	if a.bootstrap.Data.Database == nil {
		panic("plz config your mysql")
	}
	err := c.Provide(xdb.NewBaseRepository)
	if err != nil {
		panic(err)
	}
	return a
}

func (a *App) Sub() *App {
	c := xcontainer.Container()
	if a.bootstrap.PubSub.Client == nil {
		panic("plz config your pub or sub")
	}

	server := xserver.NewIngester(a.bootstrap, a.serviceName, subMiddleware(a.serviceName))
	a.servers = append(a.servers, server)
	err := c.Provide(func() *xmq.Ingester {
		return server
	})
	if err != nil {
		panic(err)
	}
	_ = c.Invoke(func(ser *http.Server, i *xmq.Ingester) {
		ser.Route("/").GET("/sub/status", func(c http.Context) error {
			defer xroutines.Recover()
			m := map[string]interface{}{
				"s": i.StatusStr(),
			}
			return c.JSON(200, m)
		})
	})
	return a
}

func (a *App) Pub(topics ...string) *App {
	c := xcontainer.Container()
	if a.bootstrap.PubSub.Client == nil {
		panic("plz config your pub")
	}

	produces, err := xmq.NewProducer(a.bootstrap, pubMiddleware(a.serviceName), topics...)
	a.servers = append(a.servers, produces)
	if err != nil {
		panic(err)
	}
	err = c.Provide(func() *xmq.Producers {
		return produces
	})
	if err != nil {
		panic(err)
	}
	xmq.InitDefaultProducer(produces)
	return a
}
func (a *App) Cron() *App {
	c := xcontainer.Container()
	p := xcron.NewServer(cronMiddleware(a.serviceName))
	err := c.Provide(func() *xcron.Server {
		return p
	})
	if err != nil {
		panic(err)
	}
	a.servers = append(a.servers, p)
	return a
}
func (a *App) Logger() *App {
	return a
}

func (a *App) Option(opts ...kratos.Option) {
	a.options = append(a.options, opts...)
}

func (a *App) Components(fn Components) *App {
	if fn == nil {
		panic("init components fn is nil")
	}
	err := fn()
	if err != nil {
		panic(err)
	}
	return a
}

func (a *App) Register(fn Register) *App {
	if fn == nil {
		panic("init components fn is nil")
	}
	err := fn()
	if err != nil {
		panic(err)
	}
	return a
}

func (a *App) Id(f func() (xid.Client, error)) *App {
	client, err := xid.AutoDevIdClient(f)
	if err != nil {
		panic(err)
	}
	xid.InitIdClient(a.serviceName, client)
	return a
}

func (a *App) I18n(lang ...language.Tag) *App {
	xi18n.InitI18n(lang...)
	return a
}

func (a *App) Run() {
	logger := xlog.WrapZapLogger(xlog.LogLevel(), xlog.AddZapOption(zap.AddCallerSkip(1)))
	a.options = append(a.options, kratos.Logger(logger), kratos.Server(a.servers...))
	app := kratos.New(
		a.options...,
	)
	err := app.Run()
	if err != nil {
		panic(err)
	}
	fmt.Println("app stop")
}

func (a *App) Shutdown() {
	xlog.CloseFluentAgent()
}

type Option func(o *xconfig.Bootstrap)

func WithServer(server *xconfig.Server) Option {
	if server == nil {
		panic("your server should not nil")
	}
	return func(o *xconfig.Bootstrap) {
		o.Server = server
	}
}
