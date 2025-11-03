package xsign

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/infinitas-plus/zw-go-kit/xheader"
	"io/ioutil"
	"sort"
	"strings"
)

func Sign(key string, secret string, data ...string) string {
	signs := data
	signs = append(signs, key, secret)
	sort.Strings(signs)
	sign := strings.Join(signs, "&")
	h := md5.New()
	h.Write([]byte(sign))
	return strings.ToUpper(hex.EncodeToString(h.Sum(nil)))
}

func Check(key string, secret string, sign string, data ...string) bool {
	sg := Sign(key, secret, data...)
	return sg == sign
}

func Verify(ctx context.Context, keySecret map[string]string) bool {
	accessKey := xheader.AccessKey(ctx)
	secret, ok := keySecret[accessKey]
	if !ok {
		return false
	}
	sign := xheader.Sign(ctx)
	if len(sign) == 0 {
		return false
	}

	authorization := xheader.Auth(ctx)
	timestamp := xheader.Timestamp(ctx)
	nonce := xheader.Nonce(ctx)
	meta := xheader.Meta(ctx)
	url := ""
	method := ""
	body := ""

	if tr, ok := transport.FromServerContext(ctx); ok {
		if tr.Kind() == transport.KindHTTP {
			if ht, ok := tr.(http.Transporter); ok {
				request := ht.Request()
				url = request.URL.RequestURI()
				method = request.Method
				if request.GetBody != nil {
					bodyRead, bodyReadErr := request.GetBody()
					if bodyReadErr == nil {
						bytes, _ := ioutil.ReadAll(bodyRead)
						body = string(bytes)
					}
				}
			}
		}
	}

	verifyEmptyArr := []string{timestamp, nonce, meta, url, method}
	for _, s := range verifyEmptyArr {
		if len(s) == 0 {
			return false
		}
	}

	optionalArr := []string{authorization, body}

	for _, s := range optionalArr {
		if len(s) > 0 {
			verifyEmptyArr = append(verifyEmptyArr, s)
		}
	}

	return Check(accessKey, secret, sign, verifyEmptyArr...)
}
