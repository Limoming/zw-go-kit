package xutil

import (
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xutil/xuuids"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestId2Code(t *testing.T) {
	for i := 0; i < 10000; i++ {
		id, err := xuuids.GetUInt64V4UUID()
		if err != nil {
			panic(err)
		}
		code := Id2Code(id, 6, true)
		id2, err := Code2Id(code)
		if err != nil {
			panic(err)
		}
		assert.Equal(t, id, id2, "they should be equal")
		fmt.Printf("%d %d %t %s\n", id, id2, id == id2, code)
	}

}
