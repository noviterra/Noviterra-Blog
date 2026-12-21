package logic

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/notice/noticerpc/internal/svc"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	getAllNoticeCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	getAllNoticeIdentityRepository interface {
		GetUserRole(ctx context.Context, id string) (int, error)
	}
	getAllNoticeRepository interface {
		GetAllNoticeInfo(ctx context.Context) ([]model.NoticeAdminDTO, int64, error)
	}
	getAllNoticeResponse interface {
		SuccessGetAllNoticeResponse(resp *noticerpc.GetAllNoticeResponse,
			msg string, dtos []model.NoticeAdminDTO, total int64) (*noticerpc.GetAllNoticeResponse, error)
		FailGetAllNoticeResponse(resp *noticerpc.GetAllNoticeResponse,
			msg string, status int32, code int64) (*noticerpc.GetAllNoticeResponse, error)
		FailGetAllNoticeResponseWithErr(resp *noticerpc.GetAllNoticeResponse,
			err error) (*noticerpc.GetAllNoticeResponse, error)
	}
)

type GetAllNoticeLogic struct {
	ctx context.Context
	logx.Logger
	ctxdata            getAllNoticeCtxData
	identityRepository getAllNoticeIdentityRepository
	noticeRepository   getAllNoticeRepository
	noticeResponse     getAllNoticeResponse
}

func NewGetAllNoticeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAllNoticeLogic {
	return &GetAllNoticeLogic{
		ctx:                ctx,
		Logger:             logx.WithContext(ctx),
		ctxdata:            svcCtx.CtxData,
		identityRepository: svcCtx.IdentityRepository,
		noticeRepository:   svcCtx.NoticeRepository,
		noticeResponse:     svcCtx.NoticeResponse,
	}
}

// 后台展示全部公告 不做时间窗过滤 仅站主可访问
func (l *GetAllNoticeLogic) GetAllNotice(in *noticerpc.GetAllNoticeRequest) (*noticerpc.GetAllNoticeResponse, error) {
	resp := new(noticerpc.GetAllNoticeResponse)
	// 公告后台管理只支持站主 即role=2
	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("后台公告列表：上下文获取用户ID失败")
		return l.noticeResponse.FailGetAllNoticeResponse(resp, "身份信息校验失败！",
			errcode.Unauthorized, errcode.Failed)
	}

	role, err := l.identityRepository.GetUserRole(l.ctx, id)
	if err != nil {
		l.Errorw("数据库操作失败：查询操作者身份权限等级失败",
			logx.Field("operator-info", id),
			logx.Field("error", err),
		)
		return l.noticeResponse.FailGetAllNoticeResponse(resp, "数据库操作异常！",
			errcode.InternalError, errcode.GetUserRoleFail)
	}
	if role != 2 {
		l.Errorw("后台公告列表：操作权限不足",
			logx.Field("operator-info", id),
			logx.Field("operator-role", role),
		)
		return l.noticeResponse.FailGetAllNoticeResponse(resp, "操作权限不足！",
			errcode.Forbidden, errcode.Failed)
	}

	dtos, total, err := l.noticeRepository.GetAllNoticeInfo(l.ctx)
	if err != nil {
		l.Errorw("数据库操作失败：查询全部公告失败",
			logx.Field("operator-info", id),
			logx.Field("error", err),
		)
		return l.noticeResponse.FailGetAllNoticeResponse(resp, "数据库操作异常！",
			errcode.InternalError, errcode.Failed)
	}

	l.Infow("后台公告列表加载成功",
		logx.Field("operator-info", id),
		logx.Field("notice-count", len(dtos)),
	)
	return l.noticeResponse.SuccessGetAllNoticeResponse(resp, "公告加载完成！", dtos, total)
}
