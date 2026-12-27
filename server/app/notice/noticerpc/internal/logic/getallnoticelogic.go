package logic

import (
	"context"

	"Noviterra/server/app/notice/noticerpc/internal/svc"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetAllNoticeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAllNoticeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAllNoticeLogic {
	return &GetAllNoticeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 后台展示全部公告 不做时间窗过滤 仅站主可访问
func (l *GetAllNoticeLogic) GetAllNotice(in *noticerpc.GetAllNoticeRequest) (*noticerpc.GetAllNoticeResponse, error) {
	resp := new(noticerpc.GetAllNoticeResponse)
	// 公告后台管理只支持站主 即role=2
	id := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("后台公告列表：上下文获取用户ID失败")
		return l.svcCtx.NoticeResponse.FailGetAllNoticeResponse(resp, "身份信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}

	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, id)
	if err != nil {
		l.Errorw("数据库操作失败：查询操作者身份权限等级失败",
			logx.Field("operator-info", id),
			logx.Field("error", err),
		)
		return l.svcCtx.NoticeResponse.FailGetAllNoticeResponse(resp, "数据库操作异常！",
			errcode.InternalError, errcode.GetUserRoleFail)
	}
	if role != 2 {
		l.Errorw("后台公告列表：操作权限不足",
			logx.Field("operator-info", id),
			logx.Field("operator-role", role),
		)
		return l.svcCtx.NoticeResponse.FailGetAllNoticeResponse(resp, "操作权限不足！",
			errcode.Forbidden, errcode.Failed)
	}

	dtos, total, err := l.svcCtx.NoticeRepository.GetAllNoticeInfo(l.ctx)
	if err != nil {
		l.Errorw("数据库操作失败：查询全部公告失败",
			logx.Field("operator-info", id),
			logx.Field("error", err),
		)
		return l.svcCtx.NoticeResponse.FailGetAllNoticeResponse(resp, "数据库操作异常！",
			errcode.InternalError, errcode.Failed)
	}

	l.Infow("后台公告列表加载成功",
		logx.Field("operator-info", id),
		logx.Field("notice-count", len(dtos)),
	)
	return l.svcCtx.NoticeResponse.SuccessGetAllNoticeResponse(resp, "公告加载完成！", dtos, total)
}
