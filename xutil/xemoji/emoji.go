package xemoji

import "strings"

const (
	EmojiSplitTypeEmoji = "emoji"
)

func FilterEmoji(text string) string {
	return ReplaceAllEmojiFunc(text, func(emoji string) string {
		return ""
	})
}
func ReplaceAllEmojiFunc(s string, f func(emoji string) string) string {
	allEmoji := EmojiRe.FindAllString(s, -1)
	if len(allEmoji) == 0 {
		return s
	}
	for _, em := range allEmoji {
		s = strings.ReplaceAll(s, em, f(em))
	}
	return s
}

func EmojiSplit(s string, n int) [][]string {
	if n == 0 {
		return [][]string{{s, ""}}
	}

	matches := EmojiRe.FindAllStringIndex(s, n)
	strList := make([][]string, 0, len(matches))

	beg := 0
	end := 0
	for _, match := range matches {
		if n > 0 && len(strList) >= n-1 {
			break
		}

		end = match[0]
		if match[1] != 0 {
			xxStr := s[beg:end]
			if len(xxStr) > 0 {
				strList = append(strList, []string{xxStr, ""})
			}
			strList = append(strList, []string{s[match[0]:match[1]], EmojiSplitTypeEmoji})
		}
		beg = match[1]
	}

	if end != len(s) {
		strList = append(strList, []string{s[beg:], ""})
	}

	return strList
}
