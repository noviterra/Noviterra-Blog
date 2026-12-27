package logic

import (
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type GetPendingFriendLinksLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 读取待审核友链
func NewGetPendingFriendLinksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPendingFriendLinksLogic {
	return &GetPendingFriendLinksLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetPendingFriendLinksLogic) GetPendingFriendLinks() (resp *types.FriendLinkAdminListResponse, err error) {
	resp = new(types.FriendLinkAdminListResponse)
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", l.svcCtx.CtxData.GetUserIDFromContext(l.ctx),
	)

	rep, err := l.svcCtx.SiteModel.GetPendingFriendLinks(ctx, &siterpc.GetFriendLinkListRequest{})
	if err != nil || rep.GetResp() == nil {
		l.Errorw("读取待审核友链：RPC 调用失败或响应不完整",
			logx.Field("rpc", "GetPendingFriendLinks"),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return l.failFriendLinkAdminListResponse(resp, "待审核友链加载失败",
			errcode.InternalError, errcode.GetSiteFriendLinkListFail)
	}
	if rep.GetResp().GetCode() != errcode.Success {
		l.Errorw("读取待审核友链：RPC 返回业务失败",
			logx.Field("rpc", "GetPendingFriendLinks"),
			logx.Field("code", rep.GetResp().GetCode()),
			logx.Field("status", rep.GetResp().GetStatus()),
		)
		return l.failFriendLinkAdminListResponse(resp, rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()), int(rep.GetResp().GetCode()))
	}

	l.Infow("读取待审核友链成功",
		logx.Field("link-count", len(rep.GetFriendLinks())),
	)
	return l.successFriendLinkAdminListResponse(resp, rep)
}

// failFriendLinkAdminListResponse 封装FriendLinkAdminListResponse失败响应
func (l *GetPendingFriendLinksLogic) failFriendLinkAdminListResponse(resp *types.FriendLinkAdminListResponse,
	msg string, status, code int) (*types.FriendLinkAdminListResponse, error) {
	if resp == nil {
		resp = new(types.FriendLinkAdminListResponse)
	}

	resp.FriendLinks = []types.FriendLinkAdmin{}
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

// successFriendLinkAdminListResponse 封装FriendLinkAdminListResponse成功响应 数据映射在此完成
func (l *GetPendingFriendLinksLogic) successFriendLinkAdminListResponse(resp *types.FriendLinkAdminListResponse,
	rep *siterpc.FriendLinkAdminListResponse) (*types.FriendLinkAdminListResponse, error) {
	if resp == nil {
		resp = new(types.FriendLinkAdminListResponse)
	}

	links := make([]types.FriendLinkAdmin, 0, len(rep.GetFriendLinks()))
	for _, link := range rep.GetFriendLinks() {
		links = append(links, types.FriendLinkAdmin{
			ID:              link.GetID(),
			Link:            link.GetLink(),
			LinkName:        link.GetLinkName(),
			LinkLogo:        link.GetLinkLogo(),
			SelfInformation: link.GetSelfInformation(),
			Applicant:       link.GetApplicant(),
			Email:           link.GetEmail(),
			Status:          int(link.GetStatus()),
			CreatedAt:       link.GetCreatedAt(),
		})
	}
	resp.FriendLinks = links
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "待审核友链加载成功",
	}

	return resp, nil
}
