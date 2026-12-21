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
	getAllNoticeModel interface {
		GetAllNotice(ctx context.Context, in *noticerpc.GetAllNoticeRequest,
			opts ...grpc.CallOption) (*noticerpc.GetAllNoticeResponse, error)
	}

	getAllNoticeCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
		GetUserRoleFromContext(ctx context.Context) int
	}

	getAllNoticeServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
)

type GetAllNoticeLogic struct {
	logx.Logger
	ctx                     context.Context
	noticeModel             getAllNoticeModel
	ctxdata                 getAllNoticeCtxData
	serviceTokenInterceptor getAllNoticeServiceTokenInterceptor
}

// 得到全部公告（后台管理）
func NewGetAllNoticeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAllNoticeLogic {
	return &GetAllNoticeLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		noticeModel:             svcCtx.NoticeModel,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *GetAllNoticeLogic) GetAllNotice() (resp *types.GetAllNoticeResponse, err error) {
	resp = new(types.GetAllNoticeResponse)
	// 公告后台管理只支持站主 即role=2 身份由鉴权中间件写入上下文
	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	role := l.ctxdata.GetUserRoleFromContext(l.ctx)
	if id == "" || role < 0 {
		l.Errorw("后台公告列表：身份校验失败",
			logx.Field("operator-id", id),
			logx.Field("operator-role", role),
		)
		return l.failGetAllNoticeResponse(resp, "身份信息校验失败！", errcode.Unauthorized, errcode.Failed)
	}
	if role < 2 {
		l.Errorw("后台公告列表：操作权限不足",
			logx.Field("operator-id", id),
			logx.Field("operator-role", role),
		)
		return l.failGetAllNoticeResponse(resp, "权限不足！", errcode.Forbidden, errcode.Failed)
	}

	// 注入rpc服务凭证与操作者身份
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", id,
	)

	rep, err := l.noticeModel.GetAllNotice(ctx, &noticerpc.GetAllNoticeRequest{})
	if err != nil {
		l.Errorw("后台公告列表：RPC 调用失败",
			logx.Field("rpc", "GetAllNotice"),
			logx.Field("operator-id", id),
			logx.Field("error", err),
		)
		return l.failGetAllNoticeResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.GetResp() == nil {
		return l.failGetAllNoticeResponse(resp, "公告数据不完整", errcode.InternalError, errcode.Failed)
	}
	if rep.GetResp().GetCode() != 0 {
		l.Errorw("后台公告列表：RPC 返回业务失败",
			logx.Field("rpc", "GetAllNotice"),
			logx.Field("operator-id", id),
			logx.Field("code", rep.GetResp().GetCode()),
			logx.Field("status", rep.GetResp().GetStatus()),
		)
		return l.failGetAllNoticeResponse(resp, rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()), int(rep.GetResp().GetCode()))
	}

	l.Infow("后台公告列表获取成功",
		logx.Field("operator-id", id),
		logx.Field("notice-count", len(rep.GetNotices())),
	)
	return l.successGetAllNoticeResponse(resp, rep)
}

// successGetAllNoticeResponse 封装GetAllNoticeResponse成功响应 数据映射在此完成
func (l *GetAllNoticeLogic) successGetAllNoticeResponse(resp *types.GetAllNoticeResponse,
	rep *noticerpc.GetAllNoticeResponse) (*types.GetAllNoticeResponse, error) {
	if resp == nil {
		resp = new(types.GetAllNoticeResponse)
	}

	notices := make([]types.NoticeAdmin, 0, len(rep.GetNotices()))
	for _, notice := range rep.GetNotices() {
		notices = append(notices, types.NoticeAdmin{
			ID:        notice.GetID(),
			Publisher: notice.GetPublisher(),
			Title:     notice.GetTitle(),
			Message:   notice.GetMessage(),
			CreatedAt: notice.GetCreatedAt(),
		})
	}
	resp.Notices = notices
	resp.Total = rep.Total

	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "公告加载完成！",
	}

	return resp, nil
}

// failGetAllNoticeResponse 封装GetAllNoticeResponse失败响应
func (l *GetAllNoticeLogic) failGetAllNoticeResponse(resp *types.GetAllNoticeResponse,
	msg string, status, code int) (*types.GetAllNoticeResponse, error) {
	if resp == nil {
		resp = new(types.GetAllNoticeResponse)
	}

	resp.Notices = nil
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: "公告加载失败：" + msg,
	}

	return resp, nil
}

// failGetAllNoticeResponseWithErr 把错误本身拼进响应
func (l *GetAllNoticeLogic) failGetAllNoticeResponseWithErr(resp *types.GetAllNoticeResponse,
	err error, status, code int) (*types.GetAllNoticeResponse, error) {
	return l.failGetAllNoticeResponse(resp, err.Error(), status, code)
}
