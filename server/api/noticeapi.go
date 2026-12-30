package api

import (
	types "Noviterra/server/api/dto/notice"
	"Noviterra/server/api/response"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/notice/types/noticerpc"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"google.golang.org/grpc/status"
)

type NoticeAPI struct {
	Base
	Client noticerpc.NoticeServiceClient
}

func (n *NoticeAPI) DeleteNotice(c *gin.Context) {
	req := new(types.DeleteNoticeRequest)
	if err := c.ShouldBindUri(req); err != nil {
		response.BadRequest(c)
		return
	}

	// 公告删除只支持站主 即role=2
	id := n.CtxData.GetUserIDFromContext(c.Request.Context())
	role := n.CtxData.GetUserRoleFromContext(c.Request.Context())
	if id == "" || role < 0 {
		n.Error("删除公告：身份校验失败",
			zap.Any("deleter-id", id),
			zap.Any("deleter-role", role),
		)

		response.Fail(c, "身份信息校验失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	if role < 2 {
		n.Error("删除公告：操作权限不足",
			zap.Any("deleter-id", id),
			zap.Any("deleter-role", role),
		)

		response.Fail(c, "权限不足！", errcode.Forbidden, errcode.Failed)
		return
	}

	// 注入rpc服务凭证与操作者身份
	ctx := n.userContext(c, id)

	rep, err := n.Client.DeleteNotice(ctx, &noticerpc.DeleteNoticeRequest{
		ID: req.ID,
	})
	if err != nil {
		n.Error("删除公告：RPC 调用失败",
			zap.Any("rpc", "DeleteNotice"),
			zap.Any("notice-id", req.ID),
			zap.Any("deleter-id", id),
			zap.Any("error", err),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.GetCode() != 0 {
		n.Error("删除公告：RPC 返回业务失败",
			zap.Any("rpc", "DeleteNotice"),
			zap.Any("notice-id", req.ID),
			zap.Any("deleter-id", id),
			zap.Any("code", rep.GetCode()),
			zap.Any("status", rep.GetStatus()),
		)

		response.Fail(c, rep.GetMessage(), int(rep.GetStatus()), int(rep.GetCode()))
		return
	}

	n.Info("删除公告成功",
		zap.Any("notice-id", req.ID),
		zap.Any("deleter-id", id),
	)

	response.Success(c, rep.GetMessage())
}

func (n *NoticeAPI) GetAllNotice(c *gin.Context) {
	// 公告后台管理只支持站主 即role=2 身份由鉴权中间件写入上下文
	id := n.CtxData.GetUserIDFromContext(c.Request.Context())
	role := n.CtxData.GetUserRoleFromContext(c.Request.Context())
	if id == "" || role < 0 {
		n.Error("后台公告列表：身份校验失败",
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
		)

		response.FailAllNotice(c, "身份信息校验失败！", errcode.Unauthorized, errcode.Failed)
		return
	}

	if role < 2 {
		n.Error("后台公告列表：操作权限不足",
			zap.Any("operator-id", id),
			zap.Any("operator-role", role),
		)

		response.FailAllNotice(c, "权限不足！", errcode.Forbidden, errcode.Failed)
		return
	}

	// 注入rpc服务凭证与操作者身份
	ctx := n.userContext(c, id)

	rep, err := n.Client.GetAllNotice(ctx, &noticerpc.GetAllNoticeRequest{})
	if err != nil {
		n.Error("后台公告列表：RPC 调用失败",
			zap.Any("rpc", "GetAllNotice"),
			zap.Any("operator-id", id),
			zap.Any("error", err),
		)

		response.FailAllNotice(c, err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.GetResp() == nil {
		response.FailAllNotice(c, "公告数据不完整", errcode.InternalError, errcode.Failed)
		return
	}

	if rep.GetResp().GetCode() != 0 {
		n.Error("后台公告列表：RPC 返回业务失败",
			zap.Any("rpc", "GetAllNotice"),
			zap.Any("operator-id", id),
			zap.Any("code", rep.GetResp().GetCode()),
			zap.Any("status", rep.GetResp().GetStatus()),
		)

		response.FailAllNotice(
			c,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		)
		return
	}

	n.Info("后台公告列表获取成功",
		zap.Any("operator-id", id),
		zap.Any("notice-count", len(rep.GetNotices())),
	)

	response.AllNotice(c, rep)
}

func (n *NoticeAPI) PublishNotice(c *gin.Context) {
	req := new(types.PublishStationNoticeRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			n.Error("发布公告：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, noticeFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		n.Error("发布公告：参数校验失败",
			zap.Any("error", err),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	// 发布公告要求：只要超级管理员 即role=2
	// 从中间件上下文中得到用户ID与权限大小
	id := n.CtxData.GetUserIDFromContext(c.Request.Context())
	role := n.CtxData.GetUserRoleFromContext(c.Request.Context())
	if id == "" || role < 0 {
		n.Error("发布公告：身份校验失败",
			zap.Any("publisher-id", id),
			zap.Any("publisher-role", role),
		)

		response.Fail(c, "身份信息校验失败！", errcode.InvalidParam, errcode.Failed)
		return
	}

	if role < 2 {
		n.Error("发布公告：操作权限不足",
			zap.Any("publisher-id", id),
			zap.Any("publisher-role", role),
		)

		response.Fail(c, "权限不足！", errcode.Forbidden, errcode.Failed)
		return
	}

	// 注入到metadata中
	ctx := n.userContext(c, id)

	rep, err := n.Client.PublishNotice(ctx, &noticerpc.PublishNoticeRequest{
		Title:   req.Title,
		Message: req.Message,
	})
	if err != nil {
		n.Error("发布公告：RPC 调用失败",
			zap.Any("rpc", "PublishNotice"),
			zap.Any("publisher-id", id),
			zap.Any("publisher-role", role),
			zap.Any("error", err),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Code != 0 {
		n.Error("发布公告：RPC 返回业务失败",
			zap.Any("rpc", "PublishNotice"),
			zap.Any("publisher-id", id),
			zap.Any("publisher-role", role),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, int(rep.Status), int(rep.Code))
		return
	}

	n.Info("发布公告成功",
		zap.Any("publisher-id", id),
		zap.Any("publisher-role", role),
	)

	response.Success(c, rep.Message)
}

func (n *NoticeAPI) SendVerificationCode(c *gin.Context) {
	req := new(types.SendVerificationCodeRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			n.Error("发送验证码：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, noticeFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		n.Error("发送验证码：参数校验失败")

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	ctx := n.publicContext(c)

	rep, err := n.Client.SendVerificationCode(ctx, &noticerpc.SendVerificationCodeRequest{
		Email: req.Email,
		Type:  req.Type,
	})

	if err != nil { // 有err时 rep为nil
		n.Error("发送验证码：RPC 调用失败",
			zap.Any("rpc", "SendVerificationCode"),
			zap.Any("verification-type", req.Type),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Code != 0 { // 无err但是业务失败
		n.Error("发送验证码：RPC 返回业务失败",
			zap.Any("rpc", "SendVerificationCode"),
			zap.Any("verification-type", req.Type),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, int(rep.Status), int(rep.Code))
		return
	}

	n.Info("发送验证码成功",
		zap.Any("verification-type", req.Type),
	)

	response.Success(c, "验证码发送成功！")
}

func (n *NoticeAPI) GetNotice(c *gin.Context) {
	// 注入rpc服务凭证
	ctx := n.publicContext(c)

	rep, err := n.Client.GetNotice(ctx, &noticerpc.GetNoticeRequest{})
	if err != nil {
		n.Error("获取公告：RPC 调用失败",
			zap.Any("rpc", "GetNotice"),
			zap.Any("error", err),
		)

		response.FailNotice(c, err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Resp.Code != 0 {
		n.Error("获取公告：RPC 返回业务失败",
			zap.Any("rpc", "GetNotice"),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.FailNotice(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	n.Info("获取公告成功")

	response.Notice(c, rep)
}
