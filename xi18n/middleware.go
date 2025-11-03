package xi18n

import (
	"context"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

type localizerKey struct{}

func selectLanguage(acceptLanguages []language.Tag) *language.Tag {
	for _, acceptLanguage := range acceptLanguages {
		for _, l := range xconstant.LangList() {
			if acceptLanguage == l {
				return &l
			}
		}
	}
	return nil
}
func Middleware() func(handler middleware.Handler) middleware.Handler {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			hasLocalizerLanguageTag := false
			var localizerLanguageTag language.Tag

			langOriginal, lang := xmeta.LangOriginal(ctx)
			if len(langOriginal) > 0 {
				hasLocalizerLanguageTag = true
				localizerLanguageTag = lang
			} else {
				if tr, ok := transport.FromServerContext(ctx); ok {
					acceptLanguageStr := tr.RequestHeader().Get("accept-language")
					if len(acceptLanguageStr) > 0 {
						acceptLanguages, _, err := language.ParseAcceptLanguage(acceptLanguageStr)
						if err == nil {
							l := selectLanguage(acceptLanguages)
							if l != nil {
								localizerLanguageTag = *l
								lang = *l
							}
						}
					}
				}
			}

			if !hasLocalizerLanguageTag {
				localizerLanguageTag = xconstant.DefaultLang()
				lang = xconstant.DefaultLang()
			}
			localizer := i18n.NewLocalizer(bundle, localizerLanguageTag.String())
			ctx = context.WithValue(ctx, xconstant.LangKey{}, lang)
			ctx = context.WithValue(ctx, localizerKey{}, localizer)
			return handler(ctx, req)
		}
	}
}

func FromContextLang(ctx context.Context) language.Tag {
	lang := ctx.Value(xconstant.LangKey{})
	if lang != nil {
		return lang.(language.Tag)
	}
	return xmeta.Lang(ctx)
}
func FromContextLocalizer(ctx context.Context) *i18n.Localizer {
	if localizer := ctx.Value(localizerKey{}); localizer != nil {
		if ret, ok := localizer.(*i18n.Localizer); ok {
			return ret
		}
	}
	return i18n.NewLocalizer(bundle, xconstant.DefaultLang().String())
}
