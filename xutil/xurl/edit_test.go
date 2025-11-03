package xurl

import (
	"fmt"
	"net/url"
	"testing"
)

func TestUrl(t *testing.T) {
	parse, err := url.Parse("https://xxxx.com/xx/sdsd?x=1&y=2")
	if err != nil {
		t.Error(err)
	}
	fmt.Println(parse.Path)
	fmt.Println(parse.RawPath)
	fmt.Println(parse.RawQuery)
	fmt.Println(parse.Query().Encode())
}
