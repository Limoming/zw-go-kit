package xcache

import (
	"context"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	gocache "github.com/patrickmn/go-cache"
	"github.com/pkg/errors"
	"golang.org/x/sync/singleflight"
	"time"
)

type memory struct {
	c      *gocache.Cache
	single singleflight.Group
}

func NewMemoryCache() Cache {
	return &memory{c: gocache.New(5*time.Minute, 10*time.Minute)}
}

func (m *memory) Set(_ context.Context, k string, v string, expiration time.Duration) error {
	m.c.Set(k, v, random(expiration))
	return nil
}

func (m *memory) Get(_ context.Context, key string) (string, error) {

	v, exist := m.c.Get(key)
	if !exist {
		return "", nil
	}
	return v.(string), nil
}

func (m *memory) IncrBy(_ context.Context, key string, decrement int64) (int64, error) {
	incrementInt64, err := m.c.IncrementInt64(key, decrement)
	if err != nil {
		return 0, errors.WithStack(err)
	}
	return incrementInt64, nil
}

func (m *memory) DecrBy(_ context.Context, key string, decrement int64) (int64, error) {
	decrementInt64, err := m.c.DecrementInt64(key, decrement)
	if err != nil {
		return 0, errors.WithStack(err)
	}
	return decrementInt64, nil
}

func (m *memory) HIncrBy(ctx context.Context, key string, field string, decrement int64) (int64, error) {
	return 0, errors.New("待实现")
}

func (m *memory) Delete(_ context.Context, keys ...string) (int64, error) {
	var count int64
	for _, key := range keys {
		m.c.Delete(key)
		count += 1
	}
	return count, nil
}

func (m *memory) CachePutKey(ctx context.Context, key string, fn Func) error {
	_, err := m.Delete(ctx, key)
	if err != nil {
		return err
	}
	if fn != nil {
		fn()
	}
	return nil
}
func (m *memory) CacheEvictKey(ctx context.Context, fn Func, key string) error {
	fn()
	_, err := m.Delete(ctx, key)
	if err != nil {
		return err
	}
	return nil
}

func (m *memory) GetOrReload(ctx context.Context, key string, expire time.Duration, reload Reload) (string, error) {
	if reload == nil {
		return "", xerror.NewInternalServer("reload fun is nil")
	}

	v, _ := m.Get(ctx, key)
	// exist
	if v != "" {
		return v, nil
	}
	// wait one get rst
	out, err, _ := m.single.Do(key, func() (interface{}, error) {
		return reload(ctx)
	})
	if err != nil {
		return "", errors.WithStack(err)
	}

	rst, ok := out.(string)
	if !ok {
		return "", xerror.NewInternalServer("convert string err")
	}
	m.c.Set(key, rst, expire)
	return rst, nil

}
