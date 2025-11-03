package xutil

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestPage(t *testing.T) {
	startKey := ""
	page, _ := GetPage(startKey, 0)
	assert.Equal(t, Limit10, page.Limit)
	assert.Equal(t, 0, page.Offset)
	assert.Equal(t, "2", page.NextKey)

	startKey = "2"
	page, _ = GetPage(startKey, 0)
	assert.Equal(t, Limit10, page.Limit)
	assert.Equal(t, "2", page.StartKey)
	assert.Equal(t, "3", page.NextKey)
	assert.Equal(t, 10, page.Offset)
}

func TestPageWithB64(t *testing.T) {
	startKey := ""
	page, _ := GetPageInfoWithB64Encoding(startKey, 0)
	assert.Equal(t, Limit10, page.Limit)
	assert.Equal(t, 0, page.Offset)
	assert.Equal(t, "Mg==", page.NextKey)

	startKey = "Mg=="
	page, _ = GetPageInfoWithB64Encoding(startKey, 0)
	assert.Equal(t, Limit10, page.Limit)
	assert.Equal(t, "Mg==", page.StartKey)
	assert.Equal(t, "Mw==", page.NextKey)
}
