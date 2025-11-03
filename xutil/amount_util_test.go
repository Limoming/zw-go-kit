package xutil

import (
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/shopspring/decimal"
	"golang.org/x/text/language"
	"testing"
)

func Test_toStringNoZero(t *testing.T) {

	fmt.Println(toStringNoZero(12.23, 2))
	fmt.Println(toStringNoZero(12.235, 2))
	fmt.Println(toStringNoZero(12.00, 2))
	fmt.Println(toStringNoZero(12.10, 2))
	fmt.Println(toStringNoZero(10.00, 2))
}

func Test_DiscountSho(t *testing.T) {
	fmt.Println(DiscountShowWithLangTag(language.English, xconstant.DiscountTypeRate, 40))
	fmt.Println(DiscountShowWithLangTag(language.SimplifiedChinese, xconstant.DiscountTypeRate, 40))
}
func Test_DiscountCalculation(t *testing.T) {
	fmt.Println(DiscountCalculation(40, xconstant.DiscountTypeRate, 0, 40, 100))
}

func TestFormatDecimalWithSymbol(t *testing.T) {
	fmt.Println(FormatDecimalWithSymbol(decimal.NewFromFloat(0.0), "+"))
	fmt.Println(FormatDecimalWithSymbolWithFixed(decimal.NewFromInt(1), "-", 0))
}
