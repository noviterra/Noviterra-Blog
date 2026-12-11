package logic

import (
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
			opts ...grpc.CallOption) (*siterpc.Response, error)
	}
	deleteFriendLinkCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	deleteFriendLinkServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	DeleteFriendLinkLogic struct {
		logx.Logger
		ctx                     context.Context
		siteModel               deleteFriendLinkSiteModel
		ctxdata                 deleteFriendLinkCtxData
		serviceTokenInterceptor deleteFriendLinkServiceTokenInterceptor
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
	}
}

func (l *DeleteFriendLinkLogic) DeleteFriendLink(
	req *types.FriendLinkIDRequest,
) (*types.Response, error) {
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

	rep, err := l.siteModel.DeleteFriendLink(ctx, &siterpc.FriendLinkIDRequest{ID: req.ID})
	if err != nil || rep.GetStatus() == 0 {
		l.Errorw("删除友链：RPC 调用失败或响应不完整",
			logx.Field("rpc", "DeleteFriendLink"),
			logx.Field("friend-link-id", req.ID),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return failResponse(resp, "站点服务暂不可用",
			errcode.InternalError, errcode.SiteFriendLinkModerationFail)
	}
	if rep.GetCode() != errcode.Success {
		l.Errorw("删除友链：RPC 返回业务失败",
			logx.Field("rpc", "DeleteFriendLink"),
			logx.Field("friend-link-id", req.ID),
			logx.Field("code", rep.GetCode()),
			logx.Field("status", rep.GetStatus()),
		)
		return failResponse(resp, rep.GetMessage(), int(rep.GetStatus()), int(rep.GetCode()))
	}

	l.Infow("友链删除成功",
		logx.Field("friend-link-id", req.ID),
	)
	return successResponse(resp, rep.GetMessage())
}
