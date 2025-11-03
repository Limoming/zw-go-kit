package xstr

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestStrSubStr(t *testing.T) {
	s := "abc这是一个xyz测试字符串😄x，测试一下"
	r := SubStrRange(s, 4)
	assert.Equal(t, "abc这", r)

	r1 := SubStrRange(s, 16)
	assert.Equal(t, "abc这是一个xyz测试字符串😄", r1)
}

func TestTrimSpaceAfterSplit(t *testing.T) {
	s := "abc,, ,d, "
	l := TrimSpaceAfterSplit(s, ",")
	assert.Equal(t, 2, len(l))
}
