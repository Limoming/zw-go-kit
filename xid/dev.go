package xid

import (
	"context"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"math/rand"
	"time"
)

type devIdClient struct {
}

func NewDevIdClient() Client {
	return &devIdClient{}
}

func AutoDevIdClient(f func() (Client, error)) (Client, error) {
	if !xenv.Local() {
		return f()
	}
	return &devIdClient{}, nil
}

func (l *devIdClient) NextId(ctx context.Context, svcName string) (string, error) {
	i := rand.Intn(8999999) + 1000000 //nolint:gosec
	return fmt.Sprintf("%d%d", time.Now().UnixNano(), i), nil
}
func (l *devIdClient) NextIds(ctx context.Context, svcName string, xNum int32) ([]string, error) {
	num := int(xNum)
	ids := make([]string, 0, num)
	for i := 0; i < num; i++ {
		id, err := nextSvcId(ctx, svcName)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}
