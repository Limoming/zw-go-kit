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

var _ xconstant.Operator = (*MerchantAdminContext)(nil)

// func InitMerchantAdminOperatorContext() {
// 	xlog.InitOperatorContext(merchantAdminOperatorContext)
// }
func merchantAdminOperatorContext(ctx context.Context) xconstant.Operator {
	login, u, err := getAutoMerchantAdminContext(ctx, false)
	if err != nil {
		return nil
	}
	if !login {
		return nil
	}
	return u
}

type MerchantAdminRefreshAuthContext struct {
	Op                       string                  `json:"op"`
	LoginType                MerchantLoginType       `json:"loginType,omitempty"`
	ManagerId                string                  `json:"managerId,omitempty"`
	ManagerPasswordVerifyKey string                  `json:"managerPasswordVerifyKey,omitempty"`
	ManagerPlusId            string                  `json:"managerPlusId,omitempty"`
	AdminInfo                *MerchantAdminAdminInfo `json:"adminInfo,omitempty"`
}

type MerchantAdminMerchantInfo struct {
	MerchantId string       `json:"merchantId,omitempty"`
	Role       MerchantRole `json:"role,omitempty"`
}

type MerchantAdminAdminInfo struct {
	AdminId   string `json:"adminId,omitempty"`
	AdminName string `json:"adminName,omitempty"`
}

type MerchantAdminManagerInfo struct {
	Merchants                []*MerchantAdminMerchantInfo `json:"merchants,omitempty"`
	ManagerId                string                       `json:"managerId,omitempty"`
	ManagerName              string                       `json:"managerName,omitempty"`
	ManagerPasswordVerifyKey string                       `json:"managerPasswordVerifyKey,omitempty"`
}

type MerchantAdminManagerPlusInfo struct {
	Merchants       []*MerchantAdminMerchantInfo `json:"merchants,omitempty"`
	ManagerPlusId   string                       `json:"managerPlusId,omitempty"`
	ManagerPlusName string                       `json:"managerPlusName,omitempty"`
}

type MerchantAdminAuthContext struct {
	Op              string                        `json:"op"`
	LoginType       MerchantLoginType             `json:"loginType,omitempty"`
	ManagerInfo     *MerchantAdminManagerInfo     `json:"managerInfo,omitempty"`
	ManagerPlusInfo *MerchantAdminManagerPlusInfo `json:"managerPlusInfo,omitempty"`
	AdminInfo       *MerchantAdminAdminInfo       `json:"adminInfo,omitempty" `
}

type MerchantAdminContext struct {
	cityId     string
	merchantId string

	authContext *MerchantAdminAuthContext
}

func (m *MerchantAdminContext) CityId() string {
	return m.cityId
}
func (m *MerchantAdminContext) MerchantId() string {
	return m.merchantId
}
func (m *MerchantAdminContext) Role() MerchantRole {
	return m.CheckMerchantRole(m.MerchantId())
}
func (m *MerchantAdminContext) GetOperator() string {
	if m.authContext.LoginType == MerchantLoginTypeAdmin {
		return fmt.Sprintf("%s:%s", MerchantLoginTypeAdminAbbr, m.authContext.AdminInfo.AdminId)
	}
	if m.authContext.LoginType == MerchantLoginTypeManagerPlus {
		return fmt.Sprintf("%s:%s", MerchantLoginTypeManagerPlusAbbr, m.authContext.ManagerPlusInfo.ManagerPlusId)
	}
	if m.authContext.LoginType == MerchantLoginTypeManager {
		return fmt.Sprintf("%s:%s", MerchantLoginTypeManagerAbbr, m.authContext.ManagerInfo.ManagerId)
	}
	return fmt.Sprintf("N:%s", m.authContext.LoginType)
}
func (m *MerchantAdminContext) GetManagerId() (bool, string) {
	if m.authContext.LoginType == MerchantLoginTypeManager {
		return true, m.authContext.ManagerInfo.ManagerId
	}

	return false, ""
}

func (m *MerchantAdminContext) ManagerPasswordVerifyKey() (bool, string) {
	if m.authContext.LoginType == MerchantLoginTypeManager {
		return true, m.authContext.ManagerInfo.ManagerPasswordVerifyKey
	}
	return false, ""
}

func (m *MerchantAdminContext) CheckMerchantRole(merchantId string) MerchantRole {
	if m.authContext.LoginType == MerchantLoginTypeAdmin {
		return MerchantRoleAdmin
	}
	if m.authContext.LoginType == MerchantLoginTypeManagerPlus {
		for _, merchantInfo := range m.authContext.ManagerPlusInfo.Merchants {
			if merchantInfo.MerchantId == merchantId {
				return merchantInfo.Role
			}
		}
		return MerchantRoleStaff
	}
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

func (m *MerchantAdminContext) CheckMerchant(merchantId string) bool {
	if m.authContext.LoginType == MerchantLoginTypeAdmin {
		return true
	}
	if m.authContext.LoginType == MerchantLoginTypeManagerPlus {
		for _, merchantInfo := range m.authContext.ManagerPlusInfo.Merchants {
			if merchantInfo.MerchantId == merchantId {
				return true
			}
		}
		return false
	}
	if m.authContext.LoginType == MerchantLoginTypeManager {
		for _, merchantInfo := range m.authContext.ManagerInfo.Merchants {
			if merchantInfo.MerchantId == merchantId {
				return true
			}
		}
		return false
	}
	return false
}
func (m *MerchantAdminContext) GetOperatorId() string {
	if m.authContext.LoginType == MerchantLoginTypeManager {
		return m.authContext.ManagerInfo.ManagerId
	} else if m.authContext.LoginType == MerchantLoginTypeAdmin {
		return m.authContext.AdminInfo.AdminId
	} else if m.authContext.LoginType == MerchantLoginTypeManagerPlus {
		return m.authContext.ManagerPlusInfo.ManagerPlusId
	}
	return xconstant.OperatorTypeSystemOperatorId
}
func (m *MerchantAdminContext) GetOperatorName() string {
	if m.authContext.LoginType == MerchantLoginTypeManager {
		return m.authContext.ManagerInfo.ManagerName
	} else if m.authContext.LoginType == MerchantLoginTypeAdmin {
		return m.authContext.AdminInfo.AdminName
	} else if m.authContext.LoginType == MerchantLoginTypeManagerPlus {
		return m.authContext.ManagerPlusInfo.ManagerPlusName
	}
	return "系统"
}
func (m *MerchantAdminContext) GetOperatorType() xconstant.OperatorType {
	if m.authContext.LoginType == MerchantLoginTypeManager {
		return xconstant.OperatorTypeMerchant
	} else if m.authContext.LoginType == MerchantLoginTypeAdmin {
		return xconstant.OperatorTypeAdmin
	} else if m.authContext.LoginType == MerchantLoginTypeManagerPlus {
		return xconstant.OperatorTypeMerchantPlus
	}
	return xconstant.OperatorTypeSystem
}
func (m *MerchantAdminContext) GetOperatorFixMetadataKvs() map[string]string {
	return map[string]string{"MerchantId": m.MerchantId()}
}
func (m *MerchantAdminContext) AddAuditLog(ctx context.Context, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) error {
	return xlog.AddAuditLogOperator(ctx, xlog.OrderingLogTag, xlog.OrderingLogApplicationId, m, logType, dataId, payload, metadata)
}

func (m *MerchantAdminContext) AddAuditLogErrPrint(ctx context.Context, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) {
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

func getMerchantAdminContext(ctx context.Context, authContext *MerchantAdminAuthContext, verificationHeader bool) (*MerchantAdminContext, error) {
	merchantId := xmeta.Other(ctx, MetaKeyMerchantId)
	if verificationHeader && len(merchantId) == 0 {
		return nil, xerror.NewBadRequest("MetaKey merchantId not found")
	}
	cityId := xmeta.CityId(ctx)
	if verificationHeader && len(cityId) == 0 {
		return nil, xerror.NewBadRequest("MetaKey city not found")
	}

	return &MerchantAdminContext{
		authContext: authContext,
		cityId:      cityId,
		merchantId:  merchantId,
	}, nil
}
func getAutoMerchantAdminContext(ctx context.Context, verificationHeader bool) (bool, *MerchantAdminContext, error) {
	authContext, err := getMerchantAdminAuthContext(ctx)
	if err != nil {
		if xerror.IsUnauthorized(err) {
			merchantContext, err := getMerchantAdminContext(ctx, nil, verificationHeader)
			return false, merchantContext, err
		}
		return false, nil, err
	}
	merchantContext, err := getMerchantAdminContext(ctx, authContext, verificationHeader)
	return true, merchantContext, err
}
func getMerchantAdminAuthContext(ctx context.Context) (*MerchantAdminAuthContext, error) {
	authContextStore, err := xstore.LoadNotOkDefault(ctx, storeMerchantAdminAuthContextKey, func(ctx context.Context) (interface{}, error) {
		var authContext MerchantAdminAuthContext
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
		if authContext, ok := authContextStore.(*MerchantAdminAuthContext); ok {
			return authContext, nil
		}
	}
	return nil, xerror.NewUnauthorized("no login")
}

func GetMerchantAdminContext(ctx context.Context) (*MerchantAdminContext, error) {
	authContext, err := getMerchantAdminAuthContext(ctx)
	if err != nil {
		return nil, err
	}
	return getMerchantAdminContext(ctx, authContext, true)
}

func GetAutoMerchantAdminContext(ctx context.Context) (bool, *MerchantAdminContext, error) {
	return getAutoMerchantAdminContext(ctx, true)
}

func GetAutoMerchantAdminContextNotVerificationHeader(ctx context.Context) (bool, *MerchantAdminContext, error) {
	return getAutoMerchantAdminContext(ctx, false)
}

func GetAutoMerchantAdminAuthContext(ctx context.Context) (bool, *MerchantAdminAuthContext, error) {
	authContext, err := getMerchantAdminAuthContext(ctx)
	if err != nil {
		if xerror.IsUnauthorized(err) {
			return false, nil, nil
		}
		return false, nil, err
	}
	return true, authContext, nil
}
