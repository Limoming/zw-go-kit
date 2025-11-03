package xurl

import (
	"github.com/pkg/errors"
	"net/url"
	"strings"
)

func EncodeURI(urlStr string) string {
	return url.PathEscape(urlStr)
}
func DecodeURI(urlStr string) string {
	r, _ := url.PathUnescape(urlStr)
	return r
}
func DecodeURIE(urlStr string) (string, error) {
	unescape, err := url.PathUnescape(urlStr)
	if err != nil {
		return "", errors.WithStack(err)
	}
	return unescape, nil
}

func EncodeURIComponent(urlStr string) string {
	r := url.QueryEscape(urlStr)
	r = strings.Replace(r, "+", "%20", -1)
	return r
}
func DecodeURIComponent(urlStr string) string {
	r, _ := DecodeURIComponentE(urlStr)
	return r
}
func DecodeURIComponentE(urlStr string) (string, error) {
	unescape, err := url.QueryUnescape(urlStr)
	if err != nil {
		return "", errors.WithStack(err)
	}
	return unescape, nil
}
