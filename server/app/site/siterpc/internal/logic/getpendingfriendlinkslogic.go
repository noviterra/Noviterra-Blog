package logic

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	getPendingFriendLinksCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	getPendingFriendLinksResponse interface {
		SuccessFriendLinkAdminListResponse(resp *siterpc.FriendLinkAdminListResponse,
			msg string, links []model.FriendLink) (*siterpc.FriendLinkAdminListResponse, error)
		FailFriendLinkAdminListResponse(resp *siterpc.FriendLinkAdminListResponse,
			msg string, status int32, code int64) (*siterpc.FriendLinkAdminListResponse, error)
	}
	getPendingFriendLinksIdentityRepository interface {
		GetUserRole(ctx context.Context, id string) (int, error)
	}
	getPendingFriendLinksRepository interface {
		ListPendingFriendLinks(ctx context.Context) ([]model.FriendLink, error)
	}
	GetPendingFriendLinksLogic struct {
		logx.Logger
		ctx                context.Context
		ctxdata            getPendingFriendLinksCtxData
		siteResponse       getPendingFriendLinksResponse
		identityRepository getPendingFriendLinksIdentityRepository
		siteRepository     getPendingFriendLinksRepository
	}
)

func NewGetPendingFriendLinksLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *GetPendingFriendLinksLogic {
	return &GetPendingFriendLinksLogic{
		Logger:             logx.WithContext(ctx),
		ctx:                ctx,
		ctxdata:            svcCtx.CtxData,
		siteResponse:       svcCtx.SiteResponse,
		identityRepository: svcCtx.IdentityRepository,
		siteRepository:     svcCtx.SiteRepository,
	}
}

// 读取待审核友链
func (l *GetPendingFriendLinksLogic) GetPendingFriendLinks(
	_ *siterpc.GetFriendLinkListRequest,
) (*siterpc.FriendLinkAdminListResponse, error) {
	out := new(siterpc.FriendLinkAdminListResponse)
	// 审核权限校验 仅管理员与超级管理员可操作
	operator := l.ctxdata.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Errorw("读取待审友链：上下文获取操作者ID失败")
		return l.siteResponse.FailFriendLinkAdminListResponse(out, "请先登录账号",
			errcode.Unauthorized, errcode.SiteFriendLinkModerationFail)
	}
	operatorRole, err := l.identityRepository.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Errorw("数据库操作失败：查询操作者身份权限等级失败",
			logx.Field("operator-info", operator),
			logx.Field("error", err),
		)
		return l.siteResponse.FailFriendLinkAdminListResponse(out, "身份校验失败",
			errcode.InternalError, errcode.SiteFriendLinkModerationFail)
	}
	if operatorRole != model.RoleAdmin && operatorRole != model.RoleSuperAdmin {
		l.Infow("拒绝访问审核功能",
			logx.Field("operator-info", operator),
			logx.Field("operator-role", operatorRole),
		)
		return l.siteResponse.FailFriendLinkAdminListResponse(out, "仅管理员可执行审核操作",
			errcode.Forbidden, errcode.SiteFriendLinkModerationFail)
	}

	links, err := l.siteRepository.ListPendingFriendLinks(l.ctx)
	if err != nil {
		l.Errorw("数据库操作失败：读取待审核友链失败",
			logx.Field("operator-info", operator),
			logx.Field("error", err),
		)
		return l.siteResponse.FailFriendLinkAdminListResponse(out, "待审核友链加载失败",
			errcode.InternalError, errcode.GetSiteFriendLinkListFail)
	}

	l.Infow("读取待审核友链成功",
		logx.Field("operator-info", operator),
		logx.Field("link-count", len(links)),
	)
	return l.siteResponse.SuccessFriendLinkAdminListResponse(out, "待审核友链加载成功", links)
}
