package xemoji

import (
	"fmt"
	"testing"
)

func TestFilterEmoji(t *testing.T) {
	// fmt.Println(FilterEmoji("ice\U0001F9CA"))
	fmt.Println(FilterEmoji("辣🌶"))
}

func TestEmojiRe(t *testing.T) {
	for _, s := range EmojiList {
		xx := EmojiRe.FindString(s)
		if xx != s {
			fmt.Println(s)
			break
		}
	}
}
