package xconfig

import (
	"fmt"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"os"
	"runtime"
	"strings"
)

type AppInfo struct {
	ServiceName      xconstant.ServiceName
	ClientMiddleware []middleware.Middleware
}

type Bootstrap struct {
	Server     *Server                `json:"server"`
	Data       *Data                  `json:"data"`
	PubSub     *PubSub                `json:"pub_sub"`
	HttpClient map[string]*HttpClient `json:"http_client"`
	DbMap      map[string]*Data       `json:"db_map"`
	Fluent     *Fluent                `json:"fluent"`
	TimeCost   *TimeCost              `json:"time_cost"`
}

type Server struct {
	EnableReqLog bool   `json:"enable_req_log"`
	EnableTrace  bool   `json:"enable_trace"`
	Level        string `json:"level"`
	Http         *Http  `json:"http" yaml:"http"`
	Grpc         *GRPC  `json:"grpc" yaml:"grpc"`
}

type TestServer struct {
	Header map[string]string
}

type Http struct {
	Network string `json:"network"`
	Addr    string `json:"addr"`
	// ms
	Timeout *int64 `json:"timeout"`
}

type GRPC struct {
	Network string `json:"network"`
	Addr    string `json:"addr"`
	// ms
	Timeout *int64 `json:"timeout"`
}

type PubSub struct {
	Client *Client `json:"client"`
	Subs   *Subs   `json:"subs"`
	Pubs   *Pubs   `json:"pubs"`
}

type Client struct {
	URL string `json:"url"`
}

type Subs = map[string]*Sub

type Sub struct {
	Topic            string `json:"topic"`
	SubscriptionName string `json:"subscription_name"`
	Name             string `json:"name"`
	WorkerNums       int    `json:"worker_nums"`
}

type Pubs = map[string]*Pub

type Pub struct {
	Topic string `json:"topic"`
}

type Data struct {
	Database      *Database      `json:"database"`
	Redis         *Redis         `json:"redis"`
	Elasticsearch *Elasticsearch `json:"elasticsearch"`
	Elastic       *Elastic       `json:"elastic"`
}

type Redis struct {
	Addr         string `json:"addr"`
	Db           int    `json:"db"`
	Password     string `json:"password"`
	ReadTimeout  *int64 `json:"read_timeout"`
	WriteTimeout *int64 `json:"write_timeout"`
	Slave        *Redis `json:"slave"`
}

type Database struct {
	// 单库 dsn
	DSN                       string `json:"dsn"`
	MaxOpenConn               int    `json:"max_open_conn"`
	MaxIdleConn               int    `json:"max_idle_conn"`
	ConnMaxIdleTime           int64  `json:"conn_max_idle_time"`
	ConnMaxLifeTime           int64  `json:"conn_max_life_time"`
	SlowThreshold             int64  `json:"slow_threshold"`
	ShowSql                   bool   `json:"show_sql"`
	Colorful                  bool   `json:"colorful"`
	IgnoreRecordNotFoundError *bool  `json:"ignore_record_not_found_error"`
	Prometheus                *bool  `json:"prometheus"`
	// 主库dsn
	MainsDSN []string `json:"mains_dsn"`
	// 从库dsn
	SlavesDSN []string `json:"slaves_dsn"`
}

type Elasticsearch struct {
	URL              string `json:"url"`
	Index            string
	Username         string
	Password         string
	CertAuthLocation string `json:"cert-auth-location"`
	Shards           int
	Replicas         int
	Sniff            *bool
	Healthcheck      *bool
	Infolog          string
	Errorlog         string
	Tracelog         string
	EnableHttpClient *bool `json:"enable-httpclient" default:"true"`
}

type Elastic struct {
	CloudID          string
	APIKey           string
	ServiceToken     string
	URL              string `json:"url"`
	Index            string
	Username         string
	Password         string
	CertAuthLocation string `json:"cert-auth-location"`
	Shards           int
	Replicas         int
	Sniff            *bool
	Healthcheck      *bool
	Infolog          string
	Errorlog         string
	Tracelog         string
	EnableHttpClient *bool `json:"enable-httpclient" default:"true"`
}

type Jwt struct {
	Secret string `json:"secret"`
}
type TimeCost struct {
	Enable  bool     `json:"enable"`
	ShowKey []string `json:"show_key"`
}

type HttpClient struct {
	Endpoint string `json:"endpoint"`
	Timeout  *int64 `json:"timeout"`
}

func (g *Database) MaxOpenConnOrDefault() int {
	if g.MaxOpenConn <= 0 {
		return 50
	}
	return g.MaxOpenConn
}

func (g *Database) MaxIdleConnOrDefault() int {
	if g.MaxIdleConn <= 0 {
		return 5
	}
	return g.MaxIdleConn
}

func (g *Database) ConnMaxIdleTimeOrDefault() int64 {
	if g.ConnMaxIdleTime <= 0 {
		return 30
	}
	return g.ConnMaxIdleTime
}

func (g *Database) ConnMaxLifeTimeOrDefault() int64 {
	if g.ConnMaxLifeTime <= 0 {
		return 60
	}
	return g.ConnMaxLifeTime
}

func (g *Database) SlowThresholdOrDefault() int64 {
	if g.SlowThreshold <= 0 {
		return 200
	}
	return g.SlowThreshold
}

var configFilePathMap = map[string]string{
	xenv.LocalConstant:       "internal/configs/config.local.yaml",
	xenv.DevelopmentConstant: "internal/configs/config.development.yaml",
	xenv.TestingConstant:     "internal/configs/config.testing.yaml",
	xenv.ProductionConstant:  "internal/configs/config.production.yaml",
}

func formatPath(format string, args ...interface{}) string {
	return fmt.Sprintf(format, args...)
}

func WorkDirWithRunUp(up int) string {
	_, filePath, _, ok := runtime.Caller(1)
	if !ok {
		pwd, err := os.Getwd()
		if err != nil {
			panic(err)
		}
		return pwd
	}
	for i := 0; i < up+1; i++ {
		filePath = filePath[0:strings.LastIndex(filePath, "/")]
	}
	return filePath
}

// AssignConfigFile 指定配置文件的源
func AssignConfigFile(p ...func() string) []config.Source {
	workdir := xenv.Workdir()
	if workdir == "" {
		panic("workdir is empty")
	}

	configFilePath, ok := configFilePathMap[xenv.Env()]
	if !ok {
		panic(fmt.Sprintf("env configFile not found, env %s", xenv.Env()))
	}

	path := formatPath("%s/%s", workdir, configFilePath)
	if len(p) > 0 {
		t := p[0]()
		if t != "" {
			path = t
		}

	}
	fmt.Printf("config path = [%s] \n", path)
	if xenv.Local() {
		selfPath := formatPath("%s/%s", workdir, "internal/configs/config.local.self.yaml")
		if _, err := os.Stat(selfPath); err == nil {
			return []config.Source{file.NewSource(path), file.NewSource(selfPath)}
		}
		return []config.Source{file.NewSource(path)}
	}

	sources := make([]config.Source, 0, 2)
	sources = append(sources, file.NewSource(path))
	secretFilePath := getSecretFilePath()
	if len(secretFilePath) > 0 {
		if _, err := os.Stat(secretFilePath); err == nil {
			fmt.Printf("sercet config path = [%s] \n", secretFilePath)
			sources = append(sources, file.NewSource(secretFilePath))
		}
	}
	return sources
}

func getSecretFilePath() string {
	secretFile := os.Getenv("SECRET_FILE")
	if len(secretFile) > 0 {
		return fmt.Sprintf("/etc/%s/config.yaml", secretFile)
	}

	appId := os.Getenv("APP_ID")
	if appId == "" {
		fmt.Printf("env APP_ID is empty \n")
		return ""
	}
	return fmt.Sprintf("/etc/%s/config.yaml", appId)
}

type Fluent struct {
	Port int    `json:"port"`
	Host string `json:"host"`
}
