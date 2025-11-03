package xid

import (
	"context"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/pkg/errors"
	"gopkg.in/mgo.v2/bson"
	"sync"
)

var defaultSvcName = ""
var defaultIdClient Client

func InitIdClient(svcName xconstant.ServiceName, c Client) {
	defaultSvcName = svcName.String()
	defaultIdClient = c
}

type Client interface {
	NextId(ctx context.Context, svcName string) (string, error)
	NextIds(ctx context.Context, svcName string, num int32) ([]string, error)
}

type IdsStore interface {
	NextId() string
}

type idsStoreImpl struct {
	ids    []string
	prefix string
	size   int64
	offset int64
	mutex  *sync.Mutex
}

func (s *idsStoreImpl) NextId() string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.offset < s.size {
		id := s.ids[s.offset]
		s.offset++
		if len(s.prefix) > 0 {
			return s.prefix + id
		}
		return id
	}
	panic("ids length overflow")
}

func nextSvcId(ctx context.Context, svcName string) (string, error) {
	return defaultIdClient.NextId(ctx, svcName)
}
func nextSvcIds(ctx context.Context, svcName string, num int) ([]string, error) {
	return defaultIdClient.NextIds(ctx, svcName, int32(num))
}

func NextId(ctx context.Context, prefix ...string) (string, error) {
	return NextSvcId(ctx, defaultSvcName, prefix...)
}

// NextObjectId id生成器
func NextObjectId(prefix string) string {
	idHex := bson.NewObjectId().Hex()
	if prefix == "" {
		return idHex
	}
	return prefix + "_" + idHex
}

func NextSvcId(ctx context.Context, svcName string, prefix ...string) (string, error) {
	id, err := nextSvcId(ctx, svcName)
	if err != nil {
		return "", errors.WithStack(err)
	}
	if len(prefix) == 0 {
		return id, nil
	}
	return prefix[0] + id, nil
}
func NextIds(ctx context.Context, num int, prefix ...string) (IdsStore, error) {
	return NextSvcIds(ctx, defaultSvcName, num, prefix...)
}
func NextSvcIds(ctx context.Context, svcName string, num int, prefix ...string) (IdsStore, error) {
	ids, err := nextSvcIds(ctx, svcName, num)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	p := ""
	if len(prefix) > 0 {
		p = prefix[0]
	}

	return &idsStoreImpl{
		ids:    ids,
		prefix: p,
		size:   int64(len(ids)),
		offset: 0,
		mutex:  new(sync.Mutex),
	}, nil
}
