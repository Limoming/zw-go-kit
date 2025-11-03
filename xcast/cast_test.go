package xcast

import (
	"fmt"
	"testing"
)

func TestStrSliceChunk(t *testing.T) {
	x := []string{"1", "2", "3", "3", "3", "3", "3", "3", "3", "3", "3", "3", "3", "3", "3", "3"}
	fmt.Println(len(x))
	strSliceChunk := StrSliceChunk(x, 3)
	fmt.Println(len(strSliceChunk))
}
