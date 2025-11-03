package xauth

import (
	"context"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/internal/xstore"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
)

var _ xconstant.Operator = (*MerchantAppContext)(nil)

// func InitMerchantAppOperatorContext() {
// 	xlog.InitOperatorContext(merchantAppOperatorContext)
// }

func merchantAppOperatorContext(ctx context.Context) xconstant.Operator {
	login, u, err := getAutoMerchantAppContext(ctx, false)
	if err != nil {
		return nil
	}
	if !login {
		return nil
	}
	return u
}

type MerchantAppRefreshAuthContext struct {
	Op                       string            `json:"op"`
	Sso                      string            `json:"sso"`
	LoginType                MerchantLoginType `json:"loginType,omitempty"`
	ManagerId                string            `json:"managerId,omitempty"`
	ManagerPasswordVerifyKey string            `json:"managerPasswordVerifyKey,omitempty"`
}

type MerchantAppMerchantInfo struct {
	MerchantId string       `json:"merchantId,omitempty"`
	Role       MerchantRole `json:"role,omitempty"`
}

type MerchantAppManagerInfo struct {
	Merchants      []*MerchantAppMerchantInfo `json:"merchants,omitempty"`
	ManagerId      string                     `json:"managerId,omitempty"`
	ManagerName    string                     `json:"managerName,omitempty"`
	MainMerchantId string                     `json:"mainMerchantId,omitempty"`
}
type MerchantAppAuthContext struct {
	Op                       string                  `json:"op"`
	Sso                      string                  `json:"sso"`
	LoginType                MerchantLoginType       `json:"loginType,omitempty"`
	ManagerInfo              *MerchantAppManagerInfo `json:"managerInfo,omitempty"`
	ManagerPasswordVerifyKey string                  `json:"managerPasswordVerifyKey,omitempty"`
}

type MerchantAppContext struct {
	cityId         string
	mainMerchantId string

	authContext *MerchantAppAuthContext
}

func (m *MerchantAppContext) SSO() string {
	if m.authContext != nil {
		return m.authContext.Sso
	}
	return ""
}
func (m *MerchantAppContext) ManagerPasswordVerifyKey() string {
	if m.authContext != nil {
		return m.authContext.ManagerPasswordVerifyKey
	}
	return ""
}
func (m *MerchantAppContext) CityId() string {
	return m.cityId
}
func (m *MerchantAppContext) MainMerchantId() string {
	return m.mainMerchantId
}

func (m *MerchantAppContext) Role() MerchantRole {
	return m.CheckMerchantRole(m.MainMerchantId())
}
func (m *MerchantAppContext) GetManagerName() string {
	return m.authContext.ManagerInfo.ManagerName
}
func (m *MerchantAppContext) GetOperator() string {
	if m.authContext.LoginType == MerchantLoginTypeManager {
		return fmt.Sprintf("%s:%s", MerchantLoginTypeManagerAbbr, m.authContext.ManagerInfo.ManagerId)
	}
	return fmt.Sprintf("N:%s", m.authContext.LoginType)
}
func (m *MerchantAppContext) GetManagerId() (bool, string) {
	if m.authContext.LoginType == MerchantLoginTypeManager {
		return true, m.authContext.ManagerInfo.ManagerId
	}

	return false, ""
}

func (m *MerchantAppContext) CheckMerchantRole(merchantId string) MerchantRole {
	if m.authContext.LoginType == MerchantLoginTypeManager {

		for _, merchantInfo := range m.authContext.ManagerInfo.Merchants {
			if merchantInfo.MerchantId == merchantId {
				return merchantInfo.Role
			}
		}
		return MerchantRoleStaff
	}
	return MerchantRoleStaff
}

func (m *MerchantAppContext) GetOperatorId() string {
	if m.authContext.LoginType == MerchantLoginTypeManager {
		return m.authContext.ManagerInfo.ManagerId
	}
	return xconstant.OperatorTypeSystemOperatorId
}
func (m *MerchantAppContext) GetOperatorName() string {
	if m.authContext.LoginType == MerchantLoginTypeManager {
		return m.authContext.ManagerInfo.ManagerName
	}
	return "系统"
}
func (m *MerchantAppContext) GetOperatorType() xconstant.OperatorType {
	if m.authContext.LoginType == MerchantLoginTypeManager {
		return xconstant.OperatorTypeMerchant
	}
	return xconstant.OperatorTypeSystem
}
func (m *MerchantAppContext) GetOperatorFixMetadataKvs() map[string]string {
	return map[string]string{"MerchantId": m.MainMerchantId()}
}
func (m *MerchantAppContext) AddAuditLog(ctx context.Context, merchantId string, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) error {
	return xlog.AddAuditLogOperator(ctx, xlog.OrderingLogTag, xlog.OrderingLogApplicationId, m, logType, dataId, payload, xlog.MergeMetadata(map[string]string{"MerchantId": merchantId}, metadata))
}

func (m *MerchantAppContext) AddAuditLogErrPrint(ctx context.Context, merchantId string, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) {
	if err := m.AddAuditLog(ctx, merchantId, logType, dataId, payload, metadata); err != nil {
		xlog.Log().Errorw(ctx, xlog.MergeMetadata(map[string]string{
			"logFunction": logType.FuncId(),
			"logType":     logType.Id(),
			"dataId":      dataId,
			"msg":         payload,
			"CityId":      m.CityId(),
		}, metadata))
	}
}

func getMerchantAppContext(ctx context.Context, authContext *MerchantAppAuthContext, verificationHeader bool) (*MerchantAppContext, error) {
	cityId := xmeta.CityId(ctx)
	if verificationHeader && len(cityId) == 0 {
		return nil, xerror.NewBadRequest("MetaKey city not found")
	}
	if authContext == nil {
		return &MerchantAppContext{
			authContext:    nil,
			cityId:         cityId,
			mainMerchantId: "",
		}, nil
	}
	if authContext.ManagerInfo == nil {
		return &MerchantAppContext{
			authContext:    authContext,
			cityId:         cityId,
			mainMerchantId: "",
		}, nil
	}
	return &MerchantAppContext{
		authContext:    authContext,
		cityId:         cityId,
		mainMerchantId: authContext.ManagerInfo.MainMerchantId,
	}, nil
}

func getAutoMerchantAppContext(ctx context.Context, verificationHeader bool) (bool, *MerchantAppContext, error) {
	authContext, err := getMerchantAppAuthContext(ctx)
	if err != nil {
		if xerror.IsUnauthorized(err) {
			merchantContext, err := getMerchantAppContext(ctx, nil, verificationHeader)
			return false, merchantContext, err
		}
		return false, nil, err
	}
	merchantContext, err := getMerchantAppContext(ctx, authContext, verificationHeader)
	return true, merchantContext, err
}

func getMerchantAppAuthContext(ctx context.Context) (*MerchantAppAuthContext, error) {
	authContextStore, err := xstore.LoadNotOkDefault(ctx, storeMerchantAppAuthContextKey, func(ctx context.Context) (interface{}, error) {
		var authContext MerchantAppAuthContext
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
		if authContext, ok := authContextStore.(*MerchantAppAuthContext); ok {
			return authContext, nil
		}
	}
	return nil, xerror.NewUnauthorized("no login")
}

func GetMerchantAppContext(ctx context.Context) (*MerchantAppContext, error) {
	authContext, err := getMerchantAppAuthContext(ctx)
	if err != nil {
		return nil, err
	}
	return getMerchantAppContext(ctx, authContext, true)
}
func GetAutoMerchantAppContext(ctx context.Context) (bool, *MerchantAppContext, error) {
	return getAutoMerchantAppContext(ctx, true)
}
func GetAutoMerchantAppAuthContext(ctx context.Context) (bool, *MerchantAppAuthContext, error) {
	authContext, err := getMerchantAppAuthContext(ctx)
	if err != nil {
		if xerror.IsUnauthorized(err) {
			return false, nil, nil
		}
		return false, nil, err
	}
	return true, authContext, nil
}
