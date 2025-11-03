package xcron

import (
	"context"
	"fmt"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xroutines"
	"time"
)

var _ transport.Server = (*Server)(nil)

func NewServer(m []middleware.Middleware) *Server {
	return &Server{
		cronHandleList: make([]*handleTask, 0),
		m:              m,
	}
}

type Server struct {
	cronHandleList []*handleTask
	m              []middleware.Middleware
}

func (c *Server) Start(ctx context.Context) error {
	for _, cronHandle := range c.cronHandleList {
		cronHandle.Run()
	}
	xlog.Log().Infof(context.Background(), fmt.Sprintf("[Cron] running -> %d", len(c.cronHandleList)))
	return nil
}
func (c *Server) handleAllStop() bool {
	for _, task := range c.cronHandleList {
		if task.Running() {
			xlog.Log().Infof(context.Background(), "[Cron] stop wait task running")
			return false
		}
	}
	return true
}
func (c *Server) Stop(ctx context.Context) error {
	for _, cronHandle := range c.cronHandleList {
		go cronHandle.Close()
	}
	timer := time.NewTimer(time.Second * 1)
	defer timer.Stop()
	for {
		if c.handleAllStop() {
			xlog.Log().Infof(context.Background(), "[Cron] stopped")
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err() //nolint:wrapcheck
		case <-timer.C:
			timer.Reset(time.Second * 1)
		}
	}
}

type CronHandle interface {
	Handle(ctx context.Context, data HandleTaskData) error
}
type HandleTaskData interface {
}

var _ HandleTaskData = (*HandleTaskRequest)(nil)

type HandleTaskRequest struct {
}

func workerHandler(m []middleware.Middleware, e CronHandle) middleware.Handler {
	hc := func(ctx context.Context, req any) (any, error) {
		err := e.Handle(ctx, req.(HandleTaskData))
		return nil, err
	}
	if len(m) == 0 {
		return hc
	}
	return middleware.Chain(m...)(hc)
}

func newHandleTask(m []middleware.Middleware, e CronHandle, cornRegisterInfo *cornRegisterInfo, eventOption *cornRegisterInfoOption) *handleTask {
	return &handleTask{
		name:     cornRegisterInfo.name,
		running:  false,
		closeCh:  make(chan struct{}),
		handler:  workerHandler(m, e),
		interval: cornRegisterInfo.interval,
	}
}

type handleTask struct {
	name     string
	running  bool
	closeCh  chan struct{}
	handler  middleware.Handler
	interval time.Duration
}

func (h *handleTask) Running() bool {
	return h.running
}
func (h *handleTask) run() {
	defer xroutines.Recover()
	// 构建上下文
	ctx := transport.NewServerContext(context.Background(), &Transport{
		endpoint:    h.name,
		operation:   h.name,
		reqHeader:   headerCarrier{},
		replyHeader: headerCarrier{},
	})
	_, err := h.handler(ctx, &HandleTaskRequest{})
	if err != nil {
		// 打印业务结束日志
		xlog.Log().Errorw(ctx, map[string]string{
			"component": "cron",
			"status":    "error",
			"name":      h.name,
			"error":     fmt.Sprintf("%+v", err),
		})
	}
}

func (h *handleTask) Run() {
	go func(l *handleTask) {
		defer xroutines.Recover(func() {
			l.running = false
		})
		l.running = true
		l.run()
		timer := time.NewTimer(l.interval)
		defer timer.Stop()
		for {
			select {
			case <-h.closeCh:
				l.running = false
				return
			case <-timer.C:
				l.run()
				timer.Reset(l.interval)
			}
		}
	}(h)
}
func (h *handleTask) Close() {
	xroutines.RunSafe(func() {
		close(h.closeCh)
	})
}
