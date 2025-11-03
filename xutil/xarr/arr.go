package xarr

import (
	"encoding/json"
	"github.com/duke-git/lancet/v2/convertor"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
)

// StrArrLengthCompletion
// @Description: 字符串数组长度补全
// @param arr 原数组
// @param length 指定长度
// @return []string 返回补全的数组
func StrArrLengthCompletion(arr []string, length int, completionStr string) []string {
	arrLen := len(arr)
	if arrLen >= length {
		return arr
	}

	newArr := make([]string, length)
	for i := 0; i < length; i++ {
		if i < arrLen {
			newArr[i] = arr[i]
			continue
		}
		newArr[i] = completionStr
	}

	return newArr
}

func JsonToStrOneArrayDef(strJson string) []string {
	if len(strJson) == 0 || strJson == "null" || strJson == xconstant.EmptyJsonArray {
		return nil
	}

	var arr []string
	_ = json.Unmarshal([]byte(strJson), &arr)

	return arr
}

func OneArrayToStr(arr []string) string {
	if len(arr) == 0 {
		arr = []string{}
	}

	return convertor.ToString(arr)
}
