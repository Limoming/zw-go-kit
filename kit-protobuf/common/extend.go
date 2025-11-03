package common

import (
	"context"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
	"golang.org/x/text/language"
	"strings"
)

func FromContextLang(ctx context.Context) language.Tag {
	lang := ctx.Value(xconstant.LangKey{})
	if lang != nil {
		return lang.(language.Tag)
	}
	return xmeta.Lang(ctx)
}

func (x *I18NResource) getText(lang language.Tag) *string {
	switch lang {
	case language.SimplifiedChinese, language.Chinese:
		return &x.Zh
	case language.English:
		return &x.En
	default:
		return nil
	}
}

func (x *I18NResource) GetText(lang language.Tag) string {
	text := x.getText(lang)
	if text == nil {
		return x.Zh
	}
	return *text
}
func (x *I18NResource) GetTextWithContext(ctx context.Context) string {
	return x.GetText(FromContextLang(ctx))
}

func (x *I18NResource) GetTextAuto(lang language.Tag) string {
	return x.GetTextAutoDefLang(lang, xconstant.DefaultLang())

}
func (x *I18NResource) GetTextAutoWithContext(ctx context.Context) string {
	return x.GetTextAuto(FromContextLang(ctx))
}
func (x *I18NResource) GetTextAutoDef(lang language.Tag, def string) string {
	text := x.getText(lang)

	if text == nil {
		return def
	}
	rText := *text
	if len(rText) == 0 {
		return def
	}
	return rText
}
func (x *I18NResource) GetTextAutoDefWithContext(ctx context.Context, def string) string {
	return x.GetTextAutoDef(FromContextLang(ctx), def)
}
func (x *I18NResource) GetTextAutoDefLang(lang language.Tag, defLang language.Tag) string {
	text := x.GetTextAutoDef(lang, "")
	if len(text) == 0 {
		text = x.GetTextAutoDef(defLang, "")
	}
	if len(text) == 0 {
		text = x.En
	}
	return text
}
func (x *I18NResource) GetTextAutoDefLangWithContext(ctx context.Context, defLang language.Tag) string {
	return x.GetTextAutoDefLang(FromContextLang(ctx), defLang)
}

func ToPb(l *xconstant.Language) *Language {
	return &Language{
		Key:  l.Key,
		Text: l.Text,
	}
}

func ToLanguages(tags []language.Tag) []*Language {
	if len(tags) == 0 {
		return []*Language{}
	}

	languages := make([]*Language, 0, len(tags))
	for _, tag := range tags {
		if l, ok := xconstant.LanguageMapping[tag]; ok {
			languages = append(languages, ToPb(l))
		}
	}
	return languages
}
func ToLanguagesWithStr(langStr string) []*Language {
	langArr := strings.Split(langStr, ",")
	tags := make([]language.Tag, len(langArr))
	for _, l := range langArr {
		tag, err := language.Parse(l)
		if err != nil {
			continue
		}
		tags = append(tags, tag)
	}

	return ToLanguages(tags)
}
