package xconstant

import (
	"golang.org/x/text/language"
	"time"
)

var DefaultTime = time.Unix(0, 0).UTC()

const (
	YES = "Y"
	NO  = "N"

	ENABLED  = "Enabled"
	DISABLED = "Disabled"

	ONLINE  = "Online"
	OFFLINE = "Offline"
)

const (
	EmptyJsonObj   = "{}"
	EmptyJsonArray = "[]"
	EmptyNull      = "null"
)

func YesOrNo(y bool) string {
	if y {
		return YES
	}
	return NO
}
func EnabledOrDisabled(y bool) string {
	if y {
		return ENABLED
	}
	return DISABLED
}
func OnlineOrOffline(y bool) string {
	if y {
		return ONLINE
	}
	return OFFLINE
}

const (
	GeoCountryAbbrMY = "MY"
	GeoCountryAbbrCN = "CN"
	GeoCountryAbbrUS = "US"
)

const DefaultCityId = "MY-Default"
const DefaultCountryId = "MY"
const (
	CountryIdAU = "AU" // 澳洲
	CountryIdMY = "MY" // 马来西亚
	CountryIdJP = "JP" // 日本
	CountryIdUS = "US" // 美国
	CountryIdUK = "UK" // 英国
	CountryIdCA = "CA" // 加拿大
	CountryIdNZ = "NZ" // 新西兰
	CountryIdCN = "CN" // 中国
	CountryIdSG = "SG" // 新加坡
)
const (
	CityIdMYDefault    = "MY-Default" // 马来西亚
	CityIdMYMentakab   = "Mentakab"   // 文德甲
	CityIdMYJohorBahru = "JohorBahru" // 新山
	CityIdMYTaiping    = "Taiping"    // 太平
	CityIdMYMuar       = "Muar"       // 麻坡
	CityIdMYSibu       = "Sibu"       // 诗巫
	CityIdMYMalacca    = "Malacca"    // 马六甲
	CityIdMYSeremban   = "Seremban"   // 芙蓉
	CityIdMYKuantan    = "Kuantan"    // 关丹
	CityIdMYNilai      = "Nilai"      // 尼莱
	CityIdMYKluang     = "Kluang"     // 居銮
	CityIdMYPenang     = "Penang"     // 槟城
	CityIdAUMelbourne  = "AU-MEL"     // 墨尔本
	CityIdAUSydney     = "AU-SYD"     // 悉尼
	CityIdUSLosAngeles = "LosAngeles" // 洛杉矶
)

type LangKey struct{}

var defaultLang = language.English
var languages = []language.Tag{language.English}

// Language 语言
type Language struct {
	Key  string
	Text string
}

const (
	LangKeyEn     = "en"
	LangKeyZh     = "zh"
	LangKeyZhHans = "zh-Hans"
	LangKeyZhTw   = "zhTw"
	LangKeyZhHant = "zh-Hant"
)

var LanguageMapping = map[language.Tag]*Language{
	language.English:           &Language{Key: LangKeyEn, Text: "English"},
	language.SimplifiedChinese: &Language{Key: LangKeyZh, Text: "中文"},
	language.Chinese:           &Language{Key: LangKeyZh, Text: "中文"},
}
var LangKeyMapping = map[string]language.Tag{
	LangKeyEn:     language.English,
	LangKeyZh:     language.SimplifiedChinese,
	LangKeyZhHans: language.SimplifiedChinese,
	LangKeyZhHant: language.TraditionalChinese,
	LangKeyZhTw:   language.TraditionalChinese,
}

func KeyToLang(key string) language.Tag {
	if l, ok := LangKeyMapping[key]; ok {
		return l
	}
	return language.English
}

func ToCityLangKey(lang language.Tag, cityLanguages []string) string {
	if l, ok := LanguageMapping[lang]; ok {
		for _, cityLanguage := range cityLanguages {
			if cityLanguage == lang.String() {
				return l.Key
			}
		}
	}
	return cityLanguages[0]
}

func InitLang(l language.Tag, ls []language.Tag) {
	defaultLang = l
	languages = ls
}
func DefaultLang() language.Tag {
	return defaultLang
}
func LangList() []language.Tag {
	return languages
}

// ServiceName constants for id service
type ServiceName string

func (s ServiceName) String() string {
	return string(s)
}

const (
	ServiceDemo          ServiceName = "demo"
	ServiceId            ServiceName = "id"
	ServiceCommon        ServiceName = "common"         // 本地端口		8101/8102
	ServiceUser          ServiceName = "user"           // 本地端口		8121/8122
	ServiceDelivery      ServiceName = "delivery"       // 本地端口		12001/12002	12003/12004		12005/12006
	ServiceMessage       ServiceName = "message"        // 本地端口		13005/13006
	ServiceOrdering      ServiceName = "ordering"       // 本地端口		11001/11002	11003/11004		11005/11006		11007/11008 	11021/11022		11023/11024
	ServiceTax           ServiceName = "tax"            // 本地端口
	ServiceSettlement    ServiceName = "settlement"     // 本地端口     8000
	ServiceSearch        ServiceName = "search"         // 本地端口
	ServiceLog           ServiceName = "log"            // 本地端口
	ServiceTradeDiscount ServiceName = "trade-discount" // 本地端口
	ServiceData          ServiceName = "data-service"   // 本地端口      11050
	ServiceIm            ServiceName = "im"             // 本地端口      11061 11062
)

// 短信验证 Scene 字段枚举值
const (
	VerifyCodeSceneLogin         = "Login"
	VerifyCodeSceneRegister      = "Register"
	VerifyCodeSceneForgetPwd     = "ForgetPassword"
	VerifyCodeSceneVerifyMobile  = "VerifyMobile"
	VerifyCodeSceneModifyPwd     = "ModifyPassword"
	VerifyCodeSceneVerifyAddress = "VerifyAddress"
	VerifyCodeSceneCloseAccount  = "CloseAccount"
)

// device type
const (
	IOS     = "iOS"
	ANDROID = "Android"
)

const (
	// AppMarketHuaWei 华为渠道
	AppMarketHuaWei = "HW"
)

// app name
const (
	SYSTEM   = "System"
	CUSTOMER = "Customer"
	DRIVER   = "Driver"
	PRINTER  = "Merchant"
	ADMIN    = "Admin"
)

// app type constants
const (
	AppTypeAll = "All" //判断用
	APP        = "App"
	H5         = "H5"
	AppH5      = "AppH5"
	WechatH5   = "WechatH5"
	WechatMini = "WechatMini"
	AlipayH5   = "AlipayH5"
	AlipayMini = "AlipayMini"
	TngMini    = "TngMini"
	RazerH5    = "RazerH5"
	PrestoH5   = "PrestoH5"
	GoPayzH5   = "GoPayzH5"
	BoostH5    = "BoostH5"
	GFO        = "GFO"
)

// AppTypeDescMap app type desc
var AppTypeDescMap = map[language.Tag]map[string]string{
	language.English: {
		APP:        "APP",
		H5:         "website (Mobile)",
		AppH5:      "website (Mobile)",
		WechatH5:   "website (Wechat)",
		AlipayH5:   "website (Alipay)",
		WechatMini: "Mini program(Wechat)",
		AlipayMini: "Mini program(Alipay)",
		RazerH5:    "website (Razer)",
		PrestoH5:   "website (Presto)",
		GoPayzH5:   "website (GoPayz)",
		BoostH5:    "website (Boost)",
		TngMini:    "TNG",
		GFO:        "GFO",
	},
	language.SimplifiedChinese: {
		APP:        "APP",
		H5:         "Web版",
		AppH5:      "Web版",
		WechatH5:   "Web版（微信）",
		AlipayH5:   "Web版（支付宝）",
		WechatMini: "小程序（微信）",
		AlipayMini: "小程序（支付宝）",
		RazerH5:    "Web版 (Razer)",
		PrestoH5:   "Web版 (Presto)",
		GoPayzH5:   "Web版 (GoPayz)",
		BoostH5:    "Web版 (Boost)",
		TngMini:    "TNG",
		GFO:        "GFO",
	},
}

// gender
const (
	MALE   = "Male"
	FEMALE = "Female"
)

// maybe common status
const (
	INIT    = "Init"
	SUCCESS = "Success"
	FAIL    = "Fail"
)

// common created by, 参考字典表定义
const (
	CreatedByServerAPI = "ServerAPI"
	CreatedByCronAPI   = "CronAPI"
)

// 业务定义
const (
	BizTakeout      = "Takeout"      // 外卖
	BizSupermarket  = "Supermarket"  // 超市
	BizDelivery     = "Delivery"     // 配送
	BizMember       = "Member"       // 会员
	BizToShop       = "ToShop"       // 到店
	BizMarket       = "Market"       // 跑腿 - 帮我买
	BizAgency       = "Agency"       // 跑腿 - 取送件
	BizTravel       = "Travel"       // 旅游
	BizPhoneBill    = "PhoneBill"    // 话费充值
	BizLifeServices = "LifeServices" // 生活服务
)

var BizTypeZHMap = map[string]string{
	BizTakeout:     "餐厅",
	BizSupermarket: "超市",
	BizDelivery:    "配送",
	BizMember:      "会员",
	BizToShop:      "到店",
	BizTravel:      "旅游",
	BizMarket:      "帮我买",
	BizAgency:      "取送件",
}

// 区域等级
const (
	AreaLevelFence        = "Fence"
	AreaLevelSubArea      = "SubArea"
	AreaLevelAdvancedArea = "AdvancedArea"
	AreaLevelRegion       = "Region"
)

// 区域、电子围栏类型
const (
	AreaTypeCommon   = "Common"
	AreaTypeMerchant = "Merchant"
	AreaTypeCustomer = "Customer"
	AreaTypeDelivery = "Delivery"
)

// 订单配送方式; 订单配送配送渠道; 订单配送时间格式类型, 参考字典表 delivery_method, delivery_channel 定义
const (
	OrderDeliveryMethodDelivery  = "Delivery"  //配送
	OrderDeliveryMethodPickUp    = "Pickup"    //自取
	OrderDeliveryMethodScanOrder = "ScanOrder" // 扫码点单

	OrderDeliveryChannelDeliveryByPlatform = "DeliveryByPlatform" //平台配送
	OrderDeliveryChannelDeliveryByMerchant = "DeliveryByMerchant" //商家配送
	OrderDeliveryChannelPickUpTakeout      = "PickupTakeout"      //自取带走
	OrderDeliveryChannelPickUpDineIn       = "PickupDineIn"       //自取堂食

	OrderDeliveryTimeTypePeriod = "Period" //时间区间
	OrderDeliveryTimeTypeTime   = "Time"   //时间点
	OrderDeliveryTimeTypeASAP   = "ASAP"   //立即配送
)

// 商家外卖服务配送方式
const (
	MerchantTakeoutDeliveryMethodByPlatform = "Platform"
	MerchantTakeoutDeliveryMethodByMerchant = "Merchant"
	MerchantTakeoutDeliveryMethodByNone     = "None"
)

var MerchantTakeoutDeliveryMethodMap = map[string]string{
	MerchantTakeoutDeliveryMethodByPlatform: "平台配送",
	MerchantTakeoutDeliveryMethodByMerchant: "商家配送",
	MerchantTakeoutDeliveryMethodByNone:     "无需配送",
}

// 商家餐厅配送类型
const (
	MerchantTakeoutDeliveryTypeDelivery = "Delivery" // 配送
	MerchantTakeoutDeliveryTypePickup   = "Pickup"   // 自取
	MerchantTakeoutDeliveryTypeAll      = "All"      // 配送+自取
)

var MerchantTakeoutDeliveryTypeZhMap = map[string]string{
	MerchantTakeoutDeliveryTypeDelivery: "配送",
	MerchantTakeoutDeliveryTypePickup:   "自取",
	MerchantTakeoutDeliveryTypeAll:      "配送+自取",
}

// 商家配送、自取，配送时间设置; 非即时配送设置类型;
const (
	TimeMethodNone   = "None"   //无需配送
	TimeMethodASAP   = "ASAP"   //即时配送
	TimeMethodUnASAP = "UnASAP" //非即时配送

	TimeUnASAPWeek = "Week"
	TimeUnASAPDay  = "Day"
)

// 用户地址类型
const (
	CustomerAddrTypeTakeout          = "Takeout"          //外卖app地址
	CustomerAddrTypeLegworkDelivery  = "LegworkDelivery"  //跑腿收件
	CustomerAddrTypeLegworkPickup    = "LegworkPickup"    //跑腿取件地址
	CustomerAddrTypeLegworkSpecified = "LegworkSpecified" //定地址购买
)

// 星期
const (
	WeekMonday    = "Monday"    // 星期一
	WeekTuesday   = "Tuesday"   // 星期二
	WeekWednesday = "Wednesday" // 星期三
	WeekThursday  = "Thursday"  // 星期四
	WeekFriday    = "Friday"    // 星期五
	WeekSaturday  = "Saturday"  // 星期六
	WeekSunday    = "Sunday"    // 星期天
)

// WeekZhMap 星期转中文
var WeekZhMap = map[string]string{
	WeekMonday:    "星期一",
	WeekTuesday:   "星期二",
	WeekWednesday: "星期三",
	WeekThursday:  "星期四",
	WeekFriday:    "星期五",
	WeekSaturday:  "星期六",
	WeekSunday:    "星期天",
}

// WeekToNumMap 星期转数字
var WeekToNumMap = map[string]int{
	WeekSunday:    0,
	WeekMonday:    1,
	WeekTuesday:   2,
	WeekWednesday: 3,
	WeekThursday:  4,
	WeekFriday:    5,
	WeekSaturday:  6,
}

// WeekToWeekday 星期数字转名称
var WeekToWeekday = []string{
	WeekSunday,
	WeekMonday,
	WeekTuesday,
	WeekWednesday,
	WeekThursday,
	WeekFriday,
	WeekSaturday,
}

const (
	DurationDay   time.Duration = time.Hour * 24
	DurationMonth time.Duration = DurationDay * 30
	DurationYear  time.Duration = DurationDay * 365
)

const (
	UsaCountryNumberPrefix          = "1"
	AustraliaCountryNumberPrefix    = "61"
	NewZealandCountryNumberPrefix   = "64"
	GreatBritainCountryNumberPrefix = "44"
	JapanCountryNumberPrefix        = "81"
	ChinaCountryNumberPrefix        = "86"
	MalaysiaCountryNumberPrefix     = "60"
	SingaporeCountryNumberPrefix    = "65"
)

var CountryNumberPrefixList = []string{
	UsaCountryNumberPrefix,
	AustraliaCountryNumberPrefix,
	NewZealandCountryNumberPrefix,
	GreatBritainCountryNumberPrefix,
	JapanCountryNumberPrefix,
	ChinaCountryNumberPrefix,
	MalaysiaCountryNumberPrefix,
	SingaporeCountryNumberPrefix,
}

// SpanMarker
const (
	FontWeightBold    = "BOLD"
	FontWeightMedium  = "MEDIUM"
	FontWeightRegular = "REGULAR"
	CornerMarkTop     = "TOP"
	CornerMarkBottom  = "BOTTOM"
)

// discount_type 折扣类型
const (
	DiscountTypeRate   = "Rate"   // 折扣
	DiscountTypeAmount = "Amount" // 固定金额
)

// 请求类型类型, 用于大致记录一个请求的来源, 比如完成订单的时候管理台、骑手 APP 都可以完成
const (
	RequestSourceAdmin         = "Admin"
	RequestSourceDriverApp     = "DriverApp"
	RequestSourceCustomerApp   = "CustomerApp"
	RequestSourceMerchantApp   = "MerchantApp"
	RequestSourceDriverServer  = "DriverServer"
	RequestSourceTakeoutServer = "TakeoutServer"
	RequestSourceOpenApi       = "OpenApi"
)

// MobileServiceType
const (
	APNS    = "apns"
	HMS     = "hms"
	GMS     = "gms"
	WEB     = "web"
	UNKNOWN = "unknown"
)

const OperatorTypeSystemOperatorId = "1000"

type OperatorType string

func (o OperatorType) String() string {
	return string(o)
}

const (
	OperatorTypeSystem       OperatorType = "System"
	OperatorTypeAdmin        OperatorType = "Admin"
	OperatorTypeMerchant     OperatorType = "Merchant"
	OperatorTypeMerchantPlus OperatorType = "MerchantPlus"
	OperatorTypeCustomer     OperatorType = "Customer"
	OperatorTypeDriver       OperatorType = "Driver"
	OperatorTypeOpenApi      OperatorType = "OpenApi"
)

var OperatorTypeName = map[OperatorType]string{
	OperatorTypeSystem:       "系统",
	OperatorTypeAdmin:        "系统管理员",
	OperatorTypeMerchant:     "商家",
	OperatorTypeMerchantPlus: "大客户商家",
	OperatorTypeCustomer:     "顾客",
	OperatorTypeDriver:       "配送员",
	OperatorTypeOpenApi:      "OpenApi",
}

type Operator interface {
	GetOperatorId() string
	GetOperatorName() string
	GetOperatorType() OperatorType
	GetOperatorFixMetadataKvs() map[string]string
}

const (
	PaymentZero = "ZERO"
	PaymentCash = "CASH"
)

// pmc code
const (
	PmcCodeZero    = PaymentZero
	PmcCodeCash    = PaymentCash
	PmcCodeStripe  = "STRIPE"
	PmcCodeRM      = "RM"
	PmcCodeTNG     = "TNG"
	PmcCodeBoost   = "BOOST"
	PmcCodeGrab    = "GRAB"
	PmcCodePresto  = "PRESTO"
	PmcCodeRazer   = "RAZER"
	PmcCodeRevenue = "REVENUE"
)

// biz no
const (
	BizNoZero         = PaymentZero
	BizNoCashApp      = "CASH_APP"
	BizNoCashH5       = "CASH_H5"
	BizNoWechatAPP    = "WECHAT_APP"
	BizNoWechatH5     = "WECHAT_H5"
	BizNoWechatMini   = "WECHAT_MINI"
	BizNoWechatCnAPP  = "WECHAT_CN_APP"
	BizNoWechatCnH5   = "WECHAT_CN_H5"
	BizNoAlipayMini   = "ALIPAY_MINI"
	BizNoAlipayAPP    = "ALIPAY_APP"
	BizNoAlipayH5     = "ALIPAY_H5"
	BizNoCardH5       = "CARD_H5"
	BizNoCardAPP      = "CARD_APP"
	BizNoApplepayAPP  = "APPLEPAY_APP"
	BizNoApplepayH5   = "APPLEPAY_H5"
	BizNoGooglepayAPP = "GOOGLEPAY_APP"
	BizNoGrabAPP      = "GRAB_APP"
	BizNoGrabH5       = "GRAB_H5"
	BizNoBoostAPP     = "BOOST_APP"
	BizNoBoostH5      = "BOOST_H5"
	BizNoTngAPP       = "TNG_APP"
	BizNoTngH5        = "TNG_H5"
	BizNoTngMINI      = "TNG_MINI"
	BizNoRazerAPP     = "RAZER_APP"
	BizNoRazerH5      = "RAZER_H5"
	BizNoPrestoAPP    = "PRESTO_APP"
	BizNoPrestoH5     = "PRESTO_H5"
	BizNoGpayzAPP     = "GPAYZ_APP"
	BizNoGpayzH5      = "GPAYZ_H5"
	BizNoUnionPayAPP  = "UNIONPAY_APP"
	BizNoUnionPayH5   = "UNIONPAY_H5"
)

// payment method
const (
	PaymentMethodZero      = PaymentZero
	PaymentMethodCash      = PaymentCash
	PaymentMethodWechat    = "WECHAT"
	PaymentMethodAlipay    = "ALIPAY"
	PaymentMethodCard      = "CARD"
	PaymentMethodApplePay  = "APPLEPAY"
	PaymentMethodGooglePay = "GOOGLEPAY"
	PaymentMethodGrab      = "GRAB"
	PaymentMethodBoost     = "BOOST"
	PaymentMethodTNG       = "TNG"
	PaymentMethodRazer     = "RAZER"
	PaymentMethodPresto    = "PRESTO"
	PaymentMethodGpayz     = "GPAYZ"
	PaymentMethodUnion     = "UNIONPAY"
)

var PaymentBizNoNameMap = map[language.Tag]map[string]string{
	language.SimplifiedChinese: {
		BizNoZero:         "0元订单",
		BizNoCashApp:      "现金支付(COD)",
		BizNoCashH5:       "现金支付(COD)",
		BizNoWechatAPP:    "微信支付",
		BizNoWechatH5:     "微信支付",
		BizNoWechatMini:   "微信小程序支付",
		BizNoWechatCnAPP:  "微信支付(中国版)",
		BizNoWechatCnH5:   "微信支付(中国版)",
		BizNoAlipayMini:   "支付宝小程序",
		BizNoAlipayAPP:    "支付宝支付",
		BizNoAlipayH5:     "支付宝支付",
		BizNoCardH5:       "信用卡支付",
		BizNoCardAPP:      "信用卡支付",
		BizNoApplepayAPP:  "ApplePay",
		BizNoApplepayH5:   "ApplePay",
		BizNoGooglepayAPP: "GooglePay",
		BizNoGrabAPP:      "GrabPay",
		BizNoGrabH5:       "GrabPay",
		BizNoBoostAPP:     "Boost",
		BizNoBoostH5:      "Boost",
		BizNoTngAPP:       "TNG",
		BizNoTngH5:        "TNG",
		BizNoTngMINI:      "TNG小程序",
		BizNoRazerAPP:     "Razer",
		BizNoRazerH5:      "Razer",
		BizNoPrestoAPP:    "Presto",
		BizNoPrestoH5:     "Presto",
		BizNoGpayzAPP:     "Gopayz",
		BizNoGpayzH5:      "Gopayz",
		BizNoUnionPayAPP:  "UnionPay",
		BizNoUnionPayH5:   "UnionPay",
	},
	language.English: {
		BizNoZero:         "RM0 order",
		BizNoCashApp:      "COD",
		BizNoCashH5:       "COD",
		BizNoWechatAPP:    "WechatPay",
		BizNoWechatH5:     "WechatPay",
		BizNoWechatMini:   "WechatMini",
		BizNoWechatCnAPP:  "WechatPay(China Edition)",
		BizNoWechatCnH5:   "WechatPay(China Edition)",
		BizNoAlipayMini:   "AlipayMini",
		BizNoAlipayAPP:    "Alipay",
		BizNoAlipayH5:     "Alipay",
		BizNoCardH5:       "Credit",
		BizNoCardAPP:      "Credit",
		BizNoApplepayAPP:  "ApplePay",
		BizNoApplepayH5:   "ApplePay",
		BizNoGooglepayAPP: "GooglePay",
		BizNoGrabAPP:      "GrabPay",
		BizNoGrabH5:       "GrabPay",
		BizNoBoostAPP:     "Boost",
		BizNoBoostH5:      "Boost",
		BizNoTngAPP:       "TNG",
		BizNoTngH5:        "TNG",
		BizNoTngMINI:      "TNG Mini",
		BizNoRazerAPP:     "Razer",
		BizNoRazerH5:      "Razer",
		BizNoPrestoAPP:    "Presto",
		BizNoPrestoH5:     "Presto",
		BizNoGpayzAPP:     "Gopayz",
		BizNoGpayzH5:      "Gopayz",
		BizNoUnionPayAPP:  "UnionPay",
		BizNoUnionPayH5:   "UnionPay",
	},
}

// cashier customer
const (
	TradeCustomerTypeCustomer = "customer"
	TradeCustomerTypeMerchant = "merchant"
	TradeCustomerTypeDriver   = "driver"
	TradeCustomerTypePlatform = "platform"
)

// cashier 用户来源：zw-customer，zw-takeout-merchant，zw-driver
const (
	TradeCustomerOriginCustomer = "zw-customer"
	TradeCustomerOriginMerchant = "zw-takeout-merchant"
	TradeCustomerOriginDriver   = "zw-driver"
	TradeCustomerOriginPlatform = "zw-platform"
)

// cashier 当卖家类型为 platform 时, 固定的电话号码
const (
	TradePlatformCustomerPhoneNumberMarket = "0111111111" // 跑腿 - 帮我买
	TradePlatformCustomerPhoneNumberAgency = "0111111112" // 跑腿 - 取送件
	TradePlatformCustomerPhoneNumberMember = "0111111113" // 会员购买
)

var TradePlatformNumberMap = map[string]string{
	BizMember: TradePlatformCustomerPhoneNumberMember,
	BizMarket: TradePlatformCustomerPhoneNumberMarket,
	BizAgency: TradePlatformCustomerPhoneNumberAgency,
}

// 排序
const (
	SortByCreateAsc  = "CreateAsc"
	SortByCreateDesc = "CreateDesc"
	SortByUpdateAsc  = "UpdateAsc"
	SortByUpdateDesc = "UpdateDesc"
	SortByStartAsc   = "StartAsc"
	SortByStartDesc  = "StartDesc"
	SortByExpireAsc  = "ExpireAsc"
	SortByExpireDesc = "ExpireDesc"
)
const (
	SymbolEq  = "Eq"  //等于
	SymbolNeq = "Neq" //不等于
	SymbolGt  = "Gt"  //大于
	SymbolGte = "Gte" //大于等于
	SymbolLt  = "Lt"  //小于
	SymbolLte = "Lte" //小于等于
)

type FeiShuDataType string

func (fs FeiShuDataType) String() string {
	return string(fs)
}

const (
	FeiShuDataTypeText    FeiShuDataType = "text"    // 不带格式的普通文本
	FeiShuDataTypeOptions FeiShuDataType = "options" // 选项标签
	FeiShuDataTypeNumber  FeiShuDataType = "number"  // 数字。默认在单元格中右对齐展
)
