package boot

import (
	"github.com/infinitas-plus/zw-go-kit/boot"
	"github.com/infinitas-plus/zw-go-kit/test/internal/app1/api"
	"github.com/infinitas-plus/zw-go-kit/test/internal/app1/service"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xcontainer"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"testing"
)

type Config struct {
	Bootstrap *xconfig.Bootstrap `json:"bootstrap"`
	Jwt       *xconfig.Jwt       `json:"jwt"`
}

func RegisterApi() error {
	c := xcontainer.Container()
	err := c.Provide(service.NewGeoAddressService)
	if err != nil {
		return err
	}
	err = c.Invoke(api.RegisterGeoAddressServer)
	if err != nil {
		return err
	}
	err = c.Invoke(api.RegisterGeoAddressHTTPServer)
	if err != nil {
		return err
	}
	return nil
}

func TestNewApp(t *testing.T) {

	// protoc --proto_path=. \
	// --proto_path=third_party \
	// --go_out=paths=source_relative:. \
	// --go-http_out=paths=source_relative:. \
	// --go-grpc_out=paths=source_relative:. \
	// --validate_out=paths=source_relative,lang=go:. \
	// test/internal/app1/api/geo_address.proto

	//go run xkratos/main.go proto server test/internal/app1/api/geo_address.proto -t test/internal/app1/service
	c := &Config{}
	app := boot.NewApp(xconstant.ServiceDemo, boot.CfgOption{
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
