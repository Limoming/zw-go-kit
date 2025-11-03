package xtraefik

const (
	Authorization   = "Authorization"
	XAccessKey      = "X-Access-Key"
	XTimestamp      = "X-Timestamp"
	XNonce          = "X-Nonce"
	XSign           = "X-Sign"
	XMeta           = "X-Meta"
	UserAgent       = "User-Agent"
	XForwardedFor   = "X-Forwarded-For"
	XRealIp         = "X-Real-Ip"
	XCfConnectingIp = "Cf-Connecting-Ip"
)

// 由网关注入header
const (
	GAuthContextPayload = "G-Auth-Context-Payload"
	GIamUserId          = "G-Iam-User-Id"
	GIamUserName        = "G-Iam-User-Name"
	GIamPermissions     = "G-Iam-Permissions"
)

// MetaKey Meta Extension Key
type MetaKey string

const (
	DeviceId        MetaKey = "deviceId"
	DeviceType      MetaKey = "deviceType"
	DeviceModel     MetaKey = "deviceModel"
	DeviceOsVersion MetaKey = "deviceOsVersion"
	DeviceLat       MetaKey = "deviceLat"
	DeviceLng       MetaKey = "deviceLng"
	Lat             MetaKey = "lat"
	Lng             MetaKey = "lng"
	TimeZone        MetaKey = "timeZone"
	Language        MetaKey = "language"
	City            MetaKey = "city"
	Country         MetaKey = "country"
	AppVersion      MetaKey = "appVersion"
	AppId           MetaKey = "appId"
	AppName         MetaKey = "appName"
	AppType         MetaKey = "appType"
	AppMarket       MetaKey = "appMarket"
)

const (
	IamScopeId MetaKey = "iamScopeId"
)
