package xutil

import (
	"regexp"
)

func ReplaceContent(content, old, new string) string {
	reg := regexp.MustCompile(old)
	return reg.ReplaceAllString(content, new)
}
