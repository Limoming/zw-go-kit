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

var _ xconstant.Operator = (*MerchantAdminPlusContext)(nil)

func merchantAdminPlusOperatorContext(ctx context.Context) xconstant.Operator {
	login, u, err := getAutoMerchantAdminPlusContext(ctx, false)
	if err != nil {
		return nil
	}
	if !login {
		return nil
	}
	return u
}

type MerchantAdminPlusRefreshAuthContext struct {
	Op            string                      `json:"op"`
	LoginType     MerchantLoginType           `json:"loginType,omitempty"`
	ManagerId     string                      `json:"managerId,omitempty"`
	ManagerPlusId string                      `json:"managerPlusId,omitempty"`
	AdminInfo     *MerchantAdminPlusAdminInfo `json:"adminInfo,omitempty"`
}

type MerchantAdminPlusAdminInfo struct {
	AdminId   string `json:"adminId,omitempty"`
	AdminName string `json:"adminName,omitempty"`
}

type MerchantAdminPlusManagerInfo struct {
	ManagerId   string `json:"managerId,omitempty"`
	ManagerName string `json:"managerName,omitempty"`
}

type MerchantAdminPlusManagerPlusInfo struct {
	ManagerPlusId   string `json:"managerPlusId,omitempty"`
	ManagerPlusName string `json:"managerPlusName,omitempty"`
}

type MerchantAdminPlusAuthContext struct {
	Op          string                        `json:"op"`
	LoginType   MerchantLoginType             `json:"loginType,omitempty"`
	ManagerInfo *MerchantAdminPlusManagerInfo `json:"managerInfo,omitempty"`
	AdminInfo   *MerchantAdminPlusAdminInfo   `json:"adminInfo,omitempty" `
}

type MerchantAdminPlusContext struct {
	cityId      string
	authContext *MerchantAdminPlusAuthContext
}

func (m *MerchantAdminPlusContext) CityId() string {
	return m.cityId
}
func (m *MerchantAdminPlusContext) ManagerId() string {
	return m.authContext.ManagerInfo.ManagerId
}
func (m *MerchantAdminPlusContext) Role() MerchantRole {
	return m.CheckMerchantRole()
}
func (m *MerchantAdminPlusContext) GetOperator() string {
	if m.authContext.LoginType == MerchantLoginTypeAdmin {
		return fmt.Sprintf("%s:%s", MerchantLoginTypeAdminAbbr, m.authContext.AdminInfo.AdminId)
	}
	if m.authContext.LoginType == MerchantLoginTypeManagerPlus {
		return fmt.Sprintf("%s:%s", MerchantLoginTypeManagerPlusAbbr, m.authContext.ManagerInfo.ManagerId)
	}

	return fmt.Sprintf("N:%s", m.authContext.LoginType)
}
func (m *MerchantAdminPlusContext) GetManagerId() (bool, string) {
	if m.authContext.LoginType == MerchantLoginTypeManagerPlus {
		return true, m.authContext.ManagerInfo.ManagerId
	}

	return false, ""
}

func (m *MerchantAdminPlusContext) CheckMerchantRole() MerchantRole {
	if m.authContext.LoginType == MerchantLoginTypeAdmin {
		return MerchantRoleAdmin
	}
	return MerchantRoleMaster
}

func (m *MerchantAdminPlusContext) GetOperatorId() string {
	if m.authContext.LoginType == MerchantLoginTypeAdmin {
		return m.authContext.AdminInfo.AdminId
	} else if m.authContext.LoginType == MerchantLoginTypeManagerPlus {
		return m.authContext.ManagerInfo.ManagerId
	}

	return xconstant.OperatorTypeSystemOperatorId
}
func (m *MerchantAdminPlusContext) GetOperatorName() string {
	if m.authContext.LoginType == MerchantLoginTypeAdmin {
		return m.authContext.AdminInfo.AdminName
	} else if m.authContext.LoginType == MerchantLoginTypeManagerPlus {
		return m.authContext.ManagerInfo.ManagerName
	}
	return "系统"
}
func (m *MerchantAdminPlusContext) GetOperatorType() xconstant.OperatorType {
	if m.authContext.LoginType == MerchantLoginTypeAdmin {
		return xconstant.OperatorTypeAdmin
	} else if m.authContext.LoginType == MerchantLoginTypeManagerPlus {
		return xconstant.OperatorTypeMerchantPlus
	}
	return xconstant.OperatorTypeSystem
}
func (m *MerchantAdminPlusContext) GetOperatorFixMetadataKvs() map[string]string {
	return map[string]string{"ManagerId": m.ManagerId()}
}
func (m *MerchantAdminPlusContext) AddAuditLog(ctx context.Context, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) error {
	return xlog.AddAuditLogOperator(ctx, xlog.OrderingLogTag, xlog.OrderingLogApplicationId, m, logType, dataId, payload, metadata)
}

func (m *MerchantAdminPlusContext) AddAuditLogErrPrint(ctx context.Context, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) {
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

func getMerchantAdminPlusContext(ctx context.Context, authContext *MerchantAdminPlusAuthContext, verificationHeader bool) (*MerchantAdminPlusContext, error) {
	cityId := xmeta.CityId(ctx)
	if verificationHeader && len(cityId) == 0 {
		return nil, xerror.NewBadRequest("MetaKey city not found")
	}

	return &MerchantAdminPlusContext{
		authContext: authContext,
		cityId:      cityId,
	}, nil
}
func getAutoMerchantAdminPlusContext(ctx context.Context, verificationHeader bool) (bool, *MerchantAdminPlusContext, error) {
	authContext, err := getMerchantAdminPlusAuthContext(ctx)
	if err != nil {
		if xerror.IsUnauthorized(err) {
			merchantContext, err := getMerchantAdminPlusContext(ctx, nil, verificationHeader)
			return false, merchantContext, err
		}
		return false, nil, err
	}
	merchantContext, err := getMerchantAdminPlusContext(ctx, authContext, verificationHeader)
	return true, merchantContext, err
}
func getMerchantAdminPlusAuthContext(ctx context.Context) (*MerchantAdminPlusAuthContext, error) {
	authContextStore, err := xstore.LoadNotOkDefault(ctx, storeMerchantAdminPlusAuthContextKey, func(ctx context.Context) (interface{}, error) {
		var authContext MerchantAdminPlusAuthContext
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
		if authContext, ok := authContextStore.(*MerchantAdminPlusAuthContext); ok {
			return authContext, nil
		}
	}
	return nil, xerror.NewUnauthorized("no login")
}

func GetMerchantAdminPlusContext(ctx context.Context) (*MerchantAdminPlusContext, error) {
	authContext, err := getMerchantAdminPlusAuthContext(ctx)
	if err != nil {
		return nil, err
	}
	return getMerchantAdminPlusContext(ctx, authContext, true)
}

func GetAutoMerchantAdminPlusContext(ctx context.Context) (bool, *MerchantAdminPlusContext, error) {
	return getAutoMerchantAdminPlusContext(ctx, true)
}
