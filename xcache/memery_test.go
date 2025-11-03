package xcache

import (
	"context"
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestNewMemoryCache(t *testing.T) {
	c := NewMemoryCache()
	if c == nil {
		panic("nil")
	}
}

func TestSet(t *testing.T) {
	c := NewMemoryCache()
	err := c.Set(context.Background(), "1", "1", 5*time.Second)
	if err != nil {
		panic(err)
	}
	time.Sleep(4 * time.Second)
	get, err := c.Get(context.Background(), "1")
	if err != nil {
		panic(err)
	}
	assert.Equal(t, get, "1", "they should be equal")
	time.Sleep(4 * time.Second)
	get, err = c.Get(context.Background(), "1")
	if err != nil {
		panic(err)
	}
	assert.Equal(t, get, "", "they should be empty")

}

func TestCacheEvictKey(t *testing.T) {
	c := NewMemoryCache()
	err := c.Set(context.Background(), "1", "1", 10*time.Second)
	if err != nil {
		panic(err)
	}
	err = c.CacheEvictKey(context.Background(), func() {
		println("do")
	}, "1")
	if err != nil {
		panic(err)
	}
	get, err := c.Get(context.Background(), "1")
	if err != nil {
		return
	}
	assert.NotEqual(t, get, "1", "they should not be equal")
}
