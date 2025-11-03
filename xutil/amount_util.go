package xutil

import (
	"context"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xi18n"
	"github.com/shopspring/decimal"
	"golang.org/x/text/language"
	"math"
)

func toStringNoZero(money float64, scale int32) string {
	return decimal.NewFromFloat(money).Round(scale).String()
}

// MoneyShow  显示金额  $123.44  $123
func MoneyShow(money float64, currencySymbolAbbr string) string {
	return MoneyShowWithShow(money, currencySymbolAbbr, true)
}

// MoneyShowWithShow  显示金额  $123.44  $123
func MoneyShowWithShow(money float64, currencySymbolAbbr string, show bool) string {
	return MoneyShowScale2(money, currencySymbolAbbr, show, false)
}

// MoneyShowScale2  显示金额  -$123.44  $123
func MoneyShowScale2(money float64, currencySymbolAbbr string, show bool, minus bool) string {
	return MoneyShowFull(money, currencySymbolAbbr, show, minus, 2)
}

// MoneyShowFull  显示金额  -$123.44  $123
func MoneyShowFull(money float64, currencySymbolAbbr string, show bool, minus bool, scale int32) string {
	if !show {
		return ""
	}
	minusStr := ""
	if minus {
		minusStr = "-"
	}
	return fmt.Sprintf("%s%s%s", minusStr, currencySymbolAbbr, toStringNoZero(math.Abs(money), scale))
}

// DiscountShowWithLangTag  显示折扣 5.1折  49% off       discountRate 40  表示 40% off / 6折
func DiscountShowWithLangTag(lang language.Tag, discountType string, discountRate float64) string {
	if discountType != xconstant.DiscountTypeRate {
		return ""
	}

	if discountRate >= 100 {
		return ""
	}
	return xi18n.NewI18nResource(
		fmt.Sprintf("%s%% OFF", toStringNoZero(discountRate, 1)),
		fmt.Sprintf("%s折", toStringNoZero((100-discountRate)/10, 1)),
	).GetText(lang)
	//return fmt.Sprintf("%s%% off", toStringNoZero(discountRate, 1))
}

// DiscountShow  显示折扣 5.1折  49% off
func DiscountShow(ctx context.Context, discountType string, discountRate float64) string {
	return DiscountShowWithLangTag(xi18n.FromContextLang(ctx), discountType, discountRate)
}

// DiscountCalculation 优惠计算  优惠了多少钱 1.  money 40  discountType Amount discountAmount  40   表示优惠了 40     2.  money 40  discountType Rate discountRate  40    表示优惠了 16
func DiscountCalculation(money float64, discountType string, discountAmount float64, discountRate float64, discountRateMaxAmount float64) float64 {
	if discountType == xconstant.DiscountTypeRate {
		discountFee, _ := decimal.NewFromFloat(money * discountRate / 100).Round(2).Float64()
		if discountRateMaxAmount == -1 || discountRateMaxAmount == 0 || discountFee <= discountRateMaxAmount {
			return discountFee
		}
		return discountRateMaxAmount
	}
	if discountType == xconstant.DiscountTypeAmount {
		if discountAmount > money {
			return money
		}
		return discountAmount
	}
	return 0
}

func DiscountCalculationWithNoMaxAmount(money float64, discountType string, discountAmount float64, discountRate float64) float64 {
	return DiscountCalculation(money, discountType, discountAmount, discountRate, -1)
}

// PriceCalculation 现价多少  优惠了多少钱 1.  money 40  discountType Amount discountAmount  40   表示现价 40     2.  money 40  discountType Rate discountRate  40    表示现价 16
func PriceCalculation(money float64, discountType string, discountAmount float64, discountRate float64) float64 {
	if discountType == xconstant.DiscountTypeRate {
		discountFee, _ := decimal.NewFromFloat(money - (money * discountRate / 100)).Round(2).Float64()
		return discountFee
	}
	if discountType == xconstant.DiscountTypeAmount {
		return discountAmount
	}
	return money
}

// GetSmallestYuanCurrency 获取最小单位为元的货币
func GetSmallestYuanCurrency() *[]string {
	smallestYuanCurrency := []string{"JPY"}
	return &smallestYuanCurrency
}

// IsSpecialCurrency 是否特殊货币符号
func IsSpecialCurrency(currency string) bool {
	for _, c := range *GetSmallestYuanCurrency() {
		if currency == c {
			return true
		}
	}
	return false
}

// DecimalYuanToInt64Fen 将元转成分，最小单位日元等货币是元
func DecimalYuanToInt64Fen(amount decimal.Decimal, currency string) int64 {
	specialCurrency := IsSpecialCurrency(currency)
	ratio := decimal.NewFromInt(100)
	if specialCurrency {
		ratio = decimal.NewFromInt(1)
	}
	return amount.Mul(ratio).Round(2).IntPart()
}

// DecimalYuanToInt32Fen 将元转成分，最小单位日元等货币是元
func DecimalYuanToInt32Fen(amount decimal.Decimal, currency string) int32 {
	int64Fen := DecimalYuanToInt64Fen(amount, currency)
	return int32(int64Fen)
}

// IntFenToDecimalYuan 将分转成元
func IntFenToDecimalYuan(amount int64, currency string) decimal.Decimal {
	specialCurrency := IsSpecialCurrency(currency)
	intDecimal := decimal.NewFromInt(amount)
	ratio := decimal.NewFromInt(100)
	if specialCurrency {
		ratio = decimal.NewFromInt(1)
	}
	return intDecimal.Div(ratio).Round(2)
}

// FormatDecimalWithSymbol 根据货币符号返回字符串金额
func FormatDecimalWithSymbol(amount decimal.Decimal, symbol string) string {
	sign := "-"
	if amount.GreaterThanOrEqual(decimal.Zero) {
		sign = ""
	}
	return fmt.Sprintf("%s%s%s", sign, symbol, amount.Abs().StringFixed(2))
}

// FormatDecimalWithSymbolWithFixed 根据货币符号返回字符串金额
func FormatDecimalWithSymbolWithFixed(amount decimal.Decimal, symbol string, places int32) string {
	sign := "-"
	if amount.GreaterThanOrEqual(decimal.Zero) {
		sign = ""
	}
	return fmt.Sprintf("%s%s%s", sign, symbol, amount.Abs().StringFixed(places))
}
