package xredis

import (
	v8 "github.com/go-redis/redis/v8"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"time"
)

type Func func()

type Client interface {
	Write() *v8.Client
	Read() *v8.Client
}

func NewClient(config *xconfig.Bootstrap) (Client, *v8.Client) {
	c := config.Data.Redis
	rdb := new(client)
	master := &v8.Options{
		Addr:     c.Addr,
		DB:       c.Db,
		Password: c.Password,
	}
	if c.ReadTimeout != nil {
		master.ReadTimeout = time.Duration(*c.ReadTimeout) * time.Millisecond
	}
	if c.WriteTimeout != nil {
		master.WriteTimeout = time.Duration(*c.WriteTimeout) * time.Millisecond
	}
	rdb.write = v8.NewClient(master)
	if c.Slave != nil {
		salve := &v8.Options{
			Addr:     c.Slave.Addr,
			DB:       c.Slave.Db,
			Password: c.Slave.Password,
		}

		if c.Slave.ReadTimeout != nil {
			salve.ReadTimeout = time.Duration(*c.Slave.ReadTimeout) * time.Millisecond
		}
		if c.Slave.WriteTimeout != nil {
			salve.WriteTimeout = time.Duration(*c.Slave.WriteTimeout) * time.Millisecond
		}
		rdb.read = v8.NewClient(salve)
	}
	return rdb, rdb.write
}

type client struct {
	write *v8.Client
	read  *v8.Client
}

func (c *client) Write() *v8.Client {
	if c.write == nil {
		panic("redis write node is nil")
	}

	return c.write
}

func (c *client) Read() *v8.Client {
	if c.read == nil {
		panic("redis read node is nil")
	}
	return c.read
}
