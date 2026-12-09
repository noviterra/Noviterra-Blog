package middleware

import (
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"net/http"
	"strings"

	"github.com/zeromicro/go-zero/rest"
)

type identityRepository interface {
	GetUserAccountStatus(ctx context.Context, id string) (int, error)
	GetUserRole(ctx context.Context, id string) (int, error)
	CheckIDExists(ctx context.Context, id string) (bool, error)
}

type authMiddlewareCtxData interface {
	SetUserLoginStatus(ctx context.Context, isLogin bool) context.Context
	StoreUserIDInContext(ctx context.Context, userID string) context.Context
	StoreUserRoleInContext(ctx context.Context, userRole int) context.Context
}

type authMiddlewareAuthorization interface {
	ParseAccessToken(tokenStr string) (*jwtauth.UserClaims, error)
}

type AuthMiddleware struct {
	authorization authMiddlewareAuthorization
	identityRepo  identityRepository
	ctxdata       authMiddlewareCtxData
}

func NewAuthMiddleware(authorization authMiddlewareAuthorization,
	identityRepo identityRepository, ctxdata authMiddlewareCtxData) *AuthMiddleware {
	return &AuthMiddleware{
		authorization: authorization,
		identityRepo:  identityRepo,
		ctxdata:       ctxdata,
	}
}

func (am *AuthMiddleware) JwtAuthMiddleware() rest.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			// 从请求头中获取Token
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.WriteHTTPError(ctx, w, errcode.Unauthorized, errcode.AccessTokenInvalid, "请先登录账号")
				return
			}

			// 校验格式 Bearer <token>
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
				response.WriteHTTPError(ctx, w, errcode.Unauthorized, errcode.AccessTokenInvalid, "无效的身份凭证")
				return
			}
			tokenStr := parts[1]

			// 解析Token--AccessToken
			claim, err := am.authorization.ParseAccessToken(tokenStr)
			if err != nil {
				response.WriteHTTPError(ctx, w, errcode.Unauthorized, errcode.AccessTokenInvalid, "无效或已过期的身份凭证")
				return
			}
			if claim.ID == "" {
				response.WriteHTTPError(ctx, w, errcode.Unauthorized, errcode.AccessTokenInvalid, "无效的身份凭证")
				return
			}

			// 用户信息获取与校验
			idExist, err := am.identityRepo.CheckIDExists(ctx, claim.ID)
			if err != nil {
				response.WriteHTTPError(ctx, w, errcode.InternalError, errcode.GetAuthInfoFail, "账号校验失败")
				return
			}
			if !idExist {
				response.WriteHTTPError(ctx, w, errcode.Unauthorized, errcode.AccessTokenInvalid, "账号不可用")
				return
			}
			status, err := am.identityRepo.GetUserAccountStatus(ctx, claim.ID)
			if err != nil {
				response.WriteHTTPError(ctx, w, errcode.InternalError, errcode.GetAuthInfoFail, "账号校验失败")
				return
			}
			if status != 0 {
				response.WriteHTTPError(ctx, w, errcode.Forbidden, errcode.AccountDisabled, "账号已被封禁")
				return
			}
			role, err := am.identityRepo.GetUserRole(ctx, claim.ID)
			if err != nil {
				response.WriteHTTPError(ctx, w, errcode.InternalError, errcode.GetAuthInfoFail, "账号校验失败")
				return
			}

			// 写入context中
			ctx = am.ctxdata.StoreUserIDInContext(ctx, claim.ID)
			ctx = am.ctxdata.StoreUserRoleInContext(ctx, role)
			next(w, r.WithContext(ctx))
		}
	}
}

// OptionalJwtAuthMiddleware 保留游客访问，同时校验传入的 Bearer Token。
func (am *AuthMiddleware) OptionalJwtAuthMiddleware() rest.Middleware {
	return (&HasAuthTokenMiddleware{
		ctxdata:            am.ctxdata,
		authorization:      am.authorization,
		identityRepository: am.identityRepo,
	}).HasAuthToken()
}
