// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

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
	getFriendLinkListSiteModel interface {
		GetFriendLinkList(ctx context.Context, in *siterpc.GetFriendLinkListRequest,
			opts ...grpc.CallOption) (*siterpc.GetFriendLinkListResponse, error)
	}
	getFriendLinkListServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
		GetSkipTokenInConf() string
	}
	GetFriendLinkListLogic struct {
		logx.Logger
		ctx                     context.Context
		siteModel               getFriendLinkListSiteModel
		serviceTokenInterceptor getFriendLinkListServiceTokenInterceptor
	}
)

// 读取已审核友链
func NewGetFriendLinkListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendLinkListLogic {
	return &GetFriendLinkListLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		siteModel:               svcCtx.SiteModel,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *GetFriendLinkListLogic) GetFriendLinkList() (resp *types.GetFriendLinkResponse, err error) {
	resp = new(types.GetFriendLinkResponse)
	// 公开接口 传入服务凭证与跳过令牌 不携带用户身份
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"skip-token", l.serviceTokenInterceptor.GetSkipTokenInConf(),
	)

	rep, err := l.siteModel.GetFriendLinkList(ctx, &siterpc.GetFriendLinkListRequest{})
	if err != nil || rep.GetResp() == nil {
		l.Errorw("读取友链列表：RPC 调用失败或响应不完整",
			logx.Field("rpc", "GetFriendLinkList"),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return l.failGetFriendLinkResponse(resp, "友链列表查询失败",
			errcode.InternalError, errcode.GetSiteFriendLinkListFail)
	}
	if rep.GetResp().GetCode() != errcode.Success {
		l.Errorw("读取友链列表：RPC 返回业务失败",
			logx.Field("rpc", "GetFriendLinkList"),
			logx.Field("code", rep.GetResp().GetCode()),
			logx.Field("status", rep.GetResp().GetStatus()),
		)
		return l.failGetFriendLinkResponse(resp, rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()), int(rep.GetResp().GetCode()))
	}

	l.Infow("友链列表获取成功",
		logx.Field("link-count", len(rep.GetFriendLinks())),
	)
	return l.successGetFriendLinkResponse(resp, rep)
}

// failGetFriendLinkResponse 封装GetFriendLinkResponse失败响应
func (l *GetFriendLinkListLogic) failGetFriendLinkResponse(resp *types.GetFriendLinkResponse,
	msg string, status, code int) (*types.GetFriendLinkResponse, error) {
	if resp == nil {
		resp = new(types.GetFriendLinkResponse)
	}

	resp.FriendLinks = []types.FriendLink{}
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

// successGetFriendLinkResponse 封装GetFriendLinkResponse成功响应 数据映射在此完成
func (l *GetFriendLinkListLogic) successGetFriendLinkResponse(resp *types.GetFriendLinkResponse,
	rep *siterpc.GetFriendLinkListResponse) (*types.GetFriendLinkResponse, error) {
	if resp == nil {
		resp = new(types.GetFriendLinkResponse)
	}

	links := make([]types.FriendLink, 0, len(rep.GetFriendLinks()))
	for _, link := range rep.GetFriendLinks() {
		links = append(links, types.FriendLink{
			Link:            link.GetLink(),
			LinkName:        link.GetLinkName(),
			LinkLogo:        link.GetLinkLogo(),
			SelfInformation: link.GetSelfInformation(),
			Status:          int(link.GetStatus()),
		})
	}
	resp.FriendLinks = links
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "友链列表获取成功",
	}

	return resp, nil
}
