package xarr

import (
	"fmt"
	"testing"
)

func TestStrArrLengthCompletion(t *testing.T) {
	xx := []string{"a", "b", "c"}
	xx = StrArrLengthCompletion(xx, 5, "aa")
	fmt.Println(len(xx), xx)
}
