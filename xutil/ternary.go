package xutil

import (
	"github.com/samber/lo"
	"github.com/shopspring/decimal"
)

// TernaryFloat64
// @Description: 浮点数三元运算
// @param a
// @param b
// @param c
// @return float64
func TernaryFloat64(b, c float64) float64 {
	if b > 0 {
		return decimal.NewFromFloat(b).Round(2).InexactFloat64()
	}

	return decimal.NewFromFloat(c).Round(2).InexactFloat64()
}

// TernaryFloat64V2
// @Description: 三元运算符
// @param a
// @param b
// @param c
// @return float64
func TernaryFloat64V2(a bool, b, c float64) float64 {
	if a {
		return b
	}

	return c
}

// TernaryString
// @Description: 字符串三元运算
// @param a
// @param str1
// @param str2
// @return string
func TernaryString(str1, str2 string) string {
	if len(str1) > 0 {
		return str1
	}

	return str2
}

func TernaryStringV2(a bool, str ...string) string {
	if len(str) == 0 {
		return ""
	}
	for i, s := range str {
		if i == 0 && a {
			return s
		}
		if len(s) > 0 {
			return s
		}
	}

	return ""
}

func TernaryInt32(b, c int32) int32 {
	if b > 0 {
		return b
	}

	return c
}

func TernaryInt64(b, c int64) int64 {
	if b > 0 {
		return b
	}

	return c
}

func TernaryAny(a bool, b, c any) any {
	if a {
		return b
	}

	return c
}

func Producer[T any](f func() T) T {
	return f()
}

func TrimNil[T comparable](tt ...T) []T {
	return lo.WithoutEmpty[T](tt)
}

func WhenNotDefault[T comparable, R any](t T, f func(t T) R) R {
	var t2 T
	if t2 != t {
		return f(t)
	}
	var r R
	return r
}

func WhenNotDefaultSub[T comparable](t T, f func(t T)) {
	var t2 T
	if t2 != t {
		f(t)
	}
}

func WhenNotNil[T any, R any](t T, f func(t T) R) R {
	if !InterfaceIsNil(t) {
		return f(t)
	}
	var r R
	return r
}

func WhenNotNilSub[T any](t T, f func(t T)) {
	if !InterfaceIsNil(t) {
		f(t)
	}
}

func WhenArrNotNil[T any, R any](t []T, index int, f func(t T) R) R {
	if index < len(t) {
		return WhenNotNil(t[index], f)
	}
	var r R
	return r
}

func When[T any](b bool, f func() T) T {
	if b {
		return f()
	}
	var r T
	return r
}

func WhenElse[T any](b bool, f func() T, el func() T) T {
	if b {
		return f()
	}
	return el()
}

func WhenElseFunc[T any](b bool, f T, el func() T) T {
	if b {
		return f
	}
	return el()
}

func WhenElseValue[T any](b bool, f, el T) T {
	if b {
		return f
	}
	return el
}

func WhenValues[T comparable](vs ...T) T {
	var empty T
	for _, v := range vs {
		if v != empty {
			return v
		}
	}
	return empty
}
