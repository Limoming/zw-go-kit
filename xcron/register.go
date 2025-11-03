package xcron

import (
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xcontainer"
	"github.com/pkg/errors"
	"go.uber.org/dig"
	"time"
)

func RegisterCron(f func(register Register) (Register, error)) error {
	r, err := f(newRegister())
	if err != nil {
		return err
	}
	c := xcontainer.Container()
	err = c.Invoke(func(i *Server, bootstrap *xconfig.AppInfo) error {
		as := new(CronHandle)
		for _, eventInfo := range r.getEvents() {
			s := c.Scope(fmt.Sprintf("RegisterCron_%s", eventInfo.name))
			err = s.Provide(eventInfo.constructor, dig.As(as), dig.Export(false))
			if err != nil {
				return errors.WithStack(err)
			}
			err = s.Invoke(func(e CronHandle) error {
				eventOption := &cornRegisterInfoOption{}
				for _, opt := range eventInfo.opts {
					opt.applyOption(eventOption)
				}
				return registerCron(i, e, eventInfo, eventOption)
			})
		}
		return nil
	})

	if err != nil {
		return errors.WithStack(err)
	}

	return nil
}

func registerCron(i *Server, e CronHandle, cornRegisterInfo *cornRegisterInfo, eventOption *cornRegisterInfoOption) error {
	i.cronHandleList = append(i.cronHandleList, newHandleTask(i.m, e, cornRegisterInfo, eventOption))
	return nil
}

type Register interface {
	Register(name string, interval time.Duration, constructor any, opts ...CornRegisterInfoOption) Register
	getEvents() []*cornRegisterInfo
}

type register struct {
	cronList []*cornRegisterInfo
}

func newRegister() Register {
	return &register{
		cronList: make([]*cornRegisterInfo, 0, 10),
	}
}
func (c *register) Register(name string, interval time.Duration, constructor any, opts ...CornRegisterInfoOption) Register {
	c.cronList = append(c.cronList, &cornRegisterInfo{
		name:        name,
		interval:    interval,
		constructor: constructor,
		opts:        opts,
	})
	return c
}

func (c *register) getEvents() []*cornRegisterInfo {
	return c.cronList
}

type cornRegisterInfo struct {
	name        string
	interval    time.Duration
	constructor any
	opts        []CornRegisterInfoOption
}

type CornRegisterInfoOption interface {
	applyOption(*cornRegisterInfoOption)
}
type cornRegisterInfoOption struct {
}
