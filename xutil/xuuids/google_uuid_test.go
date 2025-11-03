package xuuids

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGoogleUUIDV4(t *testing.T) {
	uStr, err := GetUInt32V4UUID()
	fmt.Println(uStr)
	assert.Nil(t, err)
	assert.NotNil(t, uStr)
}
