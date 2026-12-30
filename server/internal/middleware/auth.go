package middleware

import (
	"context"
	"strings"

	"Noviterra/server/api/response"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/identity/types/identityrpc"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type TokenParser interface {
	ParseAccessToken(string) (*jwtauth.UserClaims, error)
}

type AccountReader interface {
	GetAccountState(context.Context, *identityrpc.GetAccountStateRequest, ...grpc.CallOption) (*identityrpc.GetAccountStateResponse, error)
}

type Auth struct {
	Parser       TokenParser
	Accounts     AccountReader
	ServiceToken string
	Data         *ctxdata.CtxData
}

// Optional routes still validate a supplied token. Failed checks keep the caller anonymous.
func (a Auth) Handler(optional bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := a.Data.SetUserLoginStatus(c.Request.Context(), false)
		reject := func(status, code int, msg string) {
			if optional {
				c.Request = c.Request.WithContext(ctx)
				c.Next()
				return
			}

			response.Abort(c, status, code, msg)
		}

		header := c.GetHeader("Authorization")
		if header == "" {
			reject(errcode.Unauthorized, errcode.AccessTokenInvalid, "请先登录账号")
			return
		}

		scheme, token, ok := strings.Cut(header, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") {
			reject(errcode.Unauthorized, errcode.AccessTokenInvalid, "无效的身份凭证")
			return
		}

		claim, err := a.Parser.ParseAccessToken(token)
		if err != nil || claim == nil || claim.ID == "" {
			reject(errcode.Unauthorized, errcode.AccessTokenInvalid, "无效或已过期的身份凭证")
			return
		}

		authCtx := metadata.AppendToOutgoingContext(ctx, "service-token", a.ServiceToken, "user-id", claim.ID)
		state, err := a.Accounts.GetAccountState(authCtx, &identityrpc.GetAccountStateRequest{})
		if err != nil || state == nil {
			reject(errcode.InternalError, errcode.GetAuthInfoFail, "账号校验失败")
			return
		}

		if !state.Exists {
			reject(errcode.Unauthorized, errcode.AccessTokenInvalid, "账号不可用")
			return
		}

		if state.Disabled {
			reject(errcode.Forbidden, errcode.AccountDisabled, "账号已被封禁")
			return
		}

		ctx = a.Data.StoreUserIDInContext(ctx, claim.ID)
		ctx = a.Data.StoreUserRoleInContext(ctx, int(state.Role))
		c.Request = c.Request.WithContext(a.Data.SetUserLoginStatus(ctx, true))
		c.Next()
	}
}
