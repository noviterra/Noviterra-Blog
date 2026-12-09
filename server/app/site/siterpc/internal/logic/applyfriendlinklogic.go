package logic

import (
	"Noviterra/server/app/model"
	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/api/validate"
	errcode2 "Noviterra/server/pkg/shared/errcode"
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	applyFriendLinkSiteRepository interface {
		ApplyFriendLink(ctx context.Context, linkInfo model.FriendLink) error
	}
	applyFriendLinkSiteResponse interface {
		SuccessResponse(resp *siterpc.Response, msg string) (*siterpc.Response, error)
		FailResponse(resp *siterpc.Response, msg string, status int32, code int64) (*siterpc.Response, error)
		FailResponseWithErr(resp *siterpc.Response, err error) (*siterpc.Response, error)
	}
	applyFriendLinkCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	applyFriendLinkSiteValidate interface {
		ValidateFriendLinkInfo(link validate.InputValidateFriendLink) (validate.OutputValidateFriendLink, error)
	}
	applyFriendLinkIdentityRespository interface {
		GetUserEmailByID(ctx context.Context, id string) (string, error)
	}
	ApplyFriendLinkLogic struct {
		ctx context.Context
		logx.Logger
		siteRepository     applyFriendLinkSiteRepository
		identityRepository applyFriendLinkIdentityRespository
		siteResponse       applyFriendLinkSiteResponse
		ctxdata            applyFriendLinkCtxData
		siteValidate       applyFriendLinkSiteValidate
	}
)

func NewApplyFriendLinkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyFriendLinkLogic {
	return &ApplyFriendLinkLogic{
		ctx:                ctx,
		Logger:             logx.WithContext(ctx),
		siteRepository:     svcCtx.SiteRepository,
		identityRepository: svcCtx.IdentityRepository,
		siteResponse:       svcCtx.SiteResponse,
		ctxdata:            svcCtx.CtxData,
		siteValidate:       svcCtx.SiteValidate,
	}
}

// 申请友链rpc方法
func (l *ApplyFriendLinkLogic) ApplyFriendLink(in *siterpc.FriendLinkRequest) (*siterpc.Response, error) {
	resp := new(siterpc.Response)
	// 用户身份校验
	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("site/applyfriendlink：上下文获取用户ID为空！")
		return l.siteResponse.FailResponse(resp, "用户信息校验失败！", errcode2.InvalidParam, errcode2.Failed)
	}
	// 参数校验
	if in.GetRequestInfo() == nil {
		return l.siteResponse.FailResponse(resp, "友链信息无效", errcode2.InvalidParam, errcode2.SiteFriendLinkInvalid)
	}
	linkInfo, err := l.siteValidate.ValidateFriendLinkInfo(validate.InputValidateFriendLink{
		Link:        in.RequestInfo.Link,
		LinkName:    in.RequestInfo.LinkName,
		Information: in.RequestInfo.SelfInformation,
		LinkLogo:    in.RequestInfo.LinkLogo,
	})
	email := in.Email
	if err != nil {
		l.Errorw("site/applyfriendlink：请求参数校验未通过！",
			logx.Field("ERROR", err.Error()), logx.Field("link_info", linkInfo))
		return l.siteResponse.FailResponse(resp, err.Error(), errcode2.InvalidParam, errcode2.SiteFriendLinkInvalid)
	}

	if email == "" {
		email, err = l.identityRepository.GetUserEmailByID(l.ctx, id)
		if err != nil {
			l.Errorw("site/applyfriendlink：数据库异常，查询用户邮箱失败！",
				logx.Field("ERROR", err.Error()))
			return l.siteResponse.FailResponse(resp, "数据库操作异常！", errcode2.InternalError, errcode2.Failed)
		}
		if email == "" {
			l.Errorw("site/applyfriendlink：用户信息校验失败，查询到的用户邮箱为空！")
			return l.siteResponse.FailResponse(resp, "邮箱查询失败，请手动输入邮箱！", errcode2.InvalidParam, errcode2.Failed)
		}
	}

	// 插入库中
	err = l.siteRepository.ApplyFriendLink(l.ctx, model.FriendLink{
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
			l.Errorw("site/applyfriendlink：数据库插入友链操作未执行完成，用户服务被拒绝",
				logx.Field("ERROR", err.Error()), logx.Field("link_info", linkInfo))
			return l.siteResponse.FailResponse(resp, selfRepoErr.Error(), errcode2.Conflict, errcode2.SiteFriendLinkApplyFail)
		}
		l.Errorw("site/applyfriendlink：数据库异常，插入友链数据操作失败！",
			logx.Field("ERROR", err.Error()))
		return l.siteResponse.FailResponse(resp, "数据库操作异常！", errcode2.InternalError, errcode2.Failed)
	}

	return l.siteResponse.SuccessResponse(resp, "友链申请成功，后续进度将通过邮箱进行通知！")
}
