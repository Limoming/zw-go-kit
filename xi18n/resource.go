package xi18n

import (
	"context"
	"encoding/json"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/infinitas-plus/zw-go-kit/kit-protobuf/common"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xutil/xjson"
	"golang.org/x/text/language"
)

func ToPb(r *I18nResource) *common.I18NResource {
	if r == nil {
		return &common.I18NResource{}
	}
	return &common.I18NResource{
		Zh: r.ZH,
		En: r.EN,
	}
}
func ToI18n(r *common.I18NResource) *I18nResource {
	if r == nil {
		return &I18nResource{}
	}
	return &I18nResource{
		ZH: r.Zh,
		EN: r.En,
	}
}

func JsonToPb(jsonStr string) *common.I18NResource {
	if len(jsonStr) == 0 {
		return &common.I18NResource{}
	}
	i18nResourceDef := ToI18nResourceDef(jsonStr)

	return ToPb(i18nResourceDef)
}

// I18nResource 国际化资源
type I18nResource struct {
	ZH string `json:"zh"`
	EN string `json:"en"`
}

func NewI18nResource(en string, zh string) *I18nResource {
	return &I18nResource{
		EN: en,
		ZH: zh,
	}
}

func NewI18nResourceAuto(en string, zh string) *I18nResource {
	if len(zh) == 0 {
		zh = en
	}
	return &I18nResource{
		EN: en,
		ZH: zh,
	}
}

func NewI18nSourceByTags(f func(tag language.Tag) string) *I18nResource {
	ret := &I18nResource{}
	ret.SubChange(func(tag language.Tag, old string) string {
		return f(tag)
	})

	return ret

}

func ToI18nResource(jsonStr string) (*I18nResource, error) {
	var i I18nResource
	err := json.Unmarshal([]byte(jsonStr), &i)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func ToI18nResourceDef(jsonStr string) *I18nResource {
	var i I18nResource
	err := json.Unmarshal([]byte(jsonStr), &i)
	if err != nil {
		return &I18nResource{}
	}
	return &i
}
func (i *I18nResource) SubChange(subChange func(tag language.Tag, old string) string) {
	i.ZH = subChange(language.SimplifiedChinese, i.ZH)
	i.EN = subChange(language.English, i.EN)
}
func (i *I18nResource) SubChangeE(subChange func(tag language.Tag, old string) (string, error)) error {
	newZh, err := subChange(language.SimplifiedChinese, i.ZH)
	if err != nil {
		return err
	}
	i.ZH = newZh
	newEn, err := subChange(language.English, i.EN)
	if err != nil {
		return err
	}
	i.EN = newEn
	return nil
}
func (i *I18nResource) Json() ([]byte, error) {
	return json.Marshal(i)
}

func (i *I18nResource) JsonStr() (string, error) {
	str, err := xjson.ToStringNoEscapeHtml(i)
	if err != nil {
		return "", nil
	}
	return str, nil
}

func (i *I18nResource) JsonStrDef() string {
	str, err := xjson.ToStringNoEscapeHtml(i)
	if err != nil {
		return "{}"
	}
	return str
}

func (i *I18nResource) getText(lang language.Tag) *string {
	switch lang {
	case language.SimplifiedChinese, language.Chinese:
		return &i.ZH
	case language.English:
		return &i.EN
	default:
		return nil
	}
}

func (i *I18nResource) GetText(lang language.Tag) string {
	text := i.getText(lang)
	if text == nil || len(*text) == 0 {
		if len(i.EN) > 0 {
			return i.EN
		}
		if len(i.ZH) > 0 {
			return i.ZH
		}
		return ""
	}
	return *text
}
func (i *I18nResource) GetOriginalText(lang language.Tag) string {
	text := i.getText(lang)

	return *text
}
func (i *I18nResource) GetTextWithContext(ctx context.Context) string {
	return i.GetText(FromContextLang(ctx))
}

func (i *I18nResource) GetOriginalTextWithContext(ctx context.Context) string {
	return i.GetOriginalText(FromContextLang(ctx))
}

func (i *I18nResource) GetTextAuto(lang language.Tag) string {
	return i.GetTextAutoDefLang(lang, xconstant.DefaultLang())

}
func (i *I18nResource) GetTextAutoWithContext(ctx context.Context) string {
	return i.GetTextAuto(FromContextLang(ctx))
}
func (i *I18nResource) GetTextAutoDef(lang language.Tag, def string) string {
	text := i.getText(lang)

	if text == nil || len(*text) == 0 {
		return def
	}
	rText := *text
	if len(rText) == 0 {
		return def
	}
	return rText
}
func (i *I18nResource) GetTextAutoDefWithContext(ctx context.Context, def string) string {
	return i.GetTextAutoDef(FromContextLang(ctx), def)
}
func (i *I18nResource) GetTextAutoDefLang(lang language.Tag, defLang language.Tag) string {
	text := i.GetTextAutoDef(lang, "")
	if len(text) == 0 {
		text = i.GetTextAutoDef(defLang, "")
	}
	if len(text) == 0 {
		text = i.EN
	}
	if len(text) == 0 {
		text = i.ZH
	}
	return text
}
func (i *I18nResource) GetTextAutoDefLangWithContext(ctx context.Context, defLang language.Tag) string {
	return i.GetTextAutoDefLang(FromContextLang(ctx), defLang)
}
func (i *I18nResource) ValidateLang(lang language.Tag, minLen int, maxLen int, message string) error {
	textLen := len(i.GetTextAutoDef(lang, ""))
	if textLen >= minLen && textLen <= maxLen {
		return nil
	}
	return errors.BadRequest("VALIDATOR", message)
}

func (i *I18nResource) Validate(v *ResourceValidate) error {
	for _, validate := range v.validates {
		err := i.ValidateLang(validate.lang, validate.minLen, validate.maxLen, validate.message)
		if err != nil {
			return err
		}
	}
	return nil
}

// GetI18NTextWithJsonLangStr 已知语言和国际化字符串的情况下, 直接返回对应的语言内容
func GetI18NTextWithJsonLangStr(lang language.Tag, jsonStr string) (string, error) {
	res, err := ToI18nResource(jsonStr)
	if err != nil {
		return "", err
	}
	return res.GetText(lang), nil
}

// GetI18NTextWithJsonLangStrErrorEmpty 已知语言和国际化字符串的情况下, 直接返回对应的语言内容
func GetI18NTextWithJsonLangStrErrorEmpty(lang language.Tag, jsonStr string) string {
	res, err := ToI18nResource(jsonStr)
	if err != nil {
		return ""
	}
	return res.GetText(lang)
}

// GetI18NTextWithJson 已知语言和国际化字符串的情况下, 直接返回对应的语言内容
func GetI18NTextWithJson(ctx context.Context, jsonStr string) (string, error) {
	return GetI18NTextWithJsonLangStr(FromContextLang(ctx), jsonStr)
}

// GetI18NTextWithJsonErrorEmpty 已知语言和国际化字符串的情况下, 直接返回对应的语言内容
func GetI18NTextWithJsonErrorEmpty(ctx context.Context, jsonStr string) string {
	text, err := GetI18NTextWithJson(ctx, jsonStr)
	if err != nil {
		return ""
	}
	return text
}

type resourceValidateInfo struct {
	lang    language.Tag
	minLen  int
	maxLen  int
	message string
}

type ResourceValidate struct {
	validates []*resourceValidateInfo
}

func NewResourceValidate() *ResourceValidate {
	v := &ResourceValidate{
		validates: make([]*resourceValidateInfo, 0, 10),
	}
	return v
}
func NewResourceValidateAll(cityLangList []string, minLen int, maxLen int, message string) *ResourceValidate {
	v := &ResourceValidate{
		validates: make([]*resourceValidateInfo, 0, 10),
	}
	for _, l := range cityLangList {
		v.Add(xconstant.LangKeyMapping[l], minLen, maxLen, message)
	}
	return v
}

func (v *ResourceValidate) Add(lang language.Tag, minLen int, maxLen int, message string) *ResourceValidate {
	v.validates = append(v.validates, &resourceValidateInfo{
		lang:    lang,
		minLen:  minLen,
		maxLen:  maxLen,
		message: message,
	})
	return v
}
