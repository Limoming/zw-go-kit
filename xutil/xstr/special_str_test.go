package xstr

import (
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestSpecialSearch(t *testing.T) {
	a := SpecialInvisibleClear("❤️Seven Star BBQ & Pocha Forest Hill")
	fmt.Printf(">%s<\n", a)
	xxxxxx(a)
	open, err := os.Open("/Users/xiaxia/Downloads/t_menu_item.csv")
	if err != nil {
		return
	}
	bytes, err := io.ReadAll(open)
	if err != nil {
		return
	}
	split := strings.Split(string(bytes), "\n")
	for _, s := range split {
		xxxxxx(SpecialInvisibleClear(s))
	}

}
func TestSpecialClear(t *testing.T) {

}

func xxxxxx(text string) {
	x1, x2 := SpecialAbnormalReplaceAndErrorTextWithInput(text, "?")
	if len(x2) > 0 {
		fmt.Printf("原始: >%s<   展示: >%s<   错误: >%s<\n", text, x1, x2)
	}
}
