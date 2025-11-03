package xutil

import (
	"github.com/pemistahl/lingua-go"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestDetectLanguage(t *testing.T) {
	assert.Equal(t, lingua.English.String(), DetectLanguage("Hello, world!", []lingua.Language{lingua.English, lingua.Chinese}))
	assert.Equal(t, lingua.Chinese.String(), DetectLanguage("哈哈哈", []lingua.Language{lingua.English, lingua.Chinese}))
}
