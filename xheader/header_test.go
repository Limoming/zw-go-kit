package xheader

import (
	"encoding/json"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestMetaExtension_Get(t *testing.T) {
	s := `{
    "device_id": "C84C6AEB-F55E-4767-B5B3-5D20A5847D60",
    "device_type": "iOS",
    "device_model": "iPhone9,1",
    "device_os_version": "14.0",
    "lat": "lat",
    "lng": "lng",
    "time_zone": "",
    "language": "",
    "city": "Melb",
    "country": "AU",
    "app_version": "",
    "app_name": "Customer",
    "app_type": "App"
}`

	meta := new(MetaExtension)
	err := json.Unmarshal([]byte(s), meta)
	assert.Nil(t, err)
	v := meta.Get(DeviceId)
	assert.Equal(t, "C84C6AEB-F55E-4767-B5B3-5D20A5847D60", v)
}
