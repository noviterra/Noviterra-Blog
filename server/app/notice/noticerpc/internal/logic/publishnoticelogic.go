package logic

import (
	"context"

	"Noviterra/server/app/model"
	"Noviterra/server/app/notice/noticerpc/internal/svc"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"
)

type PublishNoticeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishNoticeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishNoticeLogic {
	return &PublishNoticeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 发布公告
func (l *PublishNoticeLogic) PublishNotice(in *noticerpc.PublishNoticeRequest) (*noticerpc.Response, error) {
	// todo: add your logic here and delete this line
	resp := new(noticerpc.Response)
	// 传参校验
	notice, err := validate.NewNoticeValidate().ValidateNoticeInfo(validate.InputValidateNotice{
		Title:   in.Title,
		Message: in.Message,
	})
	if err != nil {
		return l.svcCtx.NoticeResponse.FailResponseWithErr(resp, err)
	}

	// 用户信息校验
	id := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if id == "" {
		return l.svcCtx.NoticeResponse.FailResponse(resp, "身份信息校验失败！", errcode.InvalidParam, errcode.Failed)
	}
	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, id)
	if err != nil {
		return l.svcCtx.NoticeResponse.FailResponse(resp, "数据库操作异常！", errcode.InternalError, errcode.Failed)
	}
	if role != 2 {
		return l.svcCtx.NoticeResponse.FailResponse(resp, "操作权限不足！", errcode.Forbidden, errcode.Failed)
	}

	// 插入库中
	err = l.svcCtx.NoticeRepository.PublishNoticeInfo(l.ctx, model.Notices{
		Title:     notice.Title,
		Message:   notice.Message,
		Publisher: id,
	})
	if err != nil {
		return l.svcCtx.NoticeResponse.FailResponse(resp, "数据库操作异常！", errcode.InvalidParam, errcode.Failed)
	}

	return l.svcCtx.NoticeResponse.SuccessResponse(resp, "公告发布成功！")
}
