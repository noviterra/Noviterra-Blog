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
	approveFriendLinkCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	approveFriendLinkResponse interface {
		SuccessResponse(resp *siterpc.Response, msg string) (*siterpc.Response, error)
		FailResponse(resp *siterpc.Response,
			msg string, status int32, code int64) (*siterpc.Response, error)
	}
	approveFriendLinkIdentityRepository interface {
		GetUserRole(ctx context.Context, id string) (int, error)
	}
	approveFriendLinkRepository interface {
		ApproveFriendLink(ctx context.Context, id int64) (bool, error)
	}
	ApproveFriendLinkLogic struct {
		logx.Logger
		ctx                context.Context
		ctxdata            approveFriendLinkCtxData
		siteResponse       approveFriendLinkResponse
		identityRepository approveFriendLinkIdentityRepository
		siteRepository     approveFriendLinkRepository
	}
)

func NewApproveFriendLinkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveFriendLinkLogic {
	return &ApproveFriendLinkLogic{
		Logger:             logx.WithContext(ctx),
		ctx:                ctx,
		ctxdata:            svcCtx.CtxData,
		siteResponse:       svcCtx.SiteResponse,
		identityRepository: svcCtx.IdentityRepository,
		siteRepository:     svcCtx.SiteRepository,
	}
}

// 审核通过友链
func (l *ApproveFriendLinkLogic) ApproveFriendLink(in *siterpc.FriendLinkIDRequest) (*siterpc.Response, error) {
	resp := new(siterpc.Response)
	// 审核权限校验 仅管理员与超级管理员可操作
	operator := l.ctxdata.GetUserIDFromContext(l.ctx)
	if operator == "" {
		l.Errorw("友链审核：上下文获取操作者ID失败")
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
		l.Errorw("友链审核：友链ID无效", logx.Field("friend-link-id", in.GetID()))
		return l.siteResponse.FailResponse(resp, "友链 ID 无效",
			errcode.InvalidParam, errcode.SiteFriendLinkInvalid)
	}

	changed, err := l.siteRepository.ApproveFriendLink(l.ctx, in.GetID())
	if err != nil {
		l.Errorw("数据库操作失败：友链审核操作失败",
			logx.Field("friend-link-id", in.GetID()),
			logx.Field("error", err),
		)
		return l.siteResponse.FailResponse(resp, "友链审核操作失败",
			errcode.InternalError, errcode.SiteFriendLinkModerationFail)
	}
	if !changed {
		l.Errorw("友链审核影响行数为0 未找到可操作的友链",
			logx.Field("friend-link-id", in.GetID()),
		)
		return l.siteResponse.FailResponse(resp, "未找到可操作的友链",
			errcode.NotFound, errcode.SiteFriendLinkNotFound)
	}

	l.Infow("友链审核通过",
		logx.Field("friend-link-id", in.GetID()),
		logx.Field("operator-info", operator),
	)
	return l.siteResponse.SuccessResponse(resp, "友链已通过审核")
}
