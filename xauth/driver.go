package xauth

import (
	"context"
	"github.com/infinitas-plus/zw-go-kit/internal/xstore"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
)

var _ xconstant.Operator = (*DriverContext)(nil)

// func InitDriverOperatorContext() {
// 	xlog.InitOperatorContext(driverOperatorContext)
// }
func driverOperatorContext(ctx context.Context) xconstant.Operator {
	login, u, err := getAutoDriverContext(ctx, false)
	if err != nil {
		return nil
	}
	if !login {
		return nil
	}
	return u
}

type DriverRefreshAuthContext struct {
	Op       string `json:"op"`
	CityId   string `json:"cityId,omitempty"`
	DriverId string `json:"driverId,omitempty"`
	Expire   string `json:"expire,omitempty"`
	Versions int64  `json:"versions,omitempty"`
}

type DriverAuthContext struct {
	Op       string `json:"op"`
	CityId   string `json:"cityId,omitempty"`
	DriverId string `json:"driverId,omitempty"`
	Expire   string `json:"expire,omitempty"`
	Versions int64  `json:"versions,omitempty"`
}

type DriverContext struct {
	cityId      string
	authContext *DriverAuthContext
}

func (m *DriverContext) CityId() string {
	return m.cityId
}
func (m *DriverContext) DriverId() string {
	if m.authContext != nil {
		return m.authContext.DriverId
	}
	return ""
}
func (m *DriverContext) Expire() string {
	if m.authContext != nil {
		return m.authContext.Expire
	}
	return ""
}
func (m *DriverContext) ContextVersions() int64 {
	if m.authContext != nil {
		return m.authContext.Versions
	}
	return 0
}

func (m *DriverContext) GetOperatorId() string {
	if m.authContext != nil {
		return m.authContext.DriverId
	}
	return ""
}
func (m *DriverContext) GetOperatorName() string {
	return ""
}
func (m *DriverContext) GetOperatorType() xconstant.OperatorType {
	return xconstant.OperatorTypeDriver
}
func (m *DriverContext) GetOperatorFixMetadataKvs() map[string]string {
	return map[string]string{"DriverId": m.DriverId()}
}
func (m *DriverContext) AddAuditLog(ctx context.Context, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) error {
	return xlog.AddAuditLogOperator(ctx, xlog.OrderingLogTag, xlog.OrderingLogApplicationId, m, logType, dataId, payload, metadata)
}
func (m *DriverContext) AddAuditLogErrPrint(ctx context.Context, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) {
	if err := m.AddAuditLog(ctx, logType, dataId, payload, metadata); err != nil {
		xlog.Log().Errorw(ctx, xlog.MergeMetadata(map[string]string{
			"logFunction": logType.FuncId(),
			"logType":     logType.Id(),
			"dataId":      dataId,
			"msg":         payload,
			"CityId":      m.CityId(),
		}, metadata))
	}
}

func getDriverContext(ctx context.Context, authContext *DriverAuthContext, verificationHeader bool) (*DriverContext, error) {
	cityId := xmeta.CityId(ctx)
	if verificationHeader && len(cityId) == 0 {
		return nil, xerror.NewBadRequest("MetaKey city not found")
	}

	return &DriverContext{
		authContext: authContext,
		cityId:      cityId,
	}, nil
}

func getAutoDriverContext(ctx context.Context, verificationHeader bool) (bool, *DriverContext, error) {
	authContext, err := getDriverAuthContext(ctx)
	if err != nil {
		if xerror.IsUnauthorized(err) {
			merchantContext, err := getDriverContext(ctx, nil, verificationHeader)
			return false, merchantContext, err
		}
		return false, nil, err
	}
	merchantContext, err := getDriverContext(ctx, authContext, verificationHeader)
	return true, merchantContext, err
}

func getDriverAuthContext(ctx context.Context) (*DriverAuthContext, error) {
	authContextStore, err := xstore.LoadNotOkDefault(ctx, storeDriverAuthContextKey, func(ctx context.Context) (interface{}, error) {
		var authContext DriverAuthContext
		err := GAuthFromContext(ctx, &authContext)
		if err != nil {
			return nil, err
		}
		return &authContext, nil
	})
	if err != nil {
		return nil, err
	}
	if authContextStore != nil {
		if authContext, ok := authContextStore.(*DriverAuthContext); ok {
			return authContext, nil
		}
	}
	return nil, xerror.NewUnauthorized("no login")
}

func GetDriverContext(ctx context.Context) (*DriverContext, error) {
	authContext, err := getDriverAuthContext(ctx)
	if err != nil {
		return nil, err
	}
	return getDriverContext(ctx, authContext, true)
}
func GetAutoDriverContext(ctx context.Context) (bool, *DriverContext, error) {
	return getAutoDriverContext(ctx, true)
}

func GetAutoDriverAuthContext(ctx context.Context) (bool, *DriverAuthContext, error) {
	authContext, err := getDriverAuthContext(ctx)
	if err != nil {
		if xerror.IsUnauthorized(err) {
			return false, nil, nil
		}
		return false, nil, err
	}
	return true, authContext, nil
}
