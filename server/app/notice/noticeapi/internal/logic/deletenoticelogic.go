// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/notice/noticeapi/internal/svc"
	"Noviterra/server/app/notice/noticeapi/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type (
	deleteNoticeModel interface {
		DeleteNotice(ctx context.Context, in *noticerpc.DeleteNoticeRequest,
			opts ...grpc.CallOption) (*noticerpc.Response, error)
	}

	deleteNoticeCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
		GetUserRoleFromContext(ctx context.Context) int
	}

	deleteNoticeServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
)

type DeleteNoticeLogic struct {
	logx.Logger
	ctx                     context.Context
	noticeModel             deleteNoticeModel
	ctxdata                 deleteNoticeCtxData
	serviceTokenInterceptor deleteNoticeServiceTokenInterceptor
}

// 删除公告（软删除）
func NewDeleteNoticeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteNoticeLogic {
	return &DeleteNoticeLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		noticeModel:             svcCtx.NoticeModel,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *DeleteNoticeLogic) DeleteNotice(req *types.DeleteNoticeRequest) (resp *types.Response, err error) {
	resp = new(types.Response)
	// 公告删除只支持站主 即role=2
	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	role := l.ctxdata.GetUserRoleFromContext(l.ctx)
	if id == "" || role < 0 {
		l.Errorw("删除公告：身份校验失败",
			logx.Field("deleter-id", id),
			logx.Field("deleter-role", role),
		)
		return failResponse(resp, "身份信息校验失败！", errcode.Unauthorized, errcode.Failed)
	}
	if role < 2 {
		l.Errorw("删除公告：操作权限不足",
			logx.Field("deleter-id", id),
			logx.Field("deleter-role", role),
		)
		return failResponse(resp, "权限不足！", errcode.Forbidden, errcode.Failed)
	}

	// 注入rpc服务凭证与操作者身份
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", id,
	)

	rep, err := l.noticeModel.DeleteNotice(ctx, &noticerpc.DeleteNoticeRequest{
		ID: req.ID,
	})
	if err != nil {
		l.Errorw("删除公告：RPC 调用失败",
			logx.Field("rpc", "DeleteNotice"),
			logx.Field("notice-id", req.ID),
			logx.Field("deleter-id", id),
			logx.Field("error", err),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.GetCode() != 0 {
		l.Errorw("删除公告：RPC 返回业务失败",
			logx.Field("rpc", "DeleteNotice"),
			logx.Field("notice-id", req.ID),
			logx.Field("deleter-id", id),
			logx.Field("code", rep.GetCode()),
			logx.Field("status", rep.GetStatus()),
		)
		return failResponse(resp, rep.GetMessage(), int(rep.GetStatus()), int(rep.GetCode()))
	}

	l.Infow("删除公告成功",
		logx.Field("notice-id", req.ID),
		logx.Field("deleter-id", id),
	)
	return successResponse(resp, rep.GetMessage())
}
