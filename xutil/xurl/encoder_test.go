package xurl

import (
	"fmt"
	"net/url"
	"testing"
)

func TestEncodeURIComponent(t *testing.T) {
	fmt.Println(url.QueryEscape("http://www.baidu.com?xx=1&xxx=11"))
	fmt.Println(url.PathEscape("http://www.baidu.com?xx=1&xxx=11"))

	fmt.Println(url.PathEscape("EASI Mart 百家优选 (即送/预送) Non-Halal"))
	fmt.Println(EncodeURI("EASI Mart 百家优选 (即送/预送) Non-Halal"))
	fmt.Println(url.QueryEscape("EASI Mart 百家优选 (即送/预送) Non-Halal"))
	fmt.Println(EncodeURIComponent("EASI Mart 百家优选 (即送/预送) Non-Halal"))

	fmt.Println(url.QueryEscape("++EASI Mart 百家优选 (即送/预送) Non-Halal"))
	fmt.Println(EncodeURIComponent("++EASI Mart 百家优选 (即送/预送) Non-Halal"))
}

func TestDecodeURIComponent(t *testing.T) {
	fmt.Println(DecodeURIComponent("EASI+Mart+%E7%99%BE%E5%AE%B6%E4%BC%98%E9%80%89+%28%E5%8D%B3%E9%80%81%2F%E9%A2%84%E9%80%81%29+Non-Halal"))
	fmt.Println(DecodeURIComponent("EASI%20Mart%20%E7%99%BE%E5%AE%B6%E4%BC%98%E9%80%89%20%28%E5%8D%B3%E9%80%81%2F%E9%A2%84%E9%80%81%29%20Non-Halal"))
}
