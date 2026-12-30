package api

import (
	"strings"

	types "Noviterra/server/api/dto/identity"
	"Noviterra/server/api/response"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/identity/types/identityrpc"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"google.golang.org/grpc/status"
)

type IdentityAPI struct {
	Base
	Client identityrpc.IdentityServiceClient
}

func (idAPI *IdentityAPI) ForgetPassword(c *gin.Context) {
	req := new(types.ForgetPasswordRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			idAPI.Error("重置密码：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, identityFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		idAPI.Error("重置密码：参数校验失败")

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	ctx := idAPI.userContext(c, req.ID)

	rep, err := idAPI.Client.ForgetPassword(ctx, &identityrpc.ForgetPasswordRequest{
		ID:               req.ID,
		Email:            req.Email,
		VerificationCode: req.VerificationCode,
		NewPassword:      req.NewPassword,
		VerifPassword:    req.VerifPassowrd,
	})
	if err != nil {
		idAPI.Error("重置密码：RPC 调用失败",
			zap.Any("rpc", "ForgetPassword"),
			zap.Any("user-id", req.ID),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Code != 0 {
		idAPI.Error("重置密码：RPC 返回业务失败",
			zap.Any("rpc", "ForgetPassword"),
			zap.Any("user-id", req.ID),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, errcode.InvalidParam, int(rep.Code))
		return
	}

	idAPI.Info("重置密码成功",
		zap.Any("user-id", req.ID),
	)

	response.Success(c, "密码重置成功！")
}

func (idAPI *IdentityAPI) LoginByEmail(c *gin.Context) {
	req := new(types.LoginByEmailRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			idAPI.Error("邮箱登录：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.FailLogin(c, identityFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		idAPI.Error("邮箱登录：参数校验失败")

		response.FailLogin(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	ctx := idAPI.publicContext(c)

	rep, err := idAPI.Client.LoginByEmail(ctx, &identityrpc.LoginByEmailRequest{
		Email:            req.Email,
		VerificationCode: req.VerificationCode,
	})

	if err != nil {
		idAPI.Error("邮箱登录：RPC 调用失败",
			zap.Any("rpc", "LoginByEmail"),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.FailLogin(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.GetResp() == nil || (rep.Resp.Code == errcode.Success && rep.Token == nil) {
		response.FailLogin(c, "登录服务暂不可用", errcode.BadGateway, errcode.Failed)
		return
	}

	if rep.Resp.Code != errcode.Success {
		response.FailLogin(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	response.Login(c, rep)
}

func (idAPI *IdentityAPI) LoginByID(c *gin.Context) {
	req := new(types.LoginByIDRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			idAPI.Error("账号登录：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.FailLogin(c, identityFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		idAPI.Error("账号登录：参数校验失败")

		response.FailLogin(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	ctx := idAPI.publicContext(c)

	rep, err := idAPI.Client.LoginByID(ctx, &identityrpc.LoginByIDRequest{
		ID:       req.ID,
		Password: req.Password,
	})

	if err != nil {
		idAPI.Error("账号登录：RPC 调用失败",
			zap.Any("rpc", "LoginByID"),
			zap.Any("user-id", req.ID),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.FailLogin(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.GetResp() == nil || (rep.Resp.Code == errcode.Success && rep.Token == nil) {
		response.FailLogin(c, "登录服务暂不可用", errcode.BadGateway, errcode.Failed)
		return
	}

	if rep.Resp.Code != errcode.Success {
		response.FailLogin(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	response.Login(c, rep)
}

func (idAPI *IdentityAPI) Logout(c *gin.Context) {
	req := new(types.LogoutRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if check.Struct(req) != nil {
		response.Status(c, "Refresh Token 无效", errcode.InvalidParam, errcode.RefreshTokenInvalid)
		return
	}

	ctx := idAPI.publicContext(c)

	rep, err := idAPI.Client.Logout(ctx, &identityrpc.LogoutRequest{
		RefreshToken: req.RefreshToken,
	})

	response.Logout(c, rep, err)
}

func (idAPI *IdentityAPI) LogoutAll(c *gin.Context) {
	req := new(types.LogoutAllRequest)
	if err := c.ShouldBindHeader(req); err != nil {
		response.BadRequest(c)
		return
	}

	parts := strings.Fields(req.Authorization)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || len(parts[1]) > 1024 {
		response.Status(c, "请提供有效的 Bearer Access Token", errcode.Unauthorized, errcode.RevokeTokenFail)
		return
	}

	ctx := idAPI.publicContext(c)

	rep, err := idAPI.Client.LogoutAll(ctx, &identityrpc.LogoutAllRequest{
		AccessToken: parts[1],
	})

	response.Logout(c, rep, err)
}

func (idAPI *IdentityAPI) Register(c *gin.Context) {
	req := new(types.RegisterRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	// 校验请求参数
	if err := check.Struct(req); err != nil {
		// 解析错误类型
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			idAPI.Error("注册账号：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, identityFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		idAPI.Error("注册账号：参数校验失败")

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	ctx := idAPI.publicContext(c)

	rep, err := idAPI.Client.Register(ctx, &identityrpc.RegisterRequest{
		ID:               req.ID,
		Password:         req.Password,
		Email:            req.Email,
		VerifPassword:    req.VerifPassword,
		VerificationCode: req.VerificationCode,
	})

	if err != nil {
		idAPI.Error("注册账号：RPC 调用失败",
			zap.Any("rpc", "Register"),
			zap.Any("user-id", req.ID),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Code != 0 {
		idAPI.Error("注册账号：RPC 返回业务失败",
			zap.Any("rpc", "Register"),
			zap.Any("user-id", req.ID),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, int(rep.Status), int(rep.Code))
		return
	}

	idAPI.Info("注册账号成功",
		zap.Any("user-id", req.ID),
	)

	response.Success(c, "账号注册成功！")
}

func (idAPI *IdentityAPI) RefreshAccessToken(c *gin.Context) {
	req := new(types.RefreshAccessTokenRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			idAPI.Error("刷新访问令牌：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.FailRefreshAccessToken(c, identityFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		idAPI.Error("刷新访问令牌：参数校验失败")

		response.FailRefreshAccessToken(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	ctx := idAPI.publicContext(c)

	// 根据RefreshToken刷新AccessToken RefreshToken也刷新
	rep, err := idAPI.Client.RefreshAccessToken(ctx, &identityrpc.RefreshAccessTokenARequest{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		idAPI.Error("刷新访问令牌：RPC 调用失败",
			zap.Any("rpc", "RefreshAccessToken"),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.FailRefreshAccessToken(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Resp.Code != 0 {
		idAPI.Error("刷新访问令牌：RPC 返回业务失败",
			zap.Any("rpc", "RefreshAccessToken"),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.FailRefreshAccessToken(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	idAPI.Info("刷新访问令牌成功")

	response.RefreshAccessToken(c, rep)
}
