package xutil

import (
	"context"
	"encoding/base64"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
	"github.com/infinitas-plus/zw-go-kit/xutil/aes_old"
	"github.com/infinitas-plus/zw-go-kit/xutil/xdesensitized"
	"github.com/infinitas-plus/zw-go-kit/xutil/xurl"
	"github.com/nyaruka/phonenumbers"
	"github.com/samber/lo"
	"github.com/spf13/cast"
	"net/url"
	"reflect"
	"strings"
)

var ossFileHost = ""
var resizeUrlTemplate = ""

var ossFileHostMap = map[string]string{
	xenv.LocalConstant:       "http://aws.dev.cq:4566/zw.static.development/",
	xenv.DevelopmentConstant: "http://aws.dev.cq:4566/zw.static.development/",
	xenv.TestingConstant:     "https://d2saw1lbqo0rgb.cloudfront.net/",
	xenv.ProductionConstant:  "https://dgurozy8n0nle.cloudfront.net/",
}

var resizeUrlTemplateMap = map[string]string{
	xenv.LocalConstant:       "http://127.0.0.1:8101/common/private/image/resize?u=",
	xenv.DevelopmentConstant: "http://api.dev.cq/common/private/image/resize?u=",
	xenv.TestingConstant:     "https://api.ricecoming.com/common/private/image/resize?u=",
	xenv.ProductionConstant:  "https://img.2hungry.app/resize?u=",
}

const resizeUrlAesKey = "ndjk1eisjsnsjeuxjsnej1j3nsjdnsjd"
const resizeUrlAesPrefix = "rua_m_"
const resizeUrlAesPrefix2 = "rua_svg_"
const resizeUrlAesPrefix3 = "rua_m2_"
const resizeUrlAesPrefix4 = "rua_svg2_"

var needResize = true

func initOssFileHost() {
	if len(ossFileHost) > 0 {
		return
	}
	resizeUrlTemplate = resizeUrlTemplateMap[xenv.ProductionConstant]
	if h, ok := resizeUrlTemplateMap[xenv.Env()]; ok {
		resizeUrlTemplate = h
	}
	ossFileHost = ossFileHostMap[xenv.ProductionConstant]
	if h, ok := ossFileHostMap[xenv.Env()]; ok {
		ossFileHost = h
	}
}

// OssFilePath 文件拼接绝对路径
func ossFilePath(_ context.Context, fileUrl string, host string) string {
	if strings.HasPrefix(fileUrl, "http") {
		return fileUrl
	}
	return host + strings.TrimLeft(fileUrl, "/")
}

func ossImagePath(ctx context.Context, fileUrl string, host string, resize bool) string {
	fullPath := fileUrl
	if !strings.HasPrefix(fileUrl, "http") {
		fullPath = host + strings.TrimLeft(fileUrl, "/")
	}

	if needResize && resize {
		return ResizeUrlEncrypt(ctx, fullPath)
	}

	if IsApp(ctx) && IsAndroid(ctx) && strings.Contains(fullPath, "svg") {
		if strings.HasSuffix(fullPath, ".svg") {
			return fullPath
		}
		if strings.Contains(fullPath, ".svg?") {
			return fullPath
		}
		return ""
	}
	return fullPath
}

func OssFileHost() string {
	if len(ossFileHost) == 0 {
		initOssFileHost()
	}
	return ossFileHost
}

func OssImagePath(ctx context.Context, fileUrl string, resize ...bool) string {
	if len(fileUrl) == 0 {
		return fileUrl
	}
	if len(ossFileHost) == 0 {
		initOssFileHost()
	}
	return ossImagePath(ctx, fileUrl, ossFileHost, len(resize) > 0 && resize[0])
}

func OssImagesPath(ctx context.Context, fileUrls []string, resize ...bool) []string {
	if len(fileUrls) == 0 {
		return fileUrls
	}
	if len(ossFileHost) == 0 {
		initOssFileHost()
	}
	return lo.Map(fileUrls, func(fileUrl string, index int) string {
		return ossImagePath(ctx, fileUrl, ossFileHost, len(resize) > 0 && resize[0])
	})
}

// OssFilePath 文件拼接绝对路径
func OssFilePath(ctx context.Context, fileUrl string) string {
	if len(fileUrl) == 0 {
		return fileUrl
	}
	if len(ossFileHost) == 0 {
		initOssFileHost()
	}
	return ossFilePath(ctx, fileUrl, ossFileHost)
}

// OssFilesPath 批量文件拼接绝对路径
func OssFilesPath(ctx context.Context, fileUrls ...string) []string {
	if len(fileUrls) == 0 {
		return fileUrls
	}
	if len(ossFileHost) == 0 {
		initOssFileHost()
	}

	return lo.Map(fileUrls, func(fileUrl string, index int) string {
		return OssFilePath(ctx, fileUrl)
	})
}

// GetProdOssFilePath
// @Description: 获取线上文件地址
// @param fileUrl
// @return string
func GetProdOssFilePath(fileUrl string) string {
	if len(fileUrl) == 0 {
		return fileUrl
	}
	ossFileHost = ossFileHostMap[xenv.ProductionConstant]
	return ossFilePath(context.Background(), fileUrl, ossFileHost)
}

func ResizeUrlEncrypt(ctx context.Context, u string) string {
	s := base64.StdEncoding.EncodeToString(aes_old.AesCbcEncrypt([]byte(u), []byte(resizeUrlAesKey)))
	if strings.Contains(s, "svg") {
		s = strings.ReplaceAll(s, "svg", "_s_v_g")
	}
	// aesPrefix := resizeUrlAesPrefix
	// if IsApp(ctx) && IsAndroid(ctx) && strings.Contains(u, "svg") {
	// 	if strings.HasSuffix(u, ".svg") {
	// 		aesPrefix = resizeUrlAesPrefix2
	// 	}
	// 	if strings.Contains(u, ".svg?") {
	// 		aesPrefix = resizeUrlAesPrefix2
	// 	}
	// }
	aesPrefix := resizeUrlAesPrefix3
	if IsApp(ctx) && IsAndroid(ctx) && strings.Contains(u, "svg") {
		if strings.HasSuffix(u, ".svg") {
			aesPrefix = resizeUrlAesPrefix4
		}
		if strings.Contains(u, ".svg?") {
			aesPrefix = resizeUrlAesPrefix4
		}
	}
	return resizeUrlTemplate + xurl.EncodeURIComponent(aesPrefix+s)
}
func ResizeUrlDecrypt(u string) (r string) {
	defer func() {
		_ = recover()
	}()
	r = u

	newU := ""
	if strings.HasPrefix(u, resizeUrlAesPrefix3) {
		newU = u[len(resizeUrlAesPrefix3):]
	} else if strings.HasPrefix(u, resizeUrlAesPrefix4) {
		newU = u[len(resizeUrlAesPrefix4):]
	} else if strings.HasPrefix(u, resizeUrlAesPrefix) {
		newU = u[len(resizeUrlAesPrefix):]
	} else if strings.HasPrefix(u, resizeUrlAesPrefix2) {
		newU = u[len(resizeUrlAesPrefix2):]
	} else {
		return
	}

	newU = strings.ReplaceAll(newU, "_s_v_g", "svg")
	decodeString, err := base64.StdEncoding.DecodeString(newU)
	if err != nil {
		return
	}
	r = string(aes_old.AesCbcDecrypt(decodeString, []byte(resizeUrlAesKey)))
	return
}
func ResizeFullUrlDecrypt(fileUrl string) string {
	if !IsResizeUrl(fileUrl) {
		return fileUrl
	}
	parse, err := url.Parse(fileUrl)
	if err != nil {
		return fileUrl
	}
	uPath := parse.Query().Get("u")
	if len(uPath) == 0 {
		return fileUrl
	}
	return ResizeUrlDecrypt(uPath)
}

// IsOssFilePath 是否是oss文件路径
func IsOssFilePath(fileUrl string) bool {
	if len(fileUrl) == 0 {
		return false
	}
	if !strings.HasPrefix(strings.ToLower(fileUrl), "http") {
		return true
	}
	for _, host := range ossFileHostMap {
		if strings.HasPrefix(fileUrl, host) {
			return true
		}
	}
	return false
}

// IsResizeUrl 是否是图片缩放地址
func IsResizeUrl(fileUrl string) bool {
	if len(fileUrl) == 0 {
		return false
	}
	if !strings.HasPrefix(strings.ToLower(fileUrl), "http") {
		return false
	}
	for _, host := range resizeUrlTemplateMap {
		if strings.HasPrefix(fileUrl, host) {
			return true
		}
	}
	return false
}

// OssFilePathRemoveDomain 文件绝对路径转 path
func OssFilePathRemoveDomain(fileUrl string) string {
	if len(fileUrl) == 0 {
		return fileUrl
	}
	if !strings.HasPrefix(strings.ToLower(fileUrl), "http") {
		return fileUrl
	}

	if IsResizeUrl(fileUrl) {
		uPath := ResizeFullUrlDecrypt(fileUrl)
		if len(uPath) > 0 {
			fileUrl = uPath
		}
	}
	for _, host := range ossFileHostMap {
		fileUrl = strings.TrimPrefix(fileUrl, host)
	}
	// for _, host := range imgFileHostMap {
	// 	fileUrl = strings.TrimPrefix(fileUrl, host)
	// }

	return fileUrl
}

// OssFilesPathRemoveDomain 批量处理文件绝对路径 path
func OssFilesPathRemoveDomain(fileUrls ...string) []string {
	if len(fileUrls) == 0 {
		return fileUrls
	}

	return lo.Map(fileUrls, func(fileUrl string, index int) string {
		return OssFilePathRemoveDomain(fileUrl)
	})
}

type PhoneNumberInfo struct {
	CallingCode     string
	PhoneNumber     string
	FullPhoneNumber string
}

func PhoneNumberAutoStart0(countryCode string, number string) string {
	if len(number) == 0 {
		return number
	}
	if countryCode == xconstant.AustraliaCountryNumberPrefix ||
		countryCode == xconstant.NewZealandCountryNumberPrefix ||
		countryCode == xconstant.JapanCountryNumberPrefix ||
		countryCode == xconstant.GreatBritainCountryNumberPrefix {
		return "0" + number
	}
	return number
}

func isValidMobileNumber(number *phonenumbers.PhoneNumber) bool {
	var countryCode int = int(number.GetCountryCode())
	var regionCode string = phonenumbers.GetRegionCodeForNumber(number)
	if phonenumbers.REGION_CODE_FOR_NON_GEO_ENTITY != regionCode && countryCode != phonenumbers.GetCountryCodeForRegion(regionCode) {
		return false
	}
	numberType := phonenumbers.GetNumberType(number)
	return numberType == phonenumbers.FIXED_LINE_OR_MOBILE || numberType == phonenumbers.MOBILE
}

func FullPhoneNumberInfo2(phoneNumber string, validMobileNumber ...bool) (*PhoneNumberInfo, error) {
	phoneNumberInfo, err := fullPhoneNumberInfo2(phoneNumber, validMobileNumber...)
	if err != nil {
		return nil, err
	}
	if phoneNumberInfo.CallingCode == xconstant.UsaCountryNumberPrefix {
		if strings.HasPrefix(phoneNumber, "+11") && phoneNumberInfo.FullPhoneNumber != phoneNumber {
			return nil, xerror.NewBadRequest("phone number is not valid")
		}
	}

	return phoneNumberInfo, nil
}
func fullPhoneNumberInfo2(phoneNumber string, validMobileNumber ...bool) (*PhoneNumberInfo, error) {
	if len(phoneNumber) == 0 {
		return nil, xerror.NewBadRequest("phone number is not valid")
	}
	phoneNumberInfo, err := phonenumbers.ParseAndKeepRawInput(phoneNumber, "")
	if err != nil {
		return nil, xerror.NewBadRequest("phone number is not possible")
	}
	if !phonenumbers.IsPossibleNumber(phoneNumberInfo) {
		return nil, xerror.NewBadRequest("phone number is not possible")
	}
	if len(validMobileNumber) > 0 && validMobileNumber[0] {
		if !isValidMobileNumber(phoneNumberInfo) {
			return nil, xerror.NewBadRequest("mobile number is not valid")
		}
	} else {
		if !phonenumbers.IsValidNumber(phoneNumberInfo) {
			return nil, xerror.NewBadRequest("phone number is not valid")
		}
	}

	nationalNumberOrg := phonenumbers.Format(phoneNumberInfo, phonenumbers.NATIONAL)
	nationalNumberArray := make([]byte, 0, len(nationalNumberOrg))
	for _, x := range []byte(nationalNumberOrg) {
		if x >= 48 && x <= 57 {
			nationalNumberArray = append(nationalNumberArray, x)
		}
	}

	internationalNumberOrg := phonenumbers.Format(phoneNumberInfo, phonenumbers.INTERNATIONAL)
	internationalNumberArray := make([]byte, 0, len(internationalNumberOrg))
	for _, x := range []byte(internationalNumberOrg) {
		if x >= 48 && x <= 57 {
			internationalNumberArray = append(internationalNumberArray, x)
		}
	}

	return &PhoneNumberInfo{
		CallingCode:     cast.ToString(phoneNumberInfo.CountryCode),
		PhoneNumber:     string(nationalNumberArray),
		FullPhoneNumber: "+" + string(internationalNumberArray),
	}, nil
}

func FullPhoneNumberInfo(countryCode string, number string, validMobileNumber ...bool) (*PhoneNumberInfo, error) {
	if len(countryCode) == 0 || len(number) == 0 {
		return nil, xerror.NewBadRequest("phone number is not valid")
	}

	return FullPhoneNumberInfo2(fmt.Sprintf("+%s%s", countryCode, number), validMobileNumber...)
}

func GetMaskPhoneNumber(phoneNumber string) string {
	return xdesensitized.MobilePhone(phoneNumber)
}

// GetMessageDeviceType 获取消息中心需要的DeviceType
func GetMessageDeviceType(ctx context.Context) string {
	return GetMessageDeviceTypeWith(xmeta.DeviceType(ctx), xmeta.AppMarket(ctx))
}
func GetMessageDeviceTypeWith(deviceType string, appMarket string) string {
	if deviceType == xconstant.IOS {
		return "ios"
	}

	if deviceType == xconstant.ANDROID {
		if appMarket == xconstant.AppMarketHuaWei {
			return "huawei"
		} else {
			return "android"
		}
	}
	return "unknown"
}

func InterfaceIsNil(i interface{}) bool {
	if i == nil {
		return true
	}
	return reflect.ValueOf(i).IsNil()
}
