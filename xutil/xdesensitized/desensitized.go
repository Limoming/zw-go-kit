package xdesensitized

import (
	"fmt"
	"strings"
)

// Hide 信息脱敏
// @params str 脱敏字符串
// @params startInclude 开始长度(包含)
// @params endExclude 截止位置(不含)
// @params customerRepeatLen *重复次数
func Hide(str string, startInclude, endExclude int, customerRepeatLen int) string {
	sByte := []rune(str)
	strLen := len(sByte)
	if startInclude < 0 {
		startInclude = -startInclude
	}
	if endExclude < 0 {
		endExclude = -endExclude
	}
	if startInclude > strLen {
		startInclude = strLen
	}
	if endExclude > strLen {
		endExclude = strLen
	}
	if startInclude > endExclude {
		startInclude = endExclude
		endExclude = startInclude
	}
	startStr := string(sByte[:startInclude])
	endStr := string(sByte[endExclude:])
	repeatLen := 0
	if customerRepeatLen > 0 {
		repeatLen = customerRepeatLen
	} else {
		repeatLen = endExclude - startInclude
		if repeatLen <= 0 {
			repeatLen = 3
		}
	}

	return fmt.Sprintf("%s%s%s", startStr, strings.Repeat("*", repeatLen), endStr)
}

// MobilePhone 手机号脱敏
// @params mobile 手机号
func MobilePhone(mobile string) string {
	startInclude := 3
	endExclude := len(mobile) - 3

	return Hide(mobile, startInclude, endExclude, 0)
}
func CustomerName(customerNickName string) string {
	length := len([]rune(customerNickName))
	if length <= 3 {
		return Hide(customerNickName, 1, length, 0)
	}
	if length <= 5 {
		return Hide(customerNickName, 2, length, 0)
	}

	customerNameSplit := strings.Split(strings.TrimSpace(customerNickName), " ")
	if len(customerNameSplit) == 1 {
		if length <= 7 {
			return Hide(customerNickName, 2, length-2, 0)
		}
		return Hide(customerNickName, 3, length-3, 4)
	}

	if len(customerNameSplit) == 2 {
		return customerNameSplit[0] + " ****"
	}

	return customerNameSplit[0] + " **** " + customerNameSplit[len(customerNameSplit)-1]
}

// Email 邮箱脱敏
// @params email 邮箱地址
// @params customerRepeatLen *重复次数
func Email(email string, customerRepeatLen int) string {
	lastIndex := strings.LastIndex(email, "@")
	if lastIndex <= 0 {
		return email
	}
	return Hide(email, 1, lastIndex, customerRepeatLen)
}

// Address 地址脱敏
// @params address 地址
// @params sensitiveSize 脱敏信息长度
func Address(address string, sensitiveSize int) string {
	if len(address) == 0 {
		return ""
	}
	length := len([]rune(address))

	return Hide(address, length-sensitiveSize, length, 0)
}

// IdCardNum 身份证脱敏
// @params idCardNum 身份证
// @params front 保留：前面的front位数；从1开始
// @params end 保留：后面的end位数；从1开始
func IdCardNum(idCardNum string, front, end int) string {
	idCardNumLen := len(idCardNum)
	if idCardNumLen == 0 {
		return ""
	}
	if (front + end) > idCardNumLen {
		return ""
	}
	if front < 0 || end < 0 {
		return ""
	}

	return Hide(idCardNum, front, idCardNumLen-end, 0)
}
