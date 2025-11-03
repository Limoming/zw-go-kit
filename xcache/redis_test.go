package xcache

import (
	"context"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xdatasource/xredis"
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func InitCache() Cache {
	c, _ := xredis.NewClient(&xconfig.Bootstrap{
		Data: &xconfig.Data{
			Redis: &xconfig.Redis{
				Addr: "127.0.0.1:6379",
				Db:   0,
				Slave: &xconfig.Redis{
					Addr: "127.0.0.1:6379",
					Db:   0,
				},
			},
		},
	})
	if c == nil {
		panic("nil")
	}
	return NewRedisCache(c)
}

func Test_NewRedisCache(t *testing.T) {
	c, _ := xredis.NewClient(&xconfig.Bootstrap{
		Data: &xconfig.Data{
			Redis: &xconfig.Redis{
				Addr: "127.0.0.1:6379",
				Db:   0,
				Slave: &xconfig.Redis{
					Addr: "127.0.0.1:6379",
					Db:   0,
				},
			},
		},
	})
	if c == nil {
		panic("nil")
	}
	redisCache := NewRedisCache(c)
	err := redisCache.Set(context.Background(), "1", "2", 1*time.Minute)
	if err != nil {
		panic(err)
	}
}

func Test_Set(t *testing.T) {
	c, _ := xredis.NewClient(&xconfig.Bootstrap{
		Data: &xconfig.Data{
			Redis: &xconfig.Redis{
				Addr: "redis.dev.cq:30482",
				Db:   0,
				Slave: &xconfig.Redis{
					Addr: "redis.dev.cq:30482",
					Db:   0,
				},
			},
		},
	})
	if c == nil {
		panic("nil")
	}
	redisCache := NewRedisCache(c)
	err := redisCache.Set(context.Background(), "1", "2", 1*time.Minute)
	if err != nil {
		panic(err)
	}
}

func Test_Get(t *testing.T) {
	cache := InitCache()
	err := cache.Set(context.Background(), "1", "345", 1*time.Minute)
	if err != nil {
		panic(err)
	}
	get, err := cache.Get(context.Background(), "1")
	if err != nil {
		panic(err)
	}

	assert.Equal(t, get, "345", "they should be equal")
}

func Test_Delete(t *testing.T) {
	cache := InitCache()
	err := cache.Set(context.Background(), "1", "345", 2*time.Minute)
	if err != nil {
		panic(err)
	}

	count, err := cache.Delete(context.Background(), "1")
	if err != nil {
		panic(err)
	}
	assert.Equal(t, count, int64(1), "they should be equal")
}

func Test_CachePutKey(t *testing.T) {
	cache := InitCache()
	err := cache.Set(context.Background(), "1", "123", 2*time.Minute)
	if err != nil {
		panic(err)
	}

	err = cache.CachePutKey(context.Background(), "1", func() {
		println("do func after delete key ")
	})
	if err != nil {
		panic(err)
	}
	v, err := cache.Get(ForceMaster(context.Background()), "1")
	if err != nil && !NotFound(err) {
		panic(err)
	}
	if err != nil && NotFound(err) {
		println("not found")
	}
	assert.Equal(t, v, "", "they should be equal")
}

func Test_CacheEvictKey(t *testing.T) {
	cache := InitCache()
	err := cache.Set(context.Background(), "1", "123", 2*time.Minute)
	if err != nil {
		panic(err)
	}
	err = cache.CacheEvictKey(context.Background(), func() {
		println("do func before delete key")
	}, "1")
	if err != nil {
		panic(err)
	}
	v, err := cache.Get(ForceMaster(context.Background()), "1")
	if err != nil && !NotFound(err) {
		panic(err)
	}
	if err != nil && NotFound(err) {
		println("not found")
	}
	assert.Equal(t, v, "", "they should be equal")
}
