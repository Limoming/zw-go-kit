package boot

import (
	"context"
	"fmt"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/infinitas-plus/zw-go-kit/internal/xstore"
	"github.com/infinitas-plus/zw-go-kit/robot"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xcontainer"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
	"github.com/infinitas-plus/zw-go-kit/xserver"
	"github.com/pkg/errors"
	"testing"
)

type Config struct {
	Bootstrap *xconfig.Bootstrap `json:"bootstrap"`
	Jwt       *xconfig.Jwt       `json:"jwt"`
}

type TestStruct struct {
	TestName2  string `json:"test_name2"`
	TestValue2 string `json:"test_value2"`
}

func RegisterApi() error {
	c := xcontainer.Container()
	err := c.Invoke(func(s *http.Server) {
		r := s.Route("/")

		h := func(ctx http.Context) error {
			http.SetOperation(ctx, "/application.admin.api.geo.GeoAddress/SearchAddress")
			h := ctx.Middleware(func(ctx context.Context, req interface{}) (interface{}, error) {

				return nil, errors.WithStack(errors.New("testexx"))
			})
			_, err := h(ctx, map[string]string{})
			if err != nil {
				return err
			}
			return ctx.Result(200, map[string]string{})
		}
		r.GET("/user", h)
		r.POST("/user", h)

		h2 := func(ctx http.Context) error {
			http.SetOperation(ctx, "/application.admin.api.geo.GeoAddress/SearchAddress")

			return ctx.Result(200, &TestStruct{
				TestName2:  "1",
				TestValue2: "1",
			})
		}
		r.GET("/user2", h2)
	})
	if err != nil {
		return err
	}
	return nil
}

func TestNewApp(t *testing.T) {
	c := &Config{}
	app := NewApp(xconstant.ServiceDemo, CfgOption{
		AppCfg: c,
		Bootstrap: func() *xconfig.Bootstrap {
			return c.Bootstrap
		},
		Provider: func() *Config {
			return c
		},
		AssignPath: xenv.Workdir() + "/config.local.yaml",
	})
	app.HTTP().
		GRPC().
		//MySQL().
		//Redis().
		Register(RegisterApi).
		Run()
}

func Test_TestServer(t *testing.T) {
	c := &Config{}
	NewApp(
		xconstant.ServiceDemo, CfgOption{
			AppCfg: c,
			Bootstrap: func() *xconfig.Bootstrap {
				return c.Bootstrap
			},
			Provider: func() *Config {
				return c
			},
			AssignPath: xenv.Workdir() + "/config.local.yaml",
		}).
		Test(
			&xconfig.TestServer{
				Header: map[string]string{
					"X-Meta": "{    \"ip\": \"127.0.0.1\",    \"pushToken\": \"111\",    \"deviceId\": \"C84C6AEB-F55E-4767-B5B3-5D20A5847D60\",     \"deviceType\": \"iOS\",    \"deviceModel\": \"\",    \"deviceOsVersion\": \"\",    \"lat\": \"-95.677068\",    \"lng\": \"37.0625\",    \"timeZone\": \"Asia/Shanghai\",    \"language\": \"zh-Hans\",    \"city\": \"AU-Melb\",    \"country\": \"AU\",    \"appVersion\": \"1.0\",    \"appName\": \"MerchantAdmin\",    \"appType\": \"H5\"}",
				},
			})

	xserver.RunTest(func(ctx context.Context) error {
		key := "123"
		xstore.Store(ctx, key, "123")
		takeValue := xstore.Load(ctx, key)
		fmt.Println(takeValue)
		return nil
	})

	xserver.RunTest(func(ctx context.Context) error {

		fmt.Println(xmeta.Timezone(ctx))
		fmt.Println(xmeta.Timezone(ctx))
		return nil
	})
}

func Test_TestServer333(t *testing.T) {
	c := &Config{}
	NewApp(
		xconstant.ServiceDemo, CfgOption{
			AppCfg: c,
			Bootstrap: func() *xconfig.Bootstrap {
				return c.Bootstrap
			},
			Provider: func() *Config {
				return c
			},
			AssignPath: xenv.Workdir() + "/config.local.yaml",
		}).
		Test(
			&xconfig.TestServer{
				Header: map[string]string{
					"X-Meta": "{    \"ip\": \"127.0.0.1\",    \"pushToken\": \"111\",    \"deviceId\": \"C84C6AEB-F55E-4767-B5B3-5D20A5847D60\",     \"deviceType\": \"iOS\",    \"deviceModel\": \"\",    \"deviceOsVersion\": \"\",    \"lat\": \"-95.677068\",    \"lng\": \"37.0625\",    \"timeZone\": \"Asia/Shanghai\",    \"language\": \"zh-Hans\",    \"city\": \"AU-Melb\",    \"country\": \"AU\",    \"appVersion\": \"1.0\",    \"appName\": \"MerchantAdmin\",    \"appType\": \"H5\"}",
				},
			})
	robot.SkipContextCanceled(true)
	robot.AutoSkipContextCanceled(true)
	xserver.RunTest(func(ctx context.Context) error {
		//return errors.New("")
		// time.Sleep(11*time.Second)
		return errors.WithStack(context.Canceled)
	})

}
