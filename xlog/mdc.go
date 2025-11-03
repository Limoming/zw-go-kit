package xlog

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xheader"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
	"github.com/spf13/cast"
	"time"
)

// MDCLoggerValuer returns a MDC valuer.
func MDCLoggerValuer() log.Valuer {
	return func(ctx context.Context) interface{} {
		vv, ok := fromContextMdcMap(ctx)
		if ok {
			m := make(map[string]interface{}, 10)
			vv.Range(func(key, value interface{}) bool {
				m[key.(string)] = value
				return true
			})
			operator := GetOperator(ctx)
			if operator != nil && operator.GetOperatorType() != xconstant.OperatorTypeSystem {
				m["operator_id"] = operator.GetOperatorId()
				m["operator_name"] = operator.GetOperatorName()
				m["operator_type"] = operator.GetOperatorType()
			}
			return m
		}
		return map[string]string{}
	}
}

// MDC 全局记录参数
func MDC(ctx context.Context, k string, v interface{}) {
	vv, ok := fromContextMdcMap(ctx)
	if !ok {
		return
	}
	vv.Store(k, v)
}

// MDCDelete 删除全局记录参数
func MDCDelete(ctx context.Context, k string) {
	vv, ok := fromContextMdcMap(ctx)
	if !ok {
		return
	}
	vv.Delete(k)
}

func getLogMetaInfo(ctx context.Context) map[string]interface{} {
	deviceType := xmeta.DeviceType(ctx)
	appType := xmeta.AppType(ctx)
	if len(deviceType) == 0 && len(appType) == 0 {
		return map[string]interface{}{}
	}

	pushToken := xmeta.PushToken(ctx)
	if len(pushToken) > 6 {
		pushToken = pushToken[0:3] + "..." + pushToken[len(pushToken)-5:]
	}

	timestamp := xheader.Timestamp(ctx)
	timestampDiff := int64(0)
	if len(timestamp) > 0 {
		if timestampInt64, err := cast.ToInt64E(timestamp); err == nil {
			timestampDiff = time.Now().Unix() - (timestampInt64 / 1000)
		}
	}

	return map[string]interface{}{
		"cityId":          xmeta.CityId(ctx),
		"deviceId":        xmeta.DeviceId(ctx),
		"deviceType":      deviceType,
		"deviceModel":     xmeta.DeviceModel(ctx),
		"deviceOsVersion": xmeta.DeviceOsVersion(ctx),
		"deviceLocation":  xmeta.DeviceLocation(ctx),
		"timezone":        xmeta.Timezone(ctx),
		"lang":            xmeta.Language(ctx),
		"app":             xmeta.AppName(ctx),
		"appVersion":      xmeta.AppVersion(ctx),
		"appType":         appType,
		"appMarket":       xmeta.AppMarket(ctx),
		"ip":              xheader.Ip(ctx),
		"timestamp":       timestamp,
		"timestampDiff":   timestampDiff,
		"simplePushToken": pushToken,
		"launchId":        xmeta.LaunchId(ctx),
		// "uc":              xheader.Ua(ctx),
	}
}

// ClientInfoValuer x
func ClientInfoValuer() log.Valuer {
	return func(ctx context.Context) interface{} {
		if ctx == nil || xheader.ExtractHeader == nil {
			return map[string]interface{}{}
		}
		clientFrom := xheader.ExtractHeader(ctx, xheader.ClientFrom)
		if len(clientFrom) > 0 {
			m := make(map[string]interface{}, 2)
			m["from"] = clientFrom
			return m
		}

		return getLogMetaInfo(ctx)
	}
}
