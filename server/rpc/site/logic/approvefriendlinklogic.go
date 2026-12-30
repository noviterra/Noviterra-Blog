package logic

import (
	"context"

	"Noviterra/server/domain/model"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/site/svc"
	"Noviterra/server/rpc/site/types/siterpc"

	"go.uber.org/zap"
)

type ApproveFriendLinkLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApproveFriendLinkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveFriendLinkLogic {
	return &ApproveFriendLinkLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 审核通过友链
func (l *ApproveFriendLinkLogic) ApproveFriendLink(in *siterpc.FriendLinkIDRequest) (*siterpc.ApproveFrindLinkResponse, error) {
	resp := new(siterpc.ApproveFrindLinkResponse)

	// 审核权限校验 仅管理员与超级管理员可操作
	operator := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Error("友链审核：上下文获取操作者ID失败")
		return l.svcCtx.SiteResponse.FailApproveFriendLinkResponse(resp, "请先登录账号",
			errcode.Unauthorized, errcode.SiteFriendLinkModerationFail)
	}
	operatorRole, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Error("数据库操作失败：查询操作者身份权限等级失败",
			zap.Any("operator-info", operator),
			zap.Any("error", err),
		)
		return l.svcCtx.SiteResponse.FailApproveFriendLinkResponse(resp, "身份校验失败",
			errcode.InternalError, errcode.SiteFriendLinkModerationFail)
	}
	if operatorRole < model.RoleAdmin {
		l.Info("拒绝访问审核功能",
			zap.Any("operator-info", operator),
			zap.Any("operator-role", operatorRole),
		)
		return l.svcCtx.SiteResponse.FailApproveFriendLinkResponse(resp, "仅管理员可执行审核操作",
			errcode.Forbidden, errcode.SiteFriendLinkModerationFail)
	}

	// 校验友链ID
	if in.ID <= 0 {
		l.Error("友链审核：友链ID无效", zap.Any("friend-link-id", in.GetID()))
		return l.svcCtx.SiteResponse.FailApproveFriendLinkResponse(resp, "友链 ID 无效",
			errcode.InvalidParam, errcode.SiteFriendLinkInvalid)
	}

	email, link, err := l.svcCtx.SiteRepository.ApproveFriendLink(l.ctx, in.ID)
	if err != nil {
		l.Error("数据库操作失败：友链审核操作失败",
			zap.Any("friend-link-id", in.GetID()),
			zap.Any("error", err),
		)
		return l.svcCtx.SiteResponse.FailApproveFriendLinkResponse(resp, "友链审核操作失败",
			errcode.InternalError, errcode.SiteFriendLinkModerationFail)
	}
	if email == "" {
		l.Error("友链审核影响行数为0 未找到可操作的友链",
			zap.Any("friend-link-id", in.GetID()),
		)
		return l.svcCtx.SiteResponse.FailApproveFriendLinkResponse(resp, "未找到可操作的友链",
			errcode.NotFound, errcode.SiteFriendLinkNotFound)
	}

	l.Info("友链审核通过",
		zap.Any("friend-link-id", in.ID),
		zap.Any("friend-link-email", email),
		zap.Any("operator-info", operator),
	)
	msg := "友链审核通过"
	if notify(l.ctx, l.svcCtx, email, "success", link) {
		msg = "友链审核通过结果已发送给用户！"
	}
	result, err := l.svcCtx.SiteResponse.SuccessApproveFriendLinkResponse(resp, email, link)
	if result.GetResp() != nil {
		result.Resp.Message = msg
	}
	return result, err
}
