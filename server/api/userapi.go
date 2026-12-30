package api

import (
	"net"
	"net/http"
	"strings"

	types "Noviterra/server/api/dto/user"
	"Noviterra/server/api/response"
	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/user/types/userrpc"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"google.golang.org/grpc/status"
)

type UserAPI struct {
	Base
	Client      userrpc.UserServiceClient
	ServerOwner string
}

func (u *UserAPI) BatchGetUserInfo(c *gin.Context) {
	req := new(types.BatchUserInfoRequest)
	if err := c.ShouldBindQuery(req); err != nil {
		response.BadRequest(c)
		return
	}

	// 管理员操作
	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			u.Error("批量查询用户信息：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.FailBatchUserInfo(c, userFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		u.Error("批量查询用户信息：无法解析参数校验错误，继续处理",
			zap.Any("error", err),
		)
	}

	id := u.CtxData.GetUserIDFromContext(c.Request.Context())
	role := u.CtxData.GetUserRoleFromContext(c.Request.Context())
	if role == -1 || id == "" {
		u.Error("批量查询用户信息：身份校验失败",
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
		)

		response.FailBatchUserInfo(c, "未登录，身份验证失败！", errcode.InvalidParam, errcode.Failed)
		return
	}

	if role < 1 {
		u.Error("批量查询用户信息：操作权限不足",
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
		)

		response.FailBatchUserInfo(c, "权限不足，无法查看用户信息！", errcode.InvalidParam, errcode.Failed)
		return
	}

	// 将用户信息与服务凭证注入到metadata中
	ctx := u.userContext(c, id)

	rep, err := u.Client.GetMoreUsersInfo(ctx, &userrpc.GetMoreUsersInfoRequest{
		Size: int32(req.Size),
		Page: int32(req.Page),
	})
	if err != nil {
		u.Error("批量查询用户信息：RPC 调用失败",
			zap.Any("rpc", "GetMoreUsersInfo"),
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
			zap.Any("page", req.Page),
			zap.Any("page-size", req.Size),
			zap.Any("error", err),
		)

		response.FailBatchUserInfo(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Resp.Code != 0 {
		u.Error("批量查询用户信息：RPC 返回业务失败",
			zap.Any("rpc", "GetMoreUsersInfo"),
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
			zap.Any("page", req.Page),
			zap.Any("page-size", req.Size),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.FailBatchUserInfo(c, rep.Resp.Message, errcode.InvalidParam, int(rep.Resp.Code))
		return
	}

	u.Info("批量查询用户信息成功",
		zap.Any("operator-id", id),
		zap.Any("operator-role", role),
		zap.Any("page", req.Page),
		zap.Any("page-size", req.Size),
	)

	response.BatchUserInfo(c, rep)
}

func (u *UserAPI) BlacklistUser(c *gin.Context) {
	req := new(types.BlacklistUserRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			u.Error("拉黑用户：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, userFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		u.Error("拉黑用户：参数校验失败",
			zap.Any("error", err),
		)

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	// 通过鉴权中间件 从上下文中获取操作人员的ID与身份
	id := u.CtxData.GetUserIDFromContext(c.Request.Context())
	role := u.CtxData.GetUserRoleFromContext(c.Request.Context())
	if role == -1 || id == "" {
		u.Error("拉黑用户：身份校验失败",
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
		)

		response.Fail(c, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	if role < 1 {
		u.Error("拉黑用户：操作权限不足",
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
			zap.Any("target-user-id", req.ID),
		)

		response.Fail(c, "权限不足，无法封禁用户！", errcode.Forbidden, errcode.Failed)
		return
	}

	// metadata数据
	ctx := u.userContext(c, id)

	rep, err := u.Client.BlackUser(ctx, &userrpc.BlackUserRequest{
		ID:       req.ID,
		Operator: id,
	})
	if err != nil {
		u.Error("拉黑用户：RPC 调用失败",
			zap.Any("rpc", "BlackUser"),
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
			zap.Any("target-user-id", req.ID),
			zap.Any("error", err),
		)

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Code != 0 {
		u.Error("拉黑用户：RPC 返回业务失败",
			zap.Any("rpc", "BlackUser"),
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
			zap.Any("target-user-id", req.ID),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, errcode.InvalidParam, int(rep.Code))
		return
	}

	u.Info("拉黑用户成功",
		zap.Any("operator-id", id),
		zap.Any("operator-role", role),
		zap.Any("target-user-id", req.ID),
	)

	response.Success(c, "用户拉黑成功！")
}

func (u *UserAPI) ChangePasswordByEmail(c *gin.Context) {
	req := new(types.ChangePasswordByEmailRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			u.Error("通过邮箱修改密码：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, userFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		u.Error("通过邮箱修改密码：参数校验失败")

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	id := u.CtxData.GetUserIDFromContext(c.Request.Context())
	if id == "" {
		u.Error("通过邮箱修改密码：身份校验失败")

		response.Fail(c, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	// 需保证请求用户与被操作用户是同一个 则传入id
	ctx := u.userContext(c, id)

	rep, err := u.Client.ChangeSelfPasswordByEmail(ctx, &userrpc.ChangePasswordByEmailRequest{
		ID:               id,
		Email:            req.Email,
		VerificationCode: req.VerificationCode,
		NewPassword:      req.NewPassword,
	})

	if err != nil {
		u.Error("通过邮箱修改密码：RPC 调用失败",
			zap.Any("rpc", "ChangeSelfPasswordByEmail"),
			zap.Any("user-id", id),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Code != 0 {
		u.Error("通过邮箱修改密码：RPC 返回业务失败",
			zap.Any("rpc", "ChangeSelfPasswordByEmail"),
			zap.Any("user-id", id),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, errcode.InvalidParam, errcode.Failed)
		return
	}

	u.Info("通过邮箱修改密码成功",
		zap.Any("user-id", id),
	)

	response.Success(c, "密码修改成功！")
}

func (u *UserAPI) ChangePasswordByID(c *gin.Context) {
	req := new(types.ChangePasswordByIDRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			u.Error("通过账号修改密码：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, userFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		u.Error("通过账号修改密码：参数校验失败")

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	id := u.CtxData.GetUserIDFromContext(c.Request.Context())
	if id == "" {
		u.Error("通过账号修改密码：身份校验失败")

		response.Fail(c, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	ctx := u.userContext(c, id)

	rep, err := u.Client.ChangeSelfPasswordByID(ctx, &userrpc.ChangePasswordRequest{
		ID:          id,
		OldPassword: req.OldPassword,
		NewPassword: req.NewPassword,
	})
	if err != nil {
		u.Error("通过账号修改密码：RPC 调用失败",
			zap.Any("rpc", "ChangeSelfPasswordByID"),
			zap.Any("user-id", id),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Code != 0 {
		u.Error("通过账号修改密码：RPC 返回业务失败",
			zap.Any("rpc", "ChangeSelfPasswordByID"),
			zap.Any("user-id", id),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, int(rep.Status), int(rep.Status))
		return
	}

	u.Info("通过账号修改密码成功",
		zap.Any("user-id", id),
	)

	response.Success(c, "密码修改成功！")
}

func (u *UserAPI) GetUserInfo(c *gin.Context) {
	ip := profileClientIP(c.Request)

	userID := strings.TrimSpace(u.CtxData.GetUserIDFromContext(c.Request.Context()))
	if userID == "" {
		u.Error("获取个人信息：身份校验失败")

		response.FailUserInfo(c, "未登录，身份验证失败！", errcode.Unauthorized, errcode.GetContextUserIDFail)
		return
	}

	// 注入服务凭证
	ctx := u.userContext(c, userID)

	rep, err := u.Client.GetSelfInfo(ctx, &userrpc.GetUserInfoRequest{
		ID:       userID,
		ClientIp: ip,
	})
	if err != nil {
		u.Error("获取个人信息：RPC 调用失败",
			zap.Any("rpc", "GetSelfInfo"),
			zap.Any("user-id", userID),
			zap.Any("error", err),
		)

		response.FailUserInfo(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.GetResp() == nil || (rep.GetResp().GetCode() == errcode.Success && rep.GetData().GetID() != userID) {
		u.Error("获取个人信息：RPC 返回用户信息异常", zap.Any("user-id", userID))

		response.FailUserInfo(c, "用户资料暂时不可用", errcode.BadGateway, errcode.GetUserInfoFail)
		return
	}

	if rep.Resp.Code != 0 {
		u.Error("获取个人信息：RPC 返回业务失败",
			zap.Any("rpc", "GetSelfInfo"),
			zap.Any("user-id", userID),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.FailUserInfo(c, rep.Resp.Message, errcode.InvalidParam, int(rep.Resp.Code))
		return
	}

	u.Info("获取个人信息成功",
		zap.Any("user-id", userID),
	)

	response.UserInfo(c, rep)
}

func (u *UserAPI) UnblacklistUser(c *gin.Context) {
	req := new(types.UnblacklistUserRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			u.Error("解封用户：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, userFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		u.Error("解封用户：参数校验失败",
			zap.Any("error", err),
		)

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	// 通过鉴权中间件 从上下文中获取操作人员的ID与身份
	id := u.CtxData.GetUserIDFromContext(c.Request.Context())
	role := u.CtxData.GetUserRoleFromContext(c.Request.Context())
	if role == -1 || id == "" {
		u.Error("解封用户：身份校验失败",
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
		)

		response.Fail(c, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	if role < 1 {
		u.Error("解封用户：操作权限不足",
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
			zap.Any("target-user-id", req.ID),
		)

		response.Fail(c, "权限不足，无法解封用户！", errcode.Unauthorized, errcode.Failed)
		return
	}

	ctx := u.userContext(c, id)

	rep, err := u.Client.UnBlackUser(ctx, &userrpc.UnBlackUserRequest{
		ID:       req.ID,
		Operator: id,
	})
	if err != nil {
		u.Error("解封用户：RPC 调用失败",
			zap.Any("rpc", "UnBlackUser"),
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
			zap.Any("target-user-id", req.ID),
			zap.Any("error", err),
		)

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Code != 0 {
		u.Error("解封用户：RPC 返回业务失败",
			zap.Any("rpc", "UnBlackUser"),
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
			zap.Any("target-user-id", req.ID),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, errcode.InvalidParam, int(rep.Code))
		return
	}

	u.Info("解封用户成功",
		zap.Any("operator-id", id),
		zap.Any("operator-role", role),
		zap.Any("target-user-id", req.ID),
	)

	response.Success(c, "用户解封成功！")
}

func (u *UserAPI) UpdateUserInfo(c *gin.Context) {
	req := new(types.UpdateUserInfoRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			u.Error("更新个人信息：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, userFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		u.Error("更新个人信息：参数校验失败",
			zap.Any("error", err),
		)

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	links := make([]*userrpc.SelfLink, 0, len(req.SelfLink))
	for _, item := range req.SelfLink {
		if err := validate.ValidateSelfLink(item.LinkName, item.Link); err != nil {
			response.Fail(c, err.Error(), errcode.InvalidParam, errcode.Failed)
			return
		}

		links = append(links, &userrpc.SelfLink{
			LinkName: item.LinkName,
			Link:     item.Link,
		})
	}

	// 从上下文中获取用户ID 经过了鉴权中间件获取
	id := u.CtxData.GetUserIDFromContext(c.Request.Context())
	if id == "" {
		u.Error("更新个人信息：身份校验失败")

		response.Fail(c, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	ctx := u.userContext(c, id)

	rep, err := u.Client.UpdateSelfInfo(ctx, &userrpc.UpdateUserInfoRequest{
		ID:               id,
		UserName:         req.Username,
		Avatar:           req.Avatar,
		Age:              int64(req.Age),
		Gender:           int64(req.Gender),
		SelfIntroduction: req.SelfIntroduction,
		SelfLink:         links,
		ClearSelfLink:    req.SelfLink != nil && len(req.SelfLink) == 0,
	})
	if err != nil {
		u.Error("更新个人信息：RPC 调用失败",
			zap.Any("rpc", "UpdateSelfInfo"),
			zap.Any("user-id", id),
			zap.Any("error", err),
		)

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Code != 0 {
		u.Error("更新个人信息：RPC 返回业务失败",
			zap.Any("rpc", "UpdateSelfInfo"),
			zap.Any("user-id", id),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, errcode.InvalidParam, int(rep.Code))
		return
	}

	u.Info("更新个人信息成功",
		zap.Any("user-id", id),
	)

	response.Success(c, "个人信息更新成功！")
}

func (u *UserAPI) GetServerOwner(c *gin.Context) {
	var hostID string
	if u.ServerOwner != "" {
		hostID = u.ServerOwner
	} else {
		hostID = "noviterra"
	}

	response.ServerOwner(c, hostID)
}

func (u *UserAPI) GetPublicUserInfo(c *gin.Context) {
	req := new(types.PublicUserInfoRequest)
	if err := c.ShouldBindUri(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		response.BadRequest(c)
		return
	}

	ctx := u.publicContext(c)

	rep, err := u.Client.GetPublicUserInfo(
		ctx,
		&userrpc.GetUserInfoRequest{ID: req.ID},
	)
	if err != nil || rep.GetResp().GetStatus() == 0 {
		u.Error("获取公开用户资料：RPC 调用失败",
			zap.Any("user-id", req.ID),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.FailPublicUserInfo(
			c,
			"用户资料暂时不可用",
			errcode.BadGateway,
			errcode.GetUserInfoFail,
		)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		u.Debug("获取公开用户资料：RPC 返回业务失败",
			zap.Any("user-id", req.ID),
			zap.Any("status", rep.GetResp().GetStatus()),
			zap.Any("code", rep.GetResp().GetCode()),
		)

		response.FailPublicUserInfo(
			c,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		)
		return
	}

	u.Debug("获取公开用户资料成功",
		zap.Any("user-id", rep.GetData().GetID()),
	)

	response.PublicUserInfo(c, rep)
}

func profileClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}

	peer := net.ParseIP(host)
	if peer.IsPrivate() || peer.IsLoopback() {
		if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
			host = realIP
		}
	}

	// 本地开发通过回环地址访问，交给高德定位当前主机。
	if net.ParseIP(host).IsLoopback() {
		return ""
	}

	return host
}
