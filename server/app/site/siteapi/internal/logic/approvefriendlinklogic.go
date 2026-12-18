package logic

import (
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type (
	approveFriendLinkSiteModel interface {
		ApproveFriendLink(ctx context.Context, in *siterpc.FriendLinkIDRequest,
			opts ...grpc.CallOption) (*siterpc.ApproveFrindLinkResponse, error)
	}
	approveFriendLinkCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	approveFriendLinkServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	approveFriendLinkNoticeModel interface {
		SendApplyResult(ctx context.Context, in *noticerpc.SendApplyResultRequest,
			opts ...grpc.CallOption) (*noticerpc.Response, error)
	}
	ApproveFriendLinkLogic struct {
		logx.Logger
		ctx                     context.Context
		siteModel               approveFriendLinkSiteModel
		ctxdata                 approveFriendLinkCtxData
		serviceTokenInterceptor approveFriendLinkServiceTokenInterceptor
		noticeModel             approveFriendLinkNoticeModel
	}
)

// 审核通过友链
func NewApproveFriendLinkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveFriendLinkLogic {
	return &ApproveFriendLinkLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		siteModel:               svcCtx.SiteModel,
		ctxdata:                 svcCtx.CtaData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		noticeModel:             svcCtx.NoticeModel,
	}
}

func (l *ApproveFriendLinkLogic) ApproveFriendLink(req *types.FriendLinkIDRequest) (*types.Response, error) {
	resp := new(types.Response)
	if validateErr := Validate.Struct(req); validateErr != nil {
		l.Debugw("审核友链：参数校验失败",
			logx.Field("error", validateErr),
		)
		return failResponse(resp, TypeName["ID"]+"无效",
			errcode.InvalidParam, errcode.SiteFriendLinkInvalid)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", l.ctxdata.GetUserIDFromContext(l.ctx),
	)

	rep, err := l.siteModel.ApproveFriendLink(ctx, &siterpc.FriendLinkIDRequest{
		ID: req.ID,
	})
	if err != nil {
		l.Errorw("审核友链：RPC 调用失败或响应不完整",
			logx.Field("rpc", "ApproveFriendLink"),
			logx.Field("friend-link-id", req.ID),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return failResponse(resp, err.Error(),
			errcode.InternalError, errcode.SiteFriendLinkModerationFail)
	}
	if rep.Resp.Code != errcode.Success {
		l.Errorw("审核友链：RPC 返回业务失败",
			logx.Field("rpc", "ApproveFriendLink"),
			logx.Field("friend-link-id", req.ID),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
		)
		return failResponse(resp, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
	}

	rep2, err := l.noticeModel.SendApplyResult(l.ctx, &noticerpc.SendApplyResultRequest{
		Email:   rep.Email,
		Process: "success",
		Link:    rep.Link,
	})
	if err != nil {
		l.Errorw("发送友链审核通知邮件：RPC 调用失败",
			logx.Field("rpc", "SendApplyResult"),
			logx.Field("field", "approve_link"),
			logx.Field("grpc-code", status.Code(err).String()),
		)
	}
	if rep2.Code != errcode.Success {
		l.Errorw("发送友链审核通知邮件：RPC 返回业务失败",
			logx.Field("rpc", "SendApplyResult"),
			logx.Field("field", "approve_link"),
			logx.Field("code", rep2.GetCode()),
			logx.Field("status", rep2.GetStatus()),
		)
	}

	l.Infow("友链审核通过",
		logx.Field("friend-link-id", req.ID),
	)
	return successResponse(resp, "友链审核通过结果已发送给用户！")
}
