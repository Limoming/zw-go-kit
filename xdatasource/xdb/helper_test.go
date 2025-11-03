package xdb

import (
	"fmt"
	"gorm.io/gorm"
	"testing"
)

func Test_WrapRecordNotFoundErrorWithMsg(t *testing.T) {

	err := WrapRecordNotFoundErrorWithMsg(gorm.ErrRecordNotFound, "xxx")
	isRecordNotFound := IsRecordNotFoundErrorByError(err)
	fmt.Println(isRecordNotFound)
}
