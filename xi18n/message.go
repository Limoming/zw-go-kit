package xi18n

import (
	"context"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

func MsgResource(msgID string) *I18nResource {
	if msgID == "" {
		return &I18nResource{}
	}
	return MsgResourceWithValue(msgID, map[string]interface{}{})
}

func MsgResourceWithValue(msgID string, value map[string]interface{}) *I18nResource {
	ret := &I18nResource{}
	ret.SubChange(func(tag language.Tag, old string) string {
		templateData := make(map[string]interface{}, len(value))
		for k, v := range value {
			if ir, ok := v.(*I18nResource); ok {
				templateData[k] = ir.GetTextAuto(tag)
				continue
			}
			templateData[k] = v
		}
		return MsgLangWithValue(tag, msgID, templateData)
	})
	return ret
}
func Msg(ctx context.Context, msgID string) string {
	if msgID == "" {
		return ""
	}
	return MsgWithValue(ctx, msgID, map[string]interface{}{})
}
func MsgWithValue(ctx context.Context, msgID string, value map[string]interface{}) string {
	rst, err := FromContextLocalizer(ctx).Localize(&i18n.LocalizeConfig{
		MessageID:    msgID,
		TemplateData: value,
	})
	if err != nil {
		xlog.Log().Debugf(ctx, "i18n key %s err %s", msgID, xerror.ErrorStackMsg("", err, ""))
		return msgID
	}
	return rst
}

func MsgLang(lang language.Tag, msgID string) string {
	return MsgLangWithValue(lang, msgID, map[string]interface{}{})
}
func MsgLangWithValue(lang language.Tag, msgID string, value map[string]interface{}) string {

	if msgID == "" {
		return ""
	}
	rst, err := i18n.NewLocalizer(bundle, lang.String()).Localize(&i18n.LocalizeConfig{
		MessageID:    msgID,
		TemplateData: value,
	})
	if err != nil {
		xlog.Log().Debugf(context.Background(), "i18n lang %s key %s err %s", lang, msgID, xerror.ErrorStackMsg("", err, ""))
		return msgID
	}
	return rst
}
