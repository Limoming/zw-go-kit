package xcache

import (
	"context"
	v8 "github.com/go-redis/redis/v8"
	"github.com/infinitas-plus/zw-go-kit/xdatasource/xredis"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/pkg/errors"
	"golang.org/x/sync/singleflight"
	"math/rand"
	"time"
)

func NewRedisCache(client xredis.Client) Cache {
	return &cache{
		c:      client,
		single: &singleflight.Group{},
	}
}

type cache struct {
	c      xredis.Client
	single *singleflight.Group
}

func (c *cache) Set(ctx context.Context, key string, value string, expiration time.Duration) error {
	writeNode := c.c.Write()
	if expiration > 0 {
		err := writeNode.Set(ctx, key, value, random(expiration)).Err()
		if err != nil {
			return errors.WithStack(err)
		}
		return nil
	} else {
		err := writeNode.Set(ctx, key, value, expiration).Err()
		if err != nil {
			return errors.WithStack(err)
		}
		return nil
	}
}

func (c *cache) Get(ctx context.Context, key string) (v string, err error) {
	forceMaster := ctx.Value(UseMaster)
	var node *v8.Client
	if forceMaster != nil {
		node = c.c.Write()
	} else {
		node = c.c.Read()
	}

	cmdVal, err := node.Get(ctx, key).Result()
	if err != nil {
		return "", errors.WithStack(err)
	}
	return cmdVal, nil
}

func (c *cache) IncrBy(ctx context.Context, key string, decrement int64) (int64, error) {
	writeNode := c.c.Write()
	cmdVal, err := writeNode.IncrBy(ctx, key, decrement).Result()
	if err != nil {
		return 0, errors.WithStack(err)
	}
	return cmdVal, nil
}

func (c *cache) HIncrBy(ctx context.Context, key string, field string, decrement int64) (int64, error) {
	writeNode := c.c.Write()
	cmdVal, err := writeNode.HIncrBy(ctx, key, field, decrement).Result()
	if err != nil {
		return 0, errors.WithStack(err)
	}
	return cmdVal, nil
}

func (c *cache) DecrBy(ctx context.Context, key string, decrement int64) (int64, error) {
	writeNode := c.c.Write()

	cmdVal, err := writeNode.DecrBy(ctx, key, decrement).Result()
	if err != nil {
		return 0, errors.WithStack(err)
	}
	return cmdVal, nil
}

func (c *cache) Delete(ctx context.Context, keys ...string) (int64, error) {
	write := c.c.Write()

	cmdVal, err := write.Del(ctx, keys...).Result()
	if err != nil {
		return 0, errors.WithStack(err)
	}
	return cmdVal, nil
}

func (c *cache) CachePutKey(ctx context.Context, key string, fn Func) error {
	_, err := c.Delete(ctx, key)
	if err != nil {
		return err
	}
	if fn != nil {
		fn()
	}
	return nil
}

func (c *cache) CacheEvictKey(ctx context.Context, fn Func, key string) error {
	if fn != nil {
		fn()
	}
	_, err := c.Delete(ctx, key)
	if err != nil {
		return err
	}
	return nil
}

func (c *cache) GetOrReload(ctx context.Context, key string, expire time.Duration, reload Reload) (string, error) {
	if reload == nil {
		return "", xerror.NewInternalServer("reload fun is nil")
	}

	v, _ := c.Get(ctx, key)
	// exist
	if v != "" {
		return v, nil
	}
	// wait one get rst
	out, err, _ := c.single.Do(key, func() (interface{}, error) {
		return reload(ctx)
	})
	if err != nil {
		return "", errors.WithStack(err)
	}

	rst, ok := out.(string)
	if !ok {
		return "", xerror.NewInternalServer("convert string err")
	}
	err = c.Set(ctx, key, rst, expire)
	if err != nil {
		return "", errors.WithStack(err)
	}
	return rst, nil

}

func random(origin time.Duration) time.Duration {
	r := rand.Intn(10) //nolint:gosec
	return origin + time.Duration(r)*time.Second
}

var UseMaster = struct{}{}

func ForceMaster(ctx context.Context) context.Context {
	return context.WithValue(ctx, UseMaster, UseMaster)
}

func NotFound(err error) bool {
	if err == nil {
		return false
	}
	return v8.Nil == err //nolint:errorlint
}
