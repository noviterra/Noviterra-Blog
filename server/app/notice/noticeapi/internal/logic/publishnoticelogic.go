// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"Noviterra/server/app/notice/noticeapi/internal/svc"
	"Noviterra/server/app/notice/noticeapi/internal/types"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
)

type PublishNoticeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 发布公告
func NewPublishNoticeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishNoticeLogic {
	return &PublishNoticeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PublishNoticeLogic) PublishNotice(req *types.PublishStationNoticeRequest) (resp *types.Response, err error) {
	resp = new(types.Response)

	if err := Validate.Struct(*req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			l.Errorw("发布公告：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			if errs[0].Field() == "Message" && errs[0].Tag() == "max" {
				return failResponse(resp, validate.ErrMessageTooLong.Error(), errcode.InvalidParam, errcode.Failed)
			}
			return failResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("发布公告：参数校验失败",
			logx.Field("error", err),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	// 发布公告要求：只要超级管理员 即role=2
	// 从中间件上下文中得到用户ID与权限大小
	id := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	role := l.svcCtx.CtxData.GetUserRoleFromContext(l.ctx)
	if id == "" || role < 0 {
		l.Errorw("发布公告：身份校验失败",
			logx.Field("publisher-id", id),
			logx.Field("publisher-role", role),
		)
		return failResponse(resp, "身份信息校验失败！", errcode.InvalidParam, errcode.Failed)
	}
	if role < 2 {
		l.Errorw("发布公告：操作权限不足",
			logx.Field("publisher-id", id),
			logx.Field("publisher-role", role),
		)
		return failResponse(resp, "权限不足！", errcode.Forbidden, errcode.Failed)
	}

	// 注入到metadata中
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", id,
	)

	rep, err := l.svcCtx.NoticeModel.PublishNotice(ctx, &noticerpc.PublishNoticeRequest{
		Title:   req.Title,
		Message: req.Message,
	})
	if err != nil {
		l.Errorw("发布公告：RPC 调用失败",
			logx.Field("rpc", "PublishNotice"),
			logx.Field("publisher-id", id),
			logx.Field("publisher-role", role),
			logx.Field("error", err),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.Code != 0 {
		l.Errorw("发布公告：RPC 返回业务失败",
			logx.Field("rpc", "PublishNotice"),
			logx.Field("publisher-id", id),
			logx.Field("publisher-role", role),
			logx.Field("code", rep.Code),
			logx.Field("status", rep.Status),
		)
		return failResponse(resp, rep.Message, int(rep.Status), int(rep.Code))
	}

	l.Infow("发布公告成功",
		logx.Field("publisher-id", id),
		logx.Field("publisher-role", role),
	)
	return successResponse(resp, rep.Message)
}
