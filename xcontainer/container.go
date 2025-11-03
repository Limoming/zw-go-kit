package xcontainer

import (
	"github.com/pkg/errors"
	"go.uber.org/dig"
)

var c *dig.Container = dig.New()

func Container() *dig.Container {
	return c
}

func SimpleProvider(constructors ...interface{}) error {
	for _, constructor := range constructors {
		err := c.Provide(constructor)
		if err != nil {
			return errors.WithStack(err)
		}
	}
	return nil
}

func SimpleInvoke(functions ...interface{}) error {
	for _, function := range functions {
		err := c.Invoke(function)
		if err != nil {
			return errors.WithStack(err)
		}
	}
	return nil
}

type In struct {
	dig.In
}
