package xtraefik

import (
	"crypto/md5"
	"encoding/hex"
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
