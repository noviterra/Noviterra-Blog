package logic

import (
	"context"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/notice/svc"
	"Noviterra/server/rpc/notice/types/noticerpc"

	"go.uber.org/zap"
)

type DeleteNoticeLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteNoticeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteNoticeLogic {
	return &DeleteNoticeLogic{
		Logger: zap.L(),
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
		l.Error("删除公告：上下文获取用户ID失败")
		return l.svcCtx.NoticeResponse.FailResponse(resp, "身份信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}

	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, id)
	if err != nil {
		l.Error("数据库操作失败：查询操作者身份权限等级失败",
			zap.Any("operator-info", id),
			zap.Any("error", err),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "数据库操作异常！",
			errcode.InternalError, errcode.GetUserRoleFail)
	}
	if role != 2 {
		l.Error("删除公告：操作权限不足",
			zap.Any("operator-info", id),
			zap.Any("operator-role", role),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "操作权限不足！",
			errcode.Forbidden, errcode.Failed)
	}

	// 公告ID校验
	if in.GetID() <= 0 {
		l.Error("删除公告：公告ID无效",
			zap.Any("notice-id", in.GetID()),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "公告不存在！",
			errcode.InvalidParam, errcode.Failed)
	}

	changed, err := l.svcCtx.NoticeRepository.DeleteNoticeInfo(l.ctx, in.GetID(), id)
	if err != nil {
		l.Error("数据库操作失败：软删除公告失败",
			zap.Any("notice-id", in.GetID()),
			zap.Any("deleter-info", id),
			zap.Any("error", err),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "数据库操作异常！",
			errcode.InternalError, errcode.Failed)
	}
	if !changed {
		l.Error("数据库软删除公告影响行数为0 公告不存在或已删除",
			zap.Any("notice-id", in.GetID()),
			zap.Any("deleter-info", id),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "公告不存在或已被删除！",
			errcode.NotFound, errcode.Failed)
	}

	l.Info("删除公告成功",
		zap.Any("notice-id", in.GetID()),
		zap.Any("deleter-info", id),
	)
	return l.svcCtx.NoticeResponse.SuccessResponse(resp, "公告删除成功！")
}
