package xauth

import (
	"context"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xheader"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
)

var _ xconstant.Operator = (*AdminContext)(nil)

func ScopeAllKey(cityId string) string {
	return fmt.Sprintf("ALL-%s", cityId)
}

// func InitAdminOperatorContext() {
// 	xlog.InitOperatorContext(adminOperatorContext)
// }

func adminOperatorContext(ctx context.Context) xconstant.Operator {
	login, u, err := getAutoAdminContext(ctx, false)
	if err != nil {
		return nil
	}
	if !login {
		return nil
	}
	return u
}

type AdminContext struct {
	cityId    string
	adminId   string
	adminName string
	Scopes    []string
}

func (m *AdminContext) CityId() string {
	return m.cityId
}

func (m *AdminContext) GetAdminId() string {
	return m.adminId
}
func (m *AdminContext) GetAdminName() string {
	return m.adminName
}
func (m *AdminContext) HasScopeAll() bool {
	if len(m.Scopes) == 0 {
		return false
	}
	scopeAllKey := ScopeAllKey(m.cityId)
	for _, scope := range m.Scopes {
		if scope == scopeAllKey {
			return true
		}
	}

	return false
}
func (m *AdminContext) GetScopes() []string {
	return m.Scopes
}
func (m *AdminContext) GetOperatorId() string {
	return m.adminId
}

func (m *AdminContext) GetOperatorName() string {
	return m.adminName
}
func (m *AdminContext) GetOperatorType() xconstant.OperatorType {
	return xconstant.OperatorTypeAdmin
}

func (m *AdminContext) GetOperatorFixMetadataKvs() map[string]string {
	return map[string]string{}
}
func (m *AdminContext) AddAuditLog(ctx context.Context, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) error {
	return xlog.AddAuditLogOperator(ctx, xlog.OrderingLogTag, xlog.OrderingLogApplicationId, m, logType, dataId, payload, metadata)
}

func (m *AdminContext) AddAuditLogErrPrint(ctx context.Context, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) {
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

func getAdminContext(ctx context.Context, iamUserId string, verificationHeader bool) (*AdminContext, error) {
	cityId := xmeta.CityId(ctx)
	iamScopeId := xmeta.OtherWithMetaKey(ctx, xheader.IamScopeId)
	if cityId != iamScopeId {
		return nil, xerror.NewBadRequest("MetaKey city error")
	}
	if verificationHeader && len(cityId) == 0 && len(iamScopeId) == 0 {
		return nil, xerror.NewBadRequest("MetaKey city not found")
	}

	iamUserName := GIamUserNameFromContext(ctx)
	iamScopes := GIamScopesFromContext(ctx)

	return &AdminContext{
		cityId:    cityId,
		adminId:   iamUserId,
		adminName: iamUserName,
		Scopes:    iamScopes,
	}, nil
}
func GetAdminContext(ctx context.Context) (*AdminContext, error) {
	if xenv.Local() {
		return &AdminContext{
			cityId:    "MY-Default",
			adminId:   "1",
			adminName: "local",
			Scopes:    []string{ScopeAllKey("MY-Default")},
		}, nil
	}

	iamUserId, err := GIamUserIdFromContext(ctx)
	if err != nil {
		return nil, err
	}

	return getAdminContext(ctx, iamUserId, true)
}
func getAutoAdminContext(ctx context.Context, verificationHeader bool) (bool, *AdminContext, error) {
	iamUserId, err := GIamUserIdFromContext(ctx)
	if err != nil {
		if xerror.IsUnauthorized(err) {
			adminContext, err := getAdminContext(ctx, iamUserId, verificationHeader)
			return false, adminContext, err
		}
		return false, nil, err
	}
	adminContext, err := getAdminContext(ctx, iamUserId, verificationHeader)
	return true, adminContext, err
}
func GetAutoAdminContext(ctx context.Context) (bool, *AdminContext, error) {
	return getAutoAdminContext(ctx, true)
}
