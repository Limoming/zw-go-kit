package xutil

import (
	"context"
	"fmt"
	"testing"
)

func TestResizeUrlEncrypt1(t *testing.T) {

	xx := make(map[string]interface{}, 100)
	for i := 0; i < 1000; i++ {
		xx[ResizeUrlEncrypt(context.Background(), "1.jpg")] = 1
	}

	fmt.Printf("%d", len(xx))
}
