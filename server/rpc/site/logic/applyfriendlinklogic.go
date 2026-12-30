package logic

import (
	"context"
	"errors"

	"Noviterra/server/domain/model"
	"Noviterra/server/domain/validate"
	errcode2 "Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/site/svc"
	"Noviterra/server/rpc/site/types/siterpc"

	"go.uber.org/zap"
)

type ApplyFriendLinkLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApplyFriendLinkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyFriendLinkLogic {
	return &ApplyFriendLinkLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 申请友链rpc方法
func (l *ApplyFriendLinkLogic) ApplyFriendLink(in *siterpc.FriendLinkRequest) (*siterpc.Response, error) {
	resp := new(siterpc.Response)
	// 用户身份校验
	id := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Error("site/applyfriendlink：上下文获取用户ID为空！")
		return l.svcCtx.SiteResponse.FailResponse(resp, "用户信息校验失败！", errcode2.InvalidParam, errcode2.Failed)
	}
	// 参数校验
	if in.GetRequestInfo() == nil {
		return l.svcCtx.SiteResponse.FailResponse(resp, "友链信息无效", errcode2.InvalidParam, errcode2.SiteFriendLinkInvalid)
	}
	linkInfo, err := validate.NewSiteValidate().ValidateFriendLinkInfo(validate.InputValidateFriendLink{
		Link:        in.RequestInfo.Link,
		LinkName:    in.RequestInfo.LinkName,
		Information: in.RequestInfo.SelfInformation,
		LinkLogo:    in.RequestInfo.LinkLogo,
	})
	email := in.Email
	if err != nil {
		l.Error("site/applyfriendlink：请求参数校验未通过！",
			zap.Any("ERROR", err.Error()), zap.Any("link_info", linkInfo))
		return l.svcCtx.SiteResponse.FailResponse(resp, err.Error(), errcode2.InvalidParam, errcode2.SiteFriendLinkInvalid)
	}

	if email == "" {
		email, err = l.svcCtx.IdentityRepository.GetUserEmailByID(l.ctx, id)
		if err != nil {
			l.Error("site/applyfriendlink：数据库异常，查询用户邮箱失败！",
				zap.Any("ERROR", err.Error()))
			return l.svcCtx.SiteResponse.FailResponse(resp, "数据库操作异常！", errcode2.InternalError, errcode2.Failed)
		}
		if email == "" {
			l.Error("site/applyfriendlink：用户信息校验失败，查询到的用户邮箱为空！")
			return l.svcCtx.SiteResponse.FailResponse(resp, "邮箱查询失败，请手动输入邮箱！", errcode2.InvalidParam, errcode2.Failed)
		}
	}

	// 插入库中
	err = l.svcCtx.SiteRepository.ApplyFriendLink(l.ctx, model.FriendLink{
		Link:        linkInfo.Link,
		LinkName:    linkInfo.LinkName,
		Information: linkInfo.Information,
		LinkLogo:    linkInfo.LinkLogo,
		Applicant:   id,
		Email:       email,
		Status:      0,
	})
	var selfRepoErr *errcode2.RepoError
	if err != nil {
		if errors.As(err, &selfRepoErr) { // 自定义err 服务被拒绝 展示给用户
			l.Error("site/applyfriendlink：数据库插入友链操作未执行完成，用户服务被拒绝",
				zap.Any("ERROR", err.Error()), zap.Any("link_info", linkInfo))
			return l.svcCtx.SiteResponse.FailResponse(resp, selfRepoErr.Error(), errcode2.Conflict, errcode2.SiteFriendLinkApplyFail)
		}
		l.Error("site/applyfriendlink：数据库异常，插入友链数据操作失败！",
			zap.Any("ERROR", err.Error()))
		return l.svcCtx.SiteResponse.FailResponse(resp, "数据库操作异常！", errcode2.InternalError, errcode2.Failed)
	}

	msg := "申请提交成功！"
	if notify(l.ctx, l.svcCtx, email, "apply", linkInfo.Link) {
		msg = "申请成功提交，请注意邮箱信息！"
	}
	return l.svcCtx.SiteResponse.SuccessResponse(resp, msg)
}
