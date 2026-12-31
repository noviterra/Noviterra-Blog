package logic

import (
	"context"

	"Noviterra/server/app/notice/noticerpc/internal/svc"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/shared/errcode"
)

type GetNoticeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetNoticeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetNoticeLogic {
	return &GetNoticeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 展示公告
func (l *GetNoticeLogic) GetNotice(in *noticerpc.GetNoticeRequest) (*noticerpc.GetNoticeResponse, error) {
	resp := new(noticerpc.GetNoticeResponse)
	if in.GetPage() < 1 || in.GetPageSize() < 1 || in.GetPageSize() > 50 {
		return l.svcCtx.NoticeResponse.FailGetNoticeResponse(resp, "分页参数无效！", errcode.InvalidParam, errcode.Failed)
	}

	dtos, total, err := l.svcCtx.NoticeRepository.GetNoticeInfo(l.ctx, int(in.Page), int(in.PageSize))
	if err != nil {
		return l.svcCtx.NoticeResponse.FailGetNoticeResponse(resp, "数据库操作异常！", errcode.InternalError, errcode.Failed)
	}

	return l.svcCtx.NoticeResponse.SuccessGetNoticeResponse(resp, dtos, total)
}
