package xcache

import (
	"context"
	v8 "github.com/go-redis/redis/v8"
	"time"
)

type Func func()

type Reload func(ctx context.Context) (string, error)

type Cache interface {
	// Set KV
	Set(ctx context.Context, key string, value string, expiration time.Duration) error

	// Get KV
	Get(ctx context.Context, key string) (string, error)

	// GerOrReload 获取指定key,key不存在重新加载到Cache中
	GetOrReload(ctx context.Context, key string, expiration time.Duration, reload Reload) (string, error)

	// Delete 删除指定key
	Delete(ctx context.Context, keys ...string) (int64, error)

	// CachePutKey 执行函数先清除缓存
	CachePutKey(ctx context.Context, key string, fn Func) error

	// CacheEvictKey 执行函数后清除缓存
	CacheEvictKey(ctx context.Context, fn Func, key string) error

	// IncrBy 原子增长x
	IncrBy(ctx context.Context, key string, decrement int64) (int64, error)

	// DecrBy 原子减少x
	DecrBy(ctx context.Context, key string, decrement int64) (int64, error)

	HIncrBy(ctx context.Context, key string, field string, decrement int64) (int64, error)
}

type RedisCache interface {
	InnerClient() *v8.ClusterClient
}
