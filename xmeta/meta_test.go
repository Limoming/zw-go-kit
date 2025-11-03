package xmeta

import (
	"context"
	"testing"
)

func TestContext(t *testing.T) {
	// root
	ctx := context.Background()
	println("root context", ctx)

	switchedCtx := thisIsCtxFunc(ctx)
	println(switchedCtx == ctx)

	println("abc", ctx.Value("a"))
	println("abc1", switchedCtx.Value("a"))
}

func thisIsCtxFunc(ctx context.Context) context.Context {
	ctx = context.WithValue(ctx, "a", "b")
	return ctx
}
