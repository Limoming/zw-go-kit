package xi18n

import (
	"context"
	"encoding/json"
	"github.com/infinitas-plus/zw-go-kit/kit-protobuf/common"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"golang.org/x/text/language"
)

func ToPbBool(r *I18nResourceBool) *common.I18NResourceBool {
	if r == nil {
		return &common.I18NResourceBool{}
	}
	return &common.I18NResourceBool{
		Zh: r.ZH,
		En: r.EN,
	}
}
func ToI18nBool(r *common.I18NResourceBool) *I18nResourceBool {
	if r == nil {
		return &I18nResourceBool{}
	}
	return &I18nResourceBool{
		ZH: r.Zh,
		EN: r.En,
	}
}

func JsonToPbBool(jsonStr string) *common.I18NResourceBool {
	if len(jsonStr) == 0 {
		return &common.I18NResourceBool{}
	}
	i18nResourceDef := ToI18nResourceBoolDef(jsonStr)

	return ToPbBool(i18nResourceDef)
}

// I18nResourceBool 国际化资源
type I18nResourceBool struct {
	ZH bool `json:"zh"`
	EN bool `json:"en"`
}

func NewI18nResourceBool(en bool, zh bool) *I18nResourceBool {
	return &I18nResourceBool{
		EN: en,
		ZH: zh,
	}
}

func NewI18nResourceAutoBool(en bool, zh bool) *I18nResourceBool {
	if !zh {
		zh = en
	}
	return &I18nResourceBool{
		EN: en,
		ZH: zh,
	}
}

func ToI18nResourceBool(jsonStr string) (*I18nResourceBool, error) {
	var i I18nResourceBool
	err := json.Unmarshal([]byte(jsonStr), &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func ToI18nResourceBoolDef(jsonStr string) *I18nResourceBool {
	var i I18nResourceBool
	err := json.Unmarshal([]byte(jsonStr), &i)
	if err != nil {
		return &I18nResourceBool{}
	}
	return &i
}

func (i *I18nResourceBool) Json() ([]byte, error) {
	return json.Marshal(i)
}

func (i *I18nResourceBool) JsonStr() (string, error) {
	bytes, err := i.Json()
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func (i *I18nResourceBool) JsonStrDef() string {
	bytes, err := i.Json()
	if err != nil {
		return "{}"
	}
	return string(bytes)
}

func (i *I18nResourceBool) getText(lang language.Tag) *bool {
	switch lang {
	case language.SimplifiedChinese, language.Chinese:
		return &i.ZH
	case language.English:
		return &i.EN
	default:
		return nil
	}
}

func (i *I18nResourceBool) GetText(lang language.Tag) bool {
	text := i.getText(lang)
	if text == nil {
		return i.EN
	}
	return *text
}
func (i *I18nResourceBool) GetTextWithContext(ctx context.Context) bool {
	return i.GetText(FromContextLang(ctx))
}

func (i *I18nResourceBool) GetTextAuto(lang language.Tag) bool {
	return i.GetTextAutoDefLang(lang, xconstant.DefaultLang())

}
func (i *I18nResourceBool) GetTextAutoWithContext(ctx context.Context) bool {
	return i.GetTextAuto(FromContextLang(ctx))
}
func (i *I18nResourceBool) GetTextAutoDef(lang language.Tag, def bool) bool {
	text := i.getText(lang)

	if text == nil {
		return def
	}
	rText := *text
	if !rText {
		return def
	}
	return rText
}
func (i *I18nResourceBool) GetTextAutoDefWithContext(ctx context.Context, def bool) bool {
	return i.GetTextAutoDef(FromContextLang(ctx), def)
}
func (i *I18nResourceBool) GetTextAutoDefLang(lang language.Tag, defLang language.Tag) bool {
	text := i.GetTextAutoDef(lang, false)
	if !text {
		text = i.GetTextAutoDef(defLang, false)
	}
	if !text {
		text = i.EN
	}
	return text
}
func (i *I18nResourceBool) GetTextAutoDefLangWithContext(ctx context.Context, defLang language.Tag) bool {
	return i.GetTextAutoDefLang(FromContextLang(ctx), defLang)
}
