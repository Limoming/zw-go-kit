package xauth

import (
	"context"
	"github.com/infinitas-plus/zw-go-kit/internal/xstore"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
)

var _ xconstant.Operator = (*CustomerContext)(nil)

// func InitCustomerOperatorContext() {
// 	xlog.InitOperatorContext(customerOperatorContext)
// }

func customerOperatorContext(ctx context.Context) xconstant.Operator {
	login, u, err := getAutoCustomerContext(ctx, false)
	if err != nil {
		return nil
	}
	if !login {
		return nil
	}
	return u
}

type CustomerRefreshAuthContext struct {
	Op         string `json:"op"`
	CustomerId string `json:"customerId,omitempty"`
}

type CustomerAuthContext struct {
	Op         string `json:"op"`
	CustomerId string `json:"customerId,omitempty"`
}

type CustomerContext struct {
	countryId   string
	cityId      string
	authContext *CustomerAuthContext
}

func (m *CustomerContext) CountryId() string {
	return m.countryId
}

func (m *CustomerContext) CityId() string {
	return m.cityId
}
func (m *CustomerContext) CustomerId() string {
	if m.authContext != nil {
		return m.authContext.CustomerId
	}
	return ""
}

func (m *CustomerContext) GetOperatorId() string {
	if m.authContext != nil {
		return m.authContext.CustomerId
	}
	return ""
}
func (m *CustomerContext) GetOperatorName() string {
	return ""
}
func (m *CustomerContext) GetOperatorType() xconstant.OperatorType {
	return xconstant.OperatorTypeCustomer
}
func (m *CustomerContext) GetOperatorFixMetadataKvs() map[string]string {
	return map[string]string{"CustomerId": m.CustomerId()}
}
func (m *CustomerContext) AddAuditLog(ctx context.Context, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) error {
	return xlog.AddAuditLogOperator(ctx, xlog.OrderingLogTag, xlog.OrderingLogApplicationId, m, logType, dataId, payload, metadata)
}

func (m *CustomerContext) AddAuditLogErrPrint(ctx context.Context, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) {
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
func getCustomerContext(ctx context.Context, authContext *CustomerAuthContext, verificationHeader bool, defaultCity bool) (*CustomerContext, error) {
	cityId := xmeta.CityId(ctx)
	countryId := xmeta.CountryId(ctx)

	if defaultCity {
		if len(cityId) == 0 {
			cityId = xconstant.DefaultCityId
		}
		if len(countryId) == 0 {
			countryId = xconstant.DefaultCountryId
		}
	}

	if verificationHeader && len(cityId) == 0 {
		return nil, xerror.NewBadRequest("MetaKey city not found")
	}

	return &CustomerContext{
		authContext: authContext,
		cityId:      cityId,
		countryId:   countryId,
	}, nil
}
func getCustomerAuthContext(ctx context.Context) (*CustomerAuthContext, error) {
	authContextStore, err := xstore.LoadNotOkDefault(ctx, storeCustomerAuthContextKey, func(ctx context.Context) (interface{}, error) {
		var authContext CustomerAuthContext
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
		if authContext, ok := authContextStore.(*CustomerAuthContext); ok {
			return authContext, nil
		}
	}
	return nil, xerror.NewUnauthorized("no login")
}

func GetCustomerContext(ctx context.Context) (*CustomerContext, error) {
	authContext, err := getCustomerAuthContext(ctx)
	if err != nil {
		return nil, err
	}
	return getCustomerContext(ctx, authContext, true, false)
}

func GetCustomerContextWithDefaultCity(ctx context.Context) (*CustomerContext, error) {
	authContext, err := getCustomerAuthContext(ctx)
	if err != nil {
		return nil, err
	}
	return getCustomerContext(ctx, authContext, true, true)
}

func GetCustomerId(ctx context.Context) (customerId string, err error) {
	isLogin, customerId, err := GetAutoCustomerId(ctx)
	if err != nil {
		return "", err
	}
	if !isLogin {
		return "", xerror.NewUnauthorized("no login")
	}
	return customerId, nil
}

func GetAutoCustomerId(ctx context.Context) (bool, string, error) {
	authContext, err := getCustomerAuthContext(ctx)
	if err != nil {
		if xerror.IsUnauthorized(err) {
			return false, "", nil
		}
		return false, "", err
	}
	return true, authContext.CustomerId, nil
}

func getAutoCustomerContext(ctx context.Context, verificationHeader bool) (bool, *CustomerContext, error) {
	authContext, err := getCustomerAuthContext(ctx)
	if err != nil {
		if xerror.IsUnauthorized(err) {
			merchantContext, err := getCustomerContext(ctx, nil, verificationHeader, false)
			return false, merchantContext, err
		}
		return false, nil, err
	}
	merchantContext, err := getCustomerContext(ctx, authContext, verificationHeader, false)
	return true, merchantContext, err
}
func GetAutoCustomerContext(ctx context.Context) (bool, *CustomerContext, error) {
	return getAutoCustomerContext(ctx, true)
}
