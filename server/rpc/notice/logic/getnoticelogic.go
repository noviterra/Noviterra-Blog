package logic

import (
	"context"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/notice/svc"
	"Noviterra/server/rpc/notice/types/noticerpc"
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

	dtos, err := l.svcCtx.NoticeRepository.GetNoticeInfo(l.ctx)
	if err != nil {
		return l.svcCtx.NoticeResponse.FailGetNoticeResponse(resp, "数据库操作异常！", errcode.InternalError, errcode.Failed)
	}

	return l.svcCtx.NoticeResponse.SuccessGetNoticeResponse(resp, dtos)
}
