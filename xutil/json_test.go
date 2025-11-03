package xutil

import (
	"fmt"
	"testing"
)

func TestJson(t *testing.T) {
	marshal, err := ktJson.Marshal(map[string]interface{}{
		"xx": "xxx",
	})
	if err != nil {
		return
	}

	fmt.Println(string(marshal))
}
