// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"Noviterra/server/app/notice/noticeapi/internal/svc"
	"Noviterra/server/app/notice/noticeapi/internal/types"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
)

type GetNoticeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 分页展示全部有效公告
func NewGetNoticeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetNoticeLogic {
	return &GetNoticeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetNoticeLogic) GetNotice(req *types.GetNoticeRequest) (resp *types.GetNoticeResponse, err error) {
	resp = new(types.GetNoticeResponse)
	if err := Validate.Struct(req); err != nil {
		return l.FailGetNoticeResponse(resp, "页码应大于零，每页条数应为 1 到 50。", errcode.InvalidParam, errcode.Failed)
	}

	// 注入rpc服务凭证
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"skip-token", l.svcCtx.ServiceTokenInterceptor.GetSkipTokenInConf(),
	)

	rep, err := l.svcCtx.NoticeModel.GetNotice(ctx, &noticerpc.GetNoticeRequest{
		Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		l.Errorw("获取公告：RPC 调用失败",
			logx.Field("rpc", "GetNotice"),
			logx.Field("error", err),
		)
		return l.FailGetNoticeResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.GetResp() == nil {
		return l.FailGetNoticeResponse(resp, "公告数据不完整", errcode.InternalError, errcode.Failed)
	}
	if rep.Resp.Code != 0 {
		l.Errorw("获取公告：RPC 返回业务失败",
			logx.Field("rpc", "GetNotice"),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
		)
		return l.FailGetNoticeResponse(resp, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
	}

	l.Infow("获取公告成功")
	return l.SuccessGetNoticeResponse(resp, rep)
}

func (l *GetNoticeLogic) SuccessGetNoticeResponse(resp *types.GetNoticeResponse, rep *noticerpc.GetNoticeResponse) (*types.GetNoticeResponse, error) {
	if resp == nil {
		resp = new(types.GetNoticeResponse)
	}

	resp.Total = rep.GetTotal()
	resp.Notices = make([]types.Notice, 0, len(rep.Notices))
	for _, notice := range rep.Notices {
		var n types.Notice
		n.Title = notice.Title
		n.Message = notice.Message
		n.CreatedTime = notice.CreatedAt
		n.Publisher = notice.Publisher

		resp.Notices = append(resp.Notices, n)
	}
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "公告加载完成！",
	}

	return resp, nil
}

func (l *GetNoticeLogic) FailGetNoticeResponse(resp *types.GetNoticeResponse, msg string, status, code int) (*types.GetNoticeResponse, error) {
	if resp == nil {
		resp = new(types.GetNoticeResponse)
	}

	resp.Notices = nil
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: "公告加载失败：" + msg,
	}

	return resp, nil
}

func (l *GetNoticeLogic) FailGetNoticeResponseWithErr(resp *types.GetNoticeResponse, err error, status, code int) (*types.GetNoticeResponse, error) {
	if resp == nil {
		resp = new(types.GetNoticeResponse)
	}

	resp.Notices = nil
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: "公告加载失败：" + err.Error(),
	}

	return resp, nil
}
