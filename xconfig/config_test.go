package xconfig

import (
	"encoding/json"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"testing"
)

type Config struct {
	Bootstrap *Bootstrap `json:"bootstrap"`
}

func Test_NewConfig(t *testing.T) {
	c := config.New(
		config.WithSource(
			AssignConfigFile(func() string {
				return xenv.Workdir() + "/config.local.yaml"
			})...,
		),
	)

	defer c.Close()

	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc Config
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}
	marshal, err := json.Marshal(bc)
	if err != nil {
		panic(err)
	}
	println(string(marshal))
}
