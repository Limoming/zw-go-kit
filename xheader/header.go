package xheader

import (
	"context"
)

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
	GIamScopes          = "G-Iam-Scopes"
	GIamPermissions     = "G-Iam-Permissions"
)

// client 注入的header
const (
	ClientFrom = "X-Client-From"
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
	AppTypeMeta     MetaKey = "appTypeMeta"
	AppMarket       MetaKey = "appMarket"
	PushToken       MetaKey = "pushToken"
	LaunchId        MetaKey = "launchId"
)

const (
	IamScopeId MetaKey = "iamScopeId"
)

type MetaExtension map[MetaKey]string

func (m MetaExtension) Get(k MetaKey) string {
	return m[k]
}

func Meta(ctx context.Context) string {
	return ExtractHeader(ctx, XMeta)
}

func Auth(ctx context.Context) string {
	return ExtractHeader(ctx, Authorization)
}

func AccessKey(ctx context.Context) string {
	return ExtractHeader(ctx, XAccessKey)
}

func Timestamp(ctx context.Context) string {
	return ExtractHeader(ctx, XTimestamp)
}

func Nonce(ctx context.Context) string {
	return ExtractHeader(ctx, XNonce)
}

func Sign(ctx context.Context) string {
	return ExtractHeader(ctx, XSign)
}

func Ua(ctx context.Context) string {
	return ExtractHeader(ctx, UserAgent)
}

func ForwardedFor(ctx context.Context) string {
	return ExtractHeader(ctx, XForwardedFor)
}

func RealIp(ctx context.Context) string {
	return ExtractHeader(ctx, XRealIp)
}

func CfConnectingIp(ctx context.Context) string {
	return ExtractHeader(ctx, XCfConnectingIp)
}

func Ip(ctx context.Context) string {
	_ip := CfConnectingIp(ctx)
	if len(_ip) == 0 {
		_ip = ForwardedFor(ctx)
		if len(_ip) == 0 {
			_ip = RealIp(ctx)
		}
	}

	return _ip
}

type HeaderExtract func(ctx context.Context, k string) string

var ExtractHeader HeaderExtract
