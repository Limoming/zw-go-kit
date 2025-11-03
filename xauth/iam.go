package xauth

import (
	"context"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xheader"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
)

var _ xconstant.Operator = (*IamUserInfo)(nil)

func InitIamOperatorContext() {
	xlog.InitOperatorContext(iamOperatorContext)
}
func iamOperatorContext(ctx context.Context) xconstant.Operator {
	u, err := GetIamUserInfo(ctx)
	if err != nil {
		return nil
	}
	return u
}

type IamUserInfo struct {
	UserId   string
	UserName string
	Scopes   []string
	ScopeId  string
}

func (m *IamUserInfo) GetUserId() string {
	return m.UserId
}
func (m *IamUserInfo) GetUserName() string {
	return m.UserName
}
func (m *IamUserInfo) GetOperatorId() string {
	return m.UserId
}

func (m *IamUserInfo) GetOperatorName() string {
	return m.UserName
}

func (m *IamUserInfo) GetOperatorType() xconstant.OperatorType {
	return xconstant.OperatorTypeAdmin
}

func (m *IamUserInfo) GetOperatorFixMetadataKvs() map[string]string {
	return map[string]string{"IamScopeId": m.ScopeId}
}
func (m *IamUserInfo) AddAuditLog(ctx context.Context, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) error {
	return xlog.AddAuditLogOperator(ctx, xlog.OrderingLogTag, xlog.OrderingLogApplicationId, m, logType, dataId, payload, metadata)
}

func (m *IamUserInfo) AddAuditLogErrPrint(ctx context.Context, logType *xlog.LogType, dataId string, payload string, metadata map[string]string) {
	if err := m.AddAuditLog(ctx, logType, dataId, payload, metadata); err != nil {
		xlog.Log().Errorw(ctx, xlog.MergeMetadata(map[string]string{
			"logFunction": logType.FuncId(),
			"logType":     logType.Id(),
			"dataId":      dataId,
			"msg":         payload,
			"IamScopeId":  m.ScopeId,
		}, metadata))
	}
}

func GetIamUserInfo(ctx context.Context) (*IamUserInfo, error) {
	iamUserId, err := GIamUserIdFromContext(ctx)
	if err != nil {
		return nil, err
	}
	iamUserName := GIamUserNameFromContext(ctx)
	iamScopes := GIamScopesFromContext(ctx)
	iamScopeId := xmeta.OtherWithMetaKey(ctx, xheader.IamScopeId)
	return &IamUserInfo{
		UserId:   iamUserId,
		UserName: iamUserName,
		Scopes:   iamScopes,
		ScopeId:  iamScopeId,
	}, nil
}
