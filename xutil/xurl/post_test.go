package xurl

import "testing"

func TestPostJsonMessage(t *testing.T) {
	url := "https://www.feishu.cn/flow/api/trigger-webhook/ffc9bd6c67b1d33c03d1d02e112f1903"
	_ = PostJsonMessage(url, map[string]any{
		"type":  111,
		"type2": 1112,
	})
}
