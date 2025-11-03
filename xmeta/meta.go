package xmeta

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/internal/xstore"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xheader"
	"golang.org/x/text/language"
)

const metaCacheKey = "metaCache"

func meta(ctx context.Context) xheader.MetaExtension {
	// cache first
	cachedMeta := xstore.Load(ctx, metaCacheKey)
	if cachedMeta != nil {
		return cachedMeta.(xheader.MetaExtension)
	}
	metaData := metaFromHeader(ctx)
	xstore.Store(ctx, metaCacheKey, metaData)
	return metaData
}

func Meta(ctx context.Context) xheader.MetaExtension {
	return meta(ctx)
}

func metaFromHeader(ctx context.Context) xheader.MetaExtension {
	// read original txt
	d := xheader.Meta(ctx)
	if len(d) == 0 {
		return map[xheader.MetaKey]string{}
	}

	var m xheader.MetaExtension
	err := json.Unmarshal([]byte(d), &m)
	if err != nil {
		return nil
	}
	m["ip"] = xheader.Ip(ctx)
	return m
}

func DeviceId(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.DeviceId)
}

func DeviceType(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.DeviceType)
}

func DeviceModel(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.DeviceModel)
}

func DeviceOsVersion(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.DeviceOsVersion)
}
func DeviceLat(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.DeviceLat)
}

func DeviceLng(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.DeviceLng)
}

func DeviceLocation(ctx context.Context) string {
	lat := DeviceLat(ctx)
	if len(lat) == 0 {
		return ""
	}
	lng := DeviceLng(ctx)
	if len(lng) == 0 {
		return ""
	}
	return fmt.Sprintf("%s,%s", lat, lng)
}

func Lat(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.Lat)
}

func Lng(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.Lng)
}

func Location(ctx context.Context) string {
	lat := Lat(ctx)
	if len(lat) == 0 {
		return ""
	}
	lng := Lng(ctx)
	if len(lng) == 0 {
		return ""
	}
	return fmt.Sprintf("%s,%s", lat, lng)
}

func Timezone(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.TimeZone)
}

func Language(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}

	return m.Get(xheader.Language)
}

func Lang(ctx context.Context) language.Tag {
	langStr := Language(ctx)
	if len(langStr) == 0 {
		return xconstant.DefaultLang()
	}
	for _, lang := range xconstant.LangList() {
		if lang.String() == langStr {
			return lang
		}
	}
	if langStr == language.Chinese.String() {
		return language.SimplifiedChinese
	}

	return xconstant.DefaultLang()
}

func LangOriginal(ctx context.Context) (string, language.Tag) {
	langStr := Language(ctx)
	if len(langStr) == 0 {
		return "", xconstant.DefaultLang()
	}
	for _, lang := range xconstant.LangList() {
		if lang.String() == langStr {
			return langStr, lang
		}
	}
	return langStr, xconstant.DefaultLang()
}

func CityId(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.City)
}

func CityIdOrDefault(ctx context.Context) string {
	cityId := CityId(ctx)
	if len(cityId) > 0 {
		return cityId
	}
	return xconstant.DefaultCityId
}

func CountryId(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.Country)
}

func CountryIdOrDefault(ctx context.Context) string {
	countryId := CountryId(ctx)
	if len(countryId) > 0 {
		return countryId
	}
	return xconstant.DefaultCountryId
}

func AppVersion(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.AppVersion)
}

func AppName(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.AppName)
}

func AppType(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.AppType)
}

func AppTypeMetaRaw(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.AppTypeMeta)
}

type AppTypeMeta struct {
	AppType string
	From    string
	Path    string
	Extras  string
}

func AppTypeMetaInfo(ctx context.Context) AppTypeMeta {
	raw := AppTypeMetaRaw(ctx)
	var typeMeta AppTypeMeta
	err := json.Unmarshal([]byte(raw), &typeMeta)
	if err != nil {
		return AppTypeMeta{}
	}
	return typeMeta
}

func AppMarket(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.AppMarket)
}

func PushToken(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.PushToken)
}

func LaunchId(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.LaunchId)
}

func Other(ctx context.Context, k string) string {
	return OtherWithMetaKey(ctx, xheader.MetaKey(k))
}

func OtherWithMetaKey(ctx context.Context, k xheader.MetaKey) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(k)
}

func IsIos(ctx context.Context) bool {
	return DeviceType(ctx) == xconstant.IOS
}

func IsAndroid(ctx context.Context) bool {
	return DeviceType(ctx) == xconstant.ANDROID
}

func MobileServiceType(ctx context.Context) string {
	if IsIos(ctx) {
		return xconstant.APNS
	} else if IsAndroid(ctx) {
		return AppMarket(ctx)
	} else {
		return xconstant.UNKNOWN
	}
}

func AppId(ctx context.Context) string {
	m := meta(ctx)
	if m == nil {
		return ""
	}
	return m.Get(xheader.AppId)
}
