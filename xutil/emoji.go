package xutil

import (
	emoji "github.com/Andrew-M-C/go.emoji"

	"github.com/Andrew-M-C/go.emoji/official"
	emoji2 "github.com/enescakir/emoji"
)

// https://unicode.org/Public/emoji/13.1/emoji-test.txt
func init() {
	official.AllSequences.AddSequence([]rune("🌶"), "🌶")
	for _, i2 := range emoji2.Map() {
		official.AllSequences.AddSequence([]rune(i2), i2)
	}
}

func FilterEmoji(text string) string {
	return ReplaceAllEmojiFunc(text, func(emoji string) string {
		return ""
	})
}
func ReplaceAllEmojiFunc(s string, f func(emoji string) string) string {
	return emoji.ReplaceAllEmojiFunc(s, f)
}
