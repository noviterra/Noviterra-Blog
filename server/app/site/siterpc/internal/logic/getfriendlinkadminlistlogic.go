package logic

import (
	"context"

	"Noviterra/server/app/model"
	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFriendLinkAdminListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFriendLinkAdminListLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *GetFriendLinkAdminListLogic {
	return &GetFriendLinkAdminListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 后台读取全部未取消友链
func (l *GetFriendLinkAdminListLogic) GetFriendLinkAdminList(
	_ *siterpc.GetFriendLinkListRequest,
) (*siterpc.FriendLinkAdminListResponse, error) {
	out := new(siterpc.FriendLinkAdminListResponse)
	// 审核权限校验 仅管理员与超级管理员可操作
	operator := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Errorw("后台读取友链：上下文获取操作者ID失败")
		return l.svcCtx.SiteResponse.FailFriendLinkAdminListResponse(out, "请先登录账号",
			errcode.Unauthorized, errcode.SiteFriendLinkModerationFail)
	}
	operatorRole, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Errorw("数据库操作失败：查询操作者身份权限等级失败",
			logx.Field("operator-info", operator),
			logx.Field("error", err),
		)
		return l.svcCtx.SiteResponse.FailFriendLinkAdminListResponse(out, "身份校验失败",
			errcode.InternalError, errcode.SiteFriendLinkModerationFail)
	}
	if operatorRole < model.RoleAdmin {
		l.Infow("拒绝访问审核功能",
			logx.Field("operator-info", operator),
			logx.Field("operator-role", operatorRole),
		)
		return l.svcCtx.SiteResponse.FailFriendLinkAdminListResponse(out, "仅管理员可执行审核操作",
			errcode.Forbidden, errcode.SiteFriendLinkModerationFail)
	}

	links, err := l.svcCtx.SiteRepository.ListFriendLinksAdmin(l.ctx)
	if err != nil {
		l.Errorw("数据库操作失败：后台读取友链列表失败",
			logx.Field("operator-info", operator),
			logx.Field("error", err),
		)
		return l.svcCtx.SiteResponse.FailFriendLinkAdminListResponse(out, "友链列表加载失败",
			errcode.InternalError, errcode.GetSiteFriendLinkListFail)
	}

	l.Infow("后台读取友链列表成功",
		logx.Field("operator-info", operator),
		logx.Field("link-count", len(links)),
	)
	return l.svcCtx.SiteResponse.SuccessFriendLinkAdminListResponse(out, "友链列表加载成功", links)
}
