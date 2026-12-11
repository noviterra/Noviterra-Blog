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
	deleteFriendLinkCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	deleteFriendLinkResponse interface {
		SuccessResponse(resp *siterpc.Response, msg string) (*siterpc.Response, error)
		FailResponse(resp *siterpc.Response,
			msg string, status int32, code int64) (*siterpc.Response, error)
	}
	deleteFriendLinkIdentityRepository interface {
		GetUserRole(ctx context.Context, id string) (int, error)
	}
	deleteFriendLinkRepository interface {
		DeleteFriendLink(ctx context.Context, id int64, operator string) (bool, error)
	}
	DeleteFriendLinkLogic struct {
		logx.Logger
		ctx                context.Context
		ctxdata            deleteFriendLinkCtxData
		siteResponse       deleteFriendLinkResponse
		identityRepository deleteFriendLinkIdentityRepository
		siteRepository     deleteFriendLinkRepository
	}
)

func NewDeleteFriendLinkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteFriendLinkLogic {
	return &DeleteFriendLinkLogic{
		Logger:             logx.WithContext(ctx),
		ctx:                ctx,
		ctxdata:            svcCtx.CtxData,
		siteResponse:       svcCtx.SiteResponse,
		identityRepository: svcCtx.IdentityRepository,
		siteRepository:     svcCtx.SiteRepository,
	}
}

// 删除友链及其软删除标记
func (l *DeleteFriendLinkLogic) DeleteFriendLink(
	in *siterpc.FriendLinkIDRequest,
) (*siterpc.Response, error) {
	resp := new(siterpc.Response)
	// 审核权限校验 仅管理员与超级管理员可操作
	operator := l.ctxdata.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Errorw("删除友链：上下文获取操作者ID失败")
		return l.siteResponse.FailResponse(resp, "请先登录账号",
			errcode.Unauthorized, errcode.SiteFriendLinkModerationFail)
	}
	operatorRole, err := l.identityRepository.GetUserRole(l.ctx, operator)
	if err != nil {
		l.Errorw("数据库操作失败：查询操作者身份权限等级失败",
			logx.Field("operator-info", operator),
			logx.Field("error", err),
		)
		return l.siteResponse.FailResponse(resp, "身份校验失败",
			errcode.InternalError, errcode.SiteFriendLinkModerationFail)
	}
	if operatorRole != model.RoleAdmin && operatorRole != model.RoleSuperAdmin {
		l.Infow("拒绝访问审核功能",
			logx.Field("operator-info", operator),
			logx.Field("operator-role", operatorRole),
		)
		return l.siteResponse.FailResponse(resp, "仅管理员可执行审核操作",
			errcode.Forbidden, errcode.SiteFriendLinkModerationFail)
	}

	// 校验友链ID
	if in.GetID() <= 0 {
		l.Errorw("删除友链：友链ID无效", logx.Field("friend-link-id", in.GetID()))
		return l.siteResponse.FailResponse(resp, "友链 ID 无效",
			errcode.InvalidParam, errcode.SiteFriendLinkInvalid)
	}

	changed, err := l.siteRepository.DeleteFriendLink(l.ctx, in.GetID(), operator)
	if err != nil {
		l.Errorw("数据库操作失败：友链删除操作失败",
			logx.Field("friend-link-id", in.GetID()),
			logx.Field("moderator-id", operator),
			logx.Field("error", err),
		)
		return l.siteResponse.FailResponse(resp, "友链审核操作失败",
			errcode.InternalError, errcode.SiteFriendLinkModerationFail)
	}
	if !changed {
		l.Errorw("友链删除影响行数为0 未找到可操作的友链",
			logx.Field("friend-link-id", in.GetID()),
		)
		return l.siteResponse.FailResponse(resp, "未找到可操作的友链",
			errcode.NotFound, errcode.SiteFriendLinkNotFound)
	}

	l.Infow("友链已删除",
		logx.Field("friend-link-id", in.GetID()),
		logx.Field("operator-info", operator),
	)
	return l.siteResponse.SuccessResponse(resp, "友链已删除")
}
