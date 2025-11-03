package xauth

import (
	"context"
	"encoding/json"
	"github.com/infinitas-plus/zw-go-kit/internal/xstore"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xcontainer"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xheader"
	"github.com/infinitas-plus/zw-go-kit/xjwt"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"strings"
)

const (
	MetaKeyMerchantId = "merchantId"
)

type MerchantLoginType string

const (
	MerchantLoginTypeAdmin       MerchantLoginType = "Admin"
	MerchantLoginTypeManagerPlus MerchantLoginType = "ManagerPlus"
	MerchantLoginTypeManager     MerchantLoginType = "Manager"

	MerchantLoginTypeAdminAbbr       MerchantLoginType = "A"
	MerchantLoginTypeManagerPlusAbbr MerchantLoginType = "P"
	MerchantLoginTypeManagerAbbr     MerchantLoginType = "M"

	OpCustomer          = "Customer"
	OpDriver            = "Driver"
	OpMerchantAdmin     = "MerchantAdmin"
	OpMerchantAdminPlus = "MerchantAdminPlus"
	OpMerchantApp       = "MerchantApp"
)

type MerchantRole string

func (r MerchantRole) String() string {
	return string(r)
}

const (
	MerchantRoleOwner      MerchantRole = "Owner"      // 所有者
	MerchantRoleAdmin      MerchantRole = "Admin"      // 管理员
	MerchantRoleAccounting MerchantRole = "Accounting" // 财务
	MerchantRoleStaff      MerchantRole = "Staff"      // 收银员
	MerchantRoleOrderStaff MerchantRole = "OrderStaff" // 接单店员(跟收银员一样 只是菜单只能上下架)
	MerchantRoleMaster     MerchantRole = "Master"     // 大客户
)

const (
	storeKeyOp                           = "op"
	storeCustomerAuthContextKey          = "customerAuthContext"
	storeDriverAuthContextKey            = "driverAuthContext"
	storeMerchantAdminAuthContextKey     = "merchantAdminAuthContext"
	storeMerchantAdminPlusAuthContextKey = "merchantAdminPlusAuthContext"
	storeMerchantAppAuthContextKey       = "merchantAppAuthContext"
)

func init() {
	xlog.InitOperatorContext(authOperatorContext)
}

func authOperatorContext(ctx context.Context) xconstant.Operator {
	if len(xheader.ExtractHeader(ctx, xheader.GIamUserId)) > 0 {
		return iamOperatorContext(ctx)
	}

	payload := xheader.ExtractHeader(ctx, xheader.GAuthContextPayload)
	if len(payload) > 0 {

		op, ok := xstore.LoadOk(ctx, storeKeyOp)
		if !ok {
			var data map[string]interface{}
			if json.Unmarshal([]byte(payload), &data) == nil {
				if v, ok := data[storeKeyOp]; ok {
					op = v
				}
			}
			xstore.Store(ctx, storeKeyOp, op)
		}
		if op != nil {
			switch op.(string) {
			case OpCustomer:
				return customerOperatorContext(ctx)
			case OpDriver:
				return driverOperatorContext(ctx)
			case OpMerchantApp:
				return merchantAppOperatorContext(ctx)
			case OpMerchantAdmin:
				return merchantAdminOperatorContext(ctx)
			case OpMerchantAdminPlus:
				return merchantAdminPlusOperatorContext(ctx)
			}
		}
	}
	return nil
}

type ContextAuditLog interface {
}

func GIamUserIdFromContext(ctx context.Context) (string, error) {
	payload := xheader.ExtractHeader(ctx, xheader.GIamUserId)
	if len(payload) > 0 {
		return payload, nil
	}
	return "", xerror.NewUnauthorized("no login")
}
func GIamUserNameFromContext(ctx context.Context) string {
	return xheader.ExtractHeader(ctx, xheader.GIamUserName)
}
func GIamScopesFromContext(ctx context.Context) []string {
	return strings.Split(xheader.ExtractHeader(ctx, xheader.GIamScopes), ",")
}

func GAuthFromContextJson(ctx context.Context) (string, error) {
	payload := xheader.ExtractHeader(ctx, xheader.GAuthContextPayload)
	if len(payload) > 0 {
		return payload, nil
	}
	if xenv.Local() {
		tokenStr := xheader.Auth(ctx)
		if tokenStr != "" {
			_ = xcontainer.SimpleInvoke(func(jwt *xconfig.Jwt) {
				payload, _ = xjwt.DecodeJWTJson(tokenStr, jwt.Secret)
			})
			if len(payload) > 0 {
				return payload, nil
			}
		}
	}
	return "", xerror.NewUnauthorized("no login")
}

func GAuthFromContext(ctx context.Context, data interface{}) error {
	payloadJson, err := GAuthFromContextJson(ctx)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(payloadJson), data)
}
