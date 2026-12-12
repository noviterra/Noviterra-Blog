package logic

import (
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/notice/noticerpc/internal/svc"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	deleteNoticeCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	deleteNoticeIdentityRepository interface {
		GetUserRole(ctx context.Context, id string) (int, error)
	}
	deleteNoticeRepository interface {
		DeleteNoticeInfo(ctx context.Context, id int64, deleter string) (bool, error)
	}
	deleteNoticeResponse interface {
		SuccessResponse(resp *noticerpc.Response, msg string) (*noticerpc.Response, error)
		FailResponse(resp *noticerpc.Response,
			msg string, status int32, code int64) (*noticerpc.Response, error)
		FailResponseWithErr(resp *noticerpc.Response, err error) (*noticerpc.Response, error)
	}
)

type DeleteNoticeLogic struct {
	ctx context.Context
	logx.Logger
	ctxdata            deleteNoticeCtxData
	identityRepository deleteNoticeIdentityRepository
	noticeRepository   deleteNoticeRepository
	noticeResponse     deleteNoticeResponse
}

func NewDeleteNoticeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteNoticeLogic {
	return &DeleteNoticeLogic{
		ctx:                ctx,
		Logger:             logx.WithContext(ctx),
		ctxdata:            svcCtx.CtxData,
		identityRepository: svcCtx.IdentityRepository,
		noticeRepository:   svcCtx.NoticeRepository,
		noticeResponse:     svcCtx.NoticeResponse,
	}
}

// 删除公告 软删除 仅站主可操作
func (l *DeleteNoticeLogic) DeleteNotice(in *noticerpc.DeleteNoticeRequest) (*noticerpc.Response, error) {
	resp := new(noticerpc.Response)
	// 公告删除只支持站主 即role=2
	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("删除公告：上下文获取用户ID失败")
		return l.noticeResponse.FailResponse(resp, "身份信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}

	role, err := l.identityRepository.GetUserRole(l.ctx, id)
	if err != nil {
		l.Errorw("数据库操作失败：查询操作者身份权限等级失败",
			logx.Field("operator-info", id),
			logx.Field("error", err),
		)
		return l.noticeResponse.FailResponse(resp, "数据库操作异常！",
			errcode.InternalError, errcode.GetUserRoleFail)
	}
	if role != 2 {
		l.Errorw("删除公告：操作权限不足",
			logx.Field("operator-info", id),
			logx.Field("operator-role", role),
		)
		return l.noticeResponse.FailResponse(resp, "操作权限不足！",
			errcode.Forbidden, errcode.Failed)
	}

	// 公告ID校验
	if in.GetID() <= 0 {
		l.Errorw("删除公告：公告ID无效",
			logx.Field("notice-id", in.GetID()),
		)
		return l.noticeResponse.FailResponse(resp, "公告不存在！",
			errcode.InvalidParam, errcode.Failed)
	}

	changed, err := l.noticeRepository.DeleteNoticeInfo(l.ctx, in.GetID(), id)
	if err != nil {
		l.Errorw("数据库操作失败：软删除公告失败",
			logx.Field("notice-id", in.GetID()),
			logx.Field("deleter-info", id),
			logx.Field("error", err),
		)
		return l.noticeResponse.FailResponse(resp, "数据库操作异常！",
			errcode.InternalError, errcode.Failed)
	}
	if !changed {
		l.Errorw("数据库软删除公告影响行数为0 公告不存在或已删除",
			logx.Field("notice-id", in.GetID()),
			logx.Field("deleter-info", id),
		)
		return l.noticeResponse.FailResponse(resp, "公告不存在或已被删除！",
			errcode.NotFound, errcode.Failed)
	}

	l.Infow("删除公告成功",
		logx.Field("notice-id", in.GetID()),
		logx.Field("deleter-info", id),
	)
	return l.noticeResponse.SuccessResponse(resp, "公告删除成功！")
}
