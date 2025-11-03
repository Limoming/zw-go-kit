package xjson

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestJson(t *testing.T) {
	a := "Fen & Fen"
	aa, _ := ToStringNoEscapeHtml(a)
	bb, _ := json.Marshal(a)
	fmt.Println(aa, string(bb))
	a = "<p>aaaa</p>"
	aa, _ = ToStringNoEscapeHtml(a)
	bb, _ = json.Marshal(a)
	fmt.Println(aa, string(bb))

}
