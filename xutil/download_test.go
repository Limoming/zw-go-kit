package xutil

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestDownloadFromUrl(t *testing.T) {
	bytes, err := DownloadFromUrl("http://macmini:4566/zw.file.testing/NKL360 MALAYSIA Commission Invoice COMMISSION-INV-my_p_1-ts_62c40b5d5e769e5c41ad7cc7.pdf")
	assert.Nil(t, err)
	fmt.Println(bytes.Len())
}
