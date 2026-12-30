package logic

import (
	"context"

	"Noviterra/server/domain/model"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/site/svc"
	"Noviterra/server/rpc/site/types/siterpc"

	"go.uber.org/zap"
)

type GetPendingFriendLinksLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPendingFriendLinksLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *GetPendingFriendLinksLogic {
	return &GetPendingFriendLinksLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 读取待审核友链
func (l *GetPendingFriendLinksLogic) GetPendingFriendLinks(
	_ *siterpc.GetFriendLinkListRequest,
) (*siterpc.FriendLinkAdminListResponse, error) {
	out := new(siterpc.FriendLinkAdminListResponse)
	// 审核权限校验 仅管理员与超级管理员可操作
	operator := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Error("读取待审友链：上下文获取操作者ID失败")
		return l.svcCtx.SiteResponse.FailFriendLinkAdminListResponse(out, "请先登录账号",
			errcode.Unauthorized, errcode.SiteFriendLinkModerationFail)
	}
	operatorRole, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Error("数据库操作失败：查询操作者身份权限等级失败",
			zap.Any("operator-info", operator),
			zap.Any("error", err),
		)
		return l.svcCtx.SiteResponse.FailFriendLinkAdminListResponse(out, "身份校验失败",
			errcode.InternalError, errcode.SiteFriendLinkModerationFail)
	}
	if operatorRole < model.RoleAdmin {
		l.Info("拒绝访问审核功能",
			zap.Any("operator-info", operator),
			zap.Any("operator-role", operatorRole),
		)
		return l.svcCtx.SiteResponse.FailFriendLinkAdminListResponse(out, "仅管理员可执行审核操作",
			errcode.Forbidden, errcode.SiteFriendLinkModerationFail)
	}

	links, err := l.svcCtx.SiteRepository.ListPendingFriendLinks(l.ctx)
	if err != nil {
		l.Error("数据库操作失败：读取待审核友链失败",
			zap.Any("operator-info", operator),
			zap.Any("error", err),
		)
		return l.svcCtx.SiteResponse.FailFriendLinkAdminListResponse(out, "待审核友链加载失败",
			errcode.InternalError, errcode.GetSiteFriendLinkListFail)
	}

	l.Info("读取待审核友链成功",
		zap.Any("operator-info", operator),
		zap.Any("link-count", len(links)),
	)
	return l.svcCtx.SiteResponse.SuccessFriendLinkAdminListResponse(out, "待审核友链加载成功", links)
}
