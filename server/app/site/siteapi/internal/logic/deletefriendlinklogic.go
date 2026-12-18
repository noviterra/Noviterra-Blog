package logic

import (
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
	"Noviterra/server/app/site/siterpc/types/siterpc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type (
	deleteFriendLinkSiteModel interface {
		DeleteFriendLink(ctx context.Context, in *siterpc.FriendLinkIDRequest,
			opts ...grpc.CallOption) (*siterpc.ApproveFrindLinkResponse, error)
	}
	deleteFriendLinkCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	deleteFriendLinkServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	deleteFriendLinkNoticeModel interface {
		SendApplyResult(ctx context.Context, in *noticerpc.SendApplyResultRequest,
			opts ...grpc.CallOption) (*noticerpc.Response, error)
	}
	DeleteFriendLinkLogic struct {
		logx.Logger
		ctx                     context.Context
		siteModel               deleteFriendLinkSiteModel
		ctxdata                 deleteFriendLinkCtxData
		serviceTokenInterceptor deleteFriendLinkServiceTokenInterceptor
		noticeModel             deleteFriendLinkNoticeModel
	}
)

// 删除友链
func NewDeleteFriendLinkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteFriendLinkLogic {
	return &DeleteFriendLinkLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		siteModel:               svcCtx.SiteModel,
		ctxdata:                 svcCtx.CtaData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		noticeModel:             svcCtx.NoticeModel,
	}
}

func (l *DeleteFriendLinkLogic) DeleteFriendLink(req *types.FriendLinkIDRequest) (*types.Response, error) {
	resp := new(types.Response)
	if validateErr := Validate.Struct(req); validateErr != nil {
		l.Debugw("删除友链：参数校验失败",
			logx.Field("error", validateErr),
		)
		return failResponse(resp, "友链 ID 无效",
			errcode.InvalidParam, errcode.SiteFriendLinkInvalid)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", l.ctxdata.GetUserIDFromContext(l.ctx),
	)

	rep, err := l.siteModel.DeleteFriendLink(ctx, &siterpc.FriendLinkIDRequest{
		ID: req.ID,
	})
	if err != nil {
		l.Errorw("删除友链：RPC 调用失败或响应不完整",
			logx.Field("rpc", "DeleteFriendLink"),
			logx.Field("friend-link-id", req.ID),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return failResponse(resp, "站点服务暂不可用",
			errcode.InternalError, errcode.SiteFriendLinkModerationFail)
	}
	if rep.Resp.Code != errcode.Success {
		l.Errorw("删除友链：RPC 返回业务失败",
			logx.Field("rpc", "DeleteFriendLink"),
			logx.Field("friend-link-id", req.ID),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
		)
		return failResponse(resp, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
	}

	rep2, err := l.noticeModel.SendApplyResult(l.ctx, &noticerpc.SendApplyResultRequest{
		Email:   rep.Email,
		Process: "cancel",
		Link:    rep.Link,
	})
	if err != nil {
		l.Errorw("发送友链删除通知邮件：RPC 调用失败",
			logx.Field("rpc", "SendApplyResult"),
			logx.Field("field", "delete_link"),
			logx.Field("grpc-code", status.Code(err).String()),
		)
	}
	if rep2.Code != errcode.Success {
		l.Errorw("发送友链删除通知邮件：RPC 返回业务失败",
			logx.Field("rpc", "SendApplyResult"),
			logx.Field("field", "delete_link"),
			logx.Field("code", rep2.GetCode()),
			logx.Field("status", rep2.GetStatus()),
		)
	}

	l.Infow("友链删除成功",
		logx.Field("friend-link-id", req.ID),
	)
	return successResponse(resp, "友链删除成功，已通知对应的申请人！")
}
