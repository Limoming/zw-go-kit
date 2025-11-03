package xutil

import (
	"github.com/pemistahl/lingua-go"
)

func DetectLanguage(text string, languages []lingua.Language) string {
	detector := lingua.NewLanguageDetectorBuilder().
		FromLanguages(languages...).
		Build()

	if language, exists := detector.DetectLanguageOf(text); exists {
		return language.String()
	}

	return ""
}
