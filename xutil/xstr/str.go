package xstr

import (
	splitter "github.com/infinitas-plus/grapheme-splitter"
	"strings"
)

func SetNilStringToEmptyStr(nilStr *string) string {
	if nilStr == nil {
		return ""
	}

	return *nilStr
}

// SubStrRange 字符串截取
func SubStrRange(s string, length int) string {
	var n, i int
	for i = range s {
		if n == length {
			break
		}

		n++
	}

	return s[:i]
}

// TrimSpaceAfterSplit 字符串 split 后去掉空格
// s2:="abc," => [abc, ] => [abc]
// s2:="abc," => [abc, ] => [abc]
// s := "abc,, ,d, " =>[abc, , , d, ,] => [abc, d]
func TrimSpaceAfterSplit(s string, sep string) []string {
	l := strings.Split(s, sep)
	lst := make([]string, 0, len(l))
	for _, str := range l {
		s2 := strings.TrimSpace(str)
		if s2 == "" || len(s2) == 0 {
			continue
		}
		lst = append(lst, strings.TrimSpace(str))
	}
	return lst
}

func insertSeparatorWithSize(str string, groupSize int, separator string, result string) string {
	if len(str) == 0 {
		return ""
	}
	for i, char := range str {
		result += string(char)
		if (i+1)%groupSize == 0 && i != len(str)-1 {
			result += separator
		}
	}
	return result
}

func InsertSeparator(str string, groupSize int, separator string) string {
	var result string
	return insertSeparatorWithSize(str, groupSize, separator, result)
}

func InsertSpaces(str string, groupSize int) string {
	var result string
	return insertSeparatorWithSize(str, groupSize, " ", result)
}

func InsertFourSpaces(str string) string {
	var result string
	return insertSeparatorWithSize(str, 4, " ", result)
}

func InsertDash(str string, groupSize int) string {
	var result string
	return insertSeparatorWithSize(str, groupSize, "-", result)
}

func InsertFourDash(str string) string {
	var result string
	return insertSeparatorWithSize(str, 4, "-", result)
}
func InsertFourDashFixed(str string, fixed int) string {
	return InsertDashFixed(str, 4, fixed)
}
func InsertDashFixed(str string, groupSize int, fixed int) string {
	if len(str) <= fixed {
		return str
	}
	if fixed <= 0 {
		return InsertDash(str, groupSize)
	}
	separator := "-"
	var result string
	return str[:fixed] + separator + insertSeparatorWithSize(str[fixed:], groupSize, separator, result)
}

// Split breaks the given string into an array of grapheme cluster strings
func Split(reqStr string) (res []string) {
	return splitter.Split(reqStr)
	// if len(reqStr) == 0 {
	// 	return
	// }
	// strArr := xemoji.EmojiSplit(reqStr, -1)
	// for idx, str := range strArr {
	// 	_ = idx
	// 	if str[1] == xemoji.EmojiSplitTypeEmoji {
	// 		res = append(res, str[0])
	// 		continue
	// 	}
	// 	ss := str[0]
	// 	if len(ss) > 0 {
	// 		res = append(res, splitter.Split(ss)...)
	// 	}
	// }
	// return
}

func SubStrByMaxLen(str string, maxLen int) string {
	if str == "" {
		return str
	}
	strLists := Split(str)
	if len(strLists) <= maxLen {
		return str
	}
	return strings.Join(strLists[:maxLen], "")
}
