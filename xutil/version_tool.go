package xutil

import (
	"context"
	"github.com/hashicorp/go-version"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
	"strings"
)

type VersionCompare struct {
	CompareSymbol string `json:"compareSymbol,omitempty"` // 版本号符号
	Version       string `json:"version,omitempty"`       // 版本号
}

func IsApp(ctx context.Context) bool {
	return xmeta.AppType(ctx) == xconstant.APP
}

func IsH5(ctx context.Context) bool {
	return strings.HasSuffix(xmeta.AppType(ctx), "H5") || strings.HasSuffix(xmeta.AppType(ctx), "Web")
}

func IsMini(ctx context.Context) bool {
	return strings.HasSuffix(xmeta.AppType(ctx), "Mini")
}

func IsAndroid(ctx context.Context) bool {
	return xmeta.DeviceType(ctx) == xconstant.ANDROID
}

func IsIos(ctx context.Context) bool {
	return xmeta.DeviceType(ctx) == xconstant.IOS
}

func VersionGt(ctx context.Context, gtVersion string, eq bool) bool {
	if !IsApp(ctx) {
		return true
	}
	return versionGt(ctx, gtVersion, eq)
}

func VersionGtIos(ctx context.Context, gtVersion string, eq bool) bool {
	if !IsApp(ctx) {
		return true
	}
	if !IsIos(ctx) {
		return false
	}
	return versionGt(ctx, gtVersion, eq)
}

func VersionGtAndroid(ctx context.Context, gtVersion string, eq bool) bool {
	if !IsApp(ctx) {
		return true
	}
	if !IsAndroid(ctx) {
		return false
	}
	return versionGt(ctx, gtVersion, eq)
}

func VersionLt(ctx context.Context, ltVersion string, eq bool) bool {
	if !IsApp(ctx) {
		return true
	}
	return versionLt(ctx, ltVersion, eq)
}

func VersionLtIos(ctx context.Context, ltVersion string, eq bool) bool {
	if !IsApp(ctx) {
		return true
	}
	if !IsIos(ctx) {
		return false
	}
	return versionLt(ctx, ltVersion, eq)
}

func VersionLtAndroid(ctx context.Context, ltVersion string, eq bool) bool {
	if !IsApp(ctx) {
		return true
	}
	if !IsAndroid(ctx) {
		return false
	}
	return versionLt(ctx, ltVersion, eq)
}
func versionEq(ctx context.Context, eqVersion string) bool {
	appVersion := xmeta.AppVersion(ctx)
	if len(appVersion) == 0 {
		return false
	}
	vApp, err := version.NewVersion(appVersion)
	if err != nil {
		return false
	}
	aVersion, _ := version.NewVersion(eqVersion)
	return vApp.Equal(aVersion)
}
func versionGt(ctx context.Context, gtVersion string, eq bool) bool {
	appVersion := xmeta.AppVersion(ctx)
	if len(appVersion) == 0 {
		return false
	}
	vApp, err := version.NewVersion(appVersion)
	if err != nil {
		return false
	}
	aVersion, _ := version.NewVersion(gtVersion)
	if eq {
		return vApp.GreaterThanOrEqual(aVersion)
	}
	return vApp.GreaterThan(aVersion)
}

func versionLt(ctx context.Context, gtVersion string, eq bool) bool {
	appVersion := xmeta.AppVersion(ctx)
	if len(appVersion) == 0 {
		return false
	}
	vApp, err := version.NewVersion(appVersion)
	if err != nil {
		return false
	}
	aVersion, _ := version.NewVersion(gtVersion)
	if eq {
		return vApp.LessThanOrEqual(aVersion)
	}
	return vApp.LessThan(aVersion)
}

func ValidCompare(ctx context.Context, iosVersionStore *VersionCompare, androidVersionStore *VersionCompare) bool {
	if iosVersionStore == nil && androidVersionStore == nil {
		return true
	}
	metaIsAndroid := IsAndroid(ctx)
	metaIsIos := IsIos(ctx)
	metaAppVersion := xmeta.AppVersion(ctx)
	if iosVersionStore != nil && metaIsIos {
		return ValidCompareSymbol(iosVersionStore.CompareSymbol, iosVersionStore.Version, metaAppVersion)
	}
	if androidVersionStore != nil && metaIsAndroid {
		return ValidCompareSymbol(androidVersionStore.CompareSymbol, androidVersionStore.Version, metaAppVersion)
	}
	return false
}
func ValidCompareSymbol(compareSymbol string, compareVersion string, appVersion string) bool {
	appVersionObj, err := version.NewVersion(appVersion)
	if err != nil {
		return false
	}
	compareVersionObj, err := version.NewVersion(compareVersion)
	if err != nil {
		return false
	}
	switch compareSymbol {
	case xconstant.SymbolEq:
		return appVersionObj.Equal(compareVersionObj)
	case xconstant.SymbolNeq:
		return !appVersionObj.Equal(compareVersionObj)
	case xconstant.SymbolGt:
		return appVersionObj.GreaterThan(compareVersionObj)
	case xconstant.SymbolGte:
		return appVersionObj.GreaterThanOrEqual(compareVersionObj)
	case xconstant.SymbolLt:
		return appVersionObj.LessThan(compareVersionObj)
	case xconstant.SymbolLte:
		return appVersionObj.LessThanOrEqual(compareVersionObj)
	}
	return false
}
