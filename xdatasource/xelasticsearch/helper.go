package xelasticsearch

import (
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/olivere/elastic/v7"
)

func IsNotFound(err error) bool {
	if err == nil {
		return false
	}
	errArr := xerror.Unwrap(err)
	for _, err2 := range errArr {
		if elastic.IsNotFound(err2) {
			return true
		}
	}
	return false
}
