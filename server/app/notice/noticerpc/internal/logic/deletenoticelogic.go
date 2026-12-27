package logic

import (
	"context"

	"Noviterra/server/app/notice/noticerpc/internal/svc"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteNoticeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteNoticeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteNoticeLogic {
	return &DeleteNoticeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 删除公告 软删除 仅站主可操作
func (l *DeleteNoticeLogic) DeleteNotice(in *noticerpc.DeleteNoticeRequest) (*noticerpc.Response, error) {
	resp := new(noticerpc.Response)
	// 公告删除只支持站主 即role=2
	id := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("删除公告：上下文获取用户ID失败")
		return l.svcCtx.NoticeResponse.FailResponse(resp, "身份信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}

	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, id)
	if err != nil {
		l.Errorw("数据库操作失败：查询操作者身份权限等级失败",
			logx.Field("operator-info", id),
			logx.Field("error", err),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "数据库操作异常！",
			errcode.InternalError, errcode.GetUserRoleFail)
	}
	if role != 2 {
		l.Errorw("删除公告：操作权限不足",
			logx.Field("operator-info", id),
			logx.Field("operator-role", role),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "操作权限不足！",
			errcode.Forbidden, errcode.Failed)
	}

	// 公告ID校验
	if in.GetID() <= 0 {
		l.Errorw("删除公告：公告ID无效",
			logx.Field("notice-id", in.GetID()),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "公告不存在！",
			errcode.InvalidParam, errcode.Failed)
	}

	changed, err := l.svcCtx.NoticeRepository.DeleteNoticeInfo(l.ctx, in.GetID(), id)
	if err != nil {
		l.Errorw("数据库操作失败：软删除公告失败",
			logx.Field("notice-id", in.GetID()),
			logx.Field("deleter-info", id),
			logx.Field("error", err),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "数据库操作异常！",
			errcode.InternalError, errcode.Failed)
	}
	if !changed {
		l.Errorw("数据库软删除公告影响行数为0 公告不存在或已删除",
			logx.Field("notice-id", in.GetID()),
			logx.Field("deleter-info", id),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "公告不存在或已被删除！",
			errcode.NotFound, errcode.Failed)
	}

	l.Infow("删除公告成功",
		logx.Field("notice-id", in.GetID()),
		logx.Field("deleter-info", id),
	)
	return l.svcCtx.NoticeResponse.SuccessResponse(resp, "公告删除成功！")
}
