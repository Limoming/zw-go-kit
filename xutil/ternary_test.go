package xutil

import (
	"fmt"
	"testing"
)

func TestTernary(t *testing.T) {
	fmt.Println(TernaryString("Hi", "Hello"), TernaryString("", "Hello"))
	fmt.Println(TernaryInt32(1, 2), TernaryInt32(0, 2))
	fmt.Println(TernaryFloat64(1.0, 2.0), TernaryFloat64(0, 2.0))
	fmt.Println(TernaryAny(true, []string{"a", "b"}, "aaa"), TernaryAny(false, []string{"a", "b"}, 607))
}
