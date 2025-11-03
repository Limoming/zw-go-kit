package xutil

import (
	"fmt"
	"testing"
)

func TestFilterEmoji(t *testing.T) {
	fmt.Println(FilterEmoji("ice\U0001F9CA"))
	fmt.Println(FilterEmoji("辣🌶"))
}
