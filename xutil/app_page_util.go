package xutil

import (
	"encoding/base64"
	"strconv"
)

type XPage struct {
	Offset   int
	Limit    int
	StartKey string
	nextKey  string
}

func (p *XPage) NextKey(dataLen int) string {
	if dataLen >= p.Limit {
		return p.nextKey
	}
	return ""
}

const (
	Limit5  = 5
	Limit10 = 10
	Limit20 = 20
	Limit50 = 50
)

// GetPageInfo 使用默认的分页数量分页
func GetPageInfo(startKey string) (*XPage, error) {
	return GetPage(startKey, 0)
}

// GetPage 指定 limit 的分页查询
func GetPage(startKey string, limit int) (*XPage, error) {
	var err error
	page := 1
	if len(startKey) > 0 {
		if page, err = strconv.Atoi(startKey); err != nil {
			return nil, err //nolint:wrapcheck
		}
		if page <= 0 {
			page = 1
		}
	}

	// 默认每页查 10 条
	if limit == 0 {
		limit = Limit10
	}

	return &XPage{
		Offset:   (page - 1) * limit,
		Limit:    limit,
		StartKey: startKey,
		nextKey:  strconv.Itoa(page + 1),
	}, nil
}

// GetPageInfoWithB64Encoding startKey、nextKey 为 base64编码, 每页使用默认的查询数量
func GetPageInfoWithB64Encoding(startKey string, limit int) (*XPage, error) {
	return GetPageWithB64Encoding(startKey, 0)
}

// GetPageWithB64Encoding startKey、nextKey 为 base64编码
func GetPageWithB64Encoding(startKey string, limit int) (*XPage, error) {
	var err error
	page := 1
	if len(startKey) > 0 {
		page, err = DecodeKey(startKey)
		if err != nil {
			return nil, err
		}
		if page <= 1 {
			page = 1
		}
	}

	// 默认每页查 10 条
	if limit == 0 {
		limit = Limit10
	}

	nextPageStr := strconv.Itoa(page + 1)

	return &XPage{
		Offset:   (page - 1) * limit,
		Limit:    limit,
		StartKey: startKey,
		nextKey:  EncodeKey(nextPageStr),
	}, nil
}

func EncodeKey(pageStr string) string {
	return base64.StdEncoding.EncodeToString([]byte(pageStr))
}

func DecodeKey(key string) (int, error) {
	decodeStr, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return 0, err
	}

	var page int
	if page, err = strconv.Atoi(string(decodeStr)); err != nil {
		return 0, err //nolint:wrapcheck
	}
	if page <= 1 {
		page = 1
	}

	return page, nil
}
