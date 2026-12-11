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
	getFriendLinkAdminListSiteModel interface {
		GetFriendLinkAdminList(ctx context.Context, in *siterpc.GetFriendLinkListRequest,
			opts ...grpc.CallOption) (*siterpc.FriendLinkAdminListResponse, error)
	}
	getFriendLinkAdminListCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	getFriendLinkAdminListServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	GetFriendLinkAdminListLogic struct {
		logx.Logger
		ctx                     context.Context
		siteModel               getFriendLinkAdminListSiteModel
		ctxdata                 getFriendLinkAdminListCtxData
		serviceTokenInterceptor getFriendLinkAdminListServiceTokenInterceptor
	}
)

// 后台读取友链列表
func NewGetFriendLinkAdminListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendLinkAdminListLogic {
	return &GetFriendLinkAdminListLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		siteModel:               svcCtx.SiteModel,
		ctxdata:                 svcCtx.CtaData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *GetFriendLinkAdminListLogic) GetFriendLinkAdminList() (resp *types.FriendLinkAdminListResponse, err error) {
	resp = new(types.FriendLinkAdminListResponse)
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", l.ctxdata.GetUserIDFromContext(l.ctx),
	)

	rep, err := l.siteModel.GetFriendLinkAdminList(ctx, &siterpc.GetFriendLinkListRequest{})
	if err != nil || rep.GetResp() == nil {
		l.Errorw("后台读取友链列表：RPC 调用失败或响应不完整",
			logx.Field("rpc", "GetFriendLinkAdminList"),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return l.failFriendLinkAdminListResponse(resp, "友链列表加载失败",
			errcode.InternalError, errcode.GetSiteFriendLinkListFail)
	}
	if rep.GetResp().GetCode() != errcode.Success {
		l.Errorw("后台读取友链列表：RPC 返回业务失败",
			logx.Field("rpc", "GetFriendLinkAdminList"),
			logx.Field("code", rep.GetResp().GetCode()),
			logx.Field("status", rep.GetResp().GetStatus()),
		)
		return l.failFriendLinkAdminListResponse(resp, rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()), int(rep.GetResp().GetCode()))
	}

	l.Infow("后台读取友链列表成功",
		logx.Field("link-count", len(rep.GetFriendLinks())),
	)
	return l.successFriendLinkAdminListResponse(resp, rep)
}

// failFriendLinkAdminListResponse 封装FriendLinkAdminListResponse失败响应
func (l *GetFriendLinkAdminListLogic) failFriendLinkAdminListResponse(resp *types.FriendLinkAdminListResponse,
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
func (l *GetFriendLinkAdminListLogic) successFriendLinkAdminListResponse(resp *types.FriendLinkAdminListResponse,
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
		Message: "友链列表加载成功",
	}

	return resp, nil
}
