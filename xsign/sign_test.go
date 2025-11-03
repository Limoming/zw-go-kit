package xsign

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"sort"
	"strings"
	"testing"
)

func TestSign(t *testing.T) {
	accessKey := "accessKey"
	timestamp := "timestamp"
	none := "none"
	salt := "&"
	sign := Sign(accessKey, salt, timestamp, none)
	assert.NotNil(t, sign)
	fmt.Printf("sign: %s\n", sign)
	ret := Check(accessKey, salt, sign, timestamp, none)
	assert.True(t, ret)
}
func TestSign2(t *testing.T) {
	accessKey := "111"
	secret := "111"
	authorization := "eyJhbGciOiJIUzUxMiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NTc5NzM1NTcsImlhdCI6MTY1Nzk3MzQ5NywicGF5bG9hZCI6IntcImN1c3RvbWVySWRcIjpcIjE0MzcxODgwNTM1NTM2NDM1MlwifSJ9.DAEGqqHivYigPjO76QGqBbLHRrZFZ68D0ZvTv063lJhIjEO2N8A0EyYTnmK47fjE9v-rbB0G3NcoWviOFo-u5g"
	timestamp := "1658067741399"
	nonce := "d84cc542-d3de-4a2f-8a56-ee27dd360202"
	meta := "{\"appId\":\"ordering\",\"appMarket\":\"GP\",\"appName\":\"Customer\",\"appType\":\"App\",\"appVersion\":\"0.0.24\",\"city\":\"MY-Default\",\"country\":\"MY\",\"deviceId\":\"zw2a359700eee94377f9f0f0504488fc138\",\"deviceLat\":\"29.50872279\",\"deviceLng\":\"106.48731309\",\"deviceModel\":\"Mi 10 Pro\",\"deviceOsVersion\":\"12\",\"deviceType\":\"Android\",\"ip\":null,\"language\":\"zh-Hans\",\"lat\":\"29.60453\",\"lng\":\"106.498802\",\"pushToken\":\"eXokeuwTDMKF046ZgaSVEW:APA91bGqrQFaUYPt6poOQZ0e_DdWixPYpCoFF0YcglMEOfsSHgxIDVa85CGJsUAEvXxprfEpcPrSQJd3A_hAaHM_QsBoe-5SGMx7vDxYtFHxFZkHbv2f7qDG0aJYbpqr9Yh9knoEAPNE\",\"timeZone\":\"Asia/Shanghai\"}"
	url := "/ordering/v1/conf/homes?tabbar=home"
	method := "GET"
	body := ""

	verifyEmptyArr := []string{timestamp, nonce, meta, url, method}
	optionalArr := []string{authorization, body}

	for _, s := range optionalArr {
		if len(s) > 0 {
			verifyEmptyArr = append(verifyEmptyArr, s)
		}
	}

	signStr := Sign(accessKey, secret, verifyEmptyArr...)
	signs := append([]string{accessKey, secret}, verifyEmptyArr...)
	sort.Strings(signs)
	fmt.Printf("signStr: %s\n", strings.Join(signs, "&"))
	fmt.Printf("sign: %s\n", signStr)
}
func TestSign3(t *testing.T) {
	accessKey := "111"
	secret := "111"
	authorization := ""
	timestamp := "1658113670186"
	nonce := "7abjof8jrh4gm5jq"
	meta := "{\"language\":\"zh-Hans\",\"country\":\"MY\",\"city\":\"MY-Default\",\"appType\":\"H5\",\"lng\":\"145.068663\",\"lat\":\"-37.846382\"}"
	url := "/ordering/v1/conf/configurations/me"
	method := "GET"
	body := ""

	verifyEmptyArr := []string{timestamp, nonce, meta, url, method}
	optionalArr := []string{authorization, body}

	for _, s := range optionalArr {
		if len(s) > 0 {
			verifyEmptyArr = append(verifyEmptyArr, s)
		}
	}

	signStr := Sign(accessKey, secret, verifyEmptyArr...)
	signs := append([]string{accessKey, secret}, verifyEmptyArr...)
	sort.Strings(signs)
	fmt.Printf("signStr: %s\n", strings.Join(signs, "&"))
	fmt.Printf("sign: %s\n", signStr)
}
