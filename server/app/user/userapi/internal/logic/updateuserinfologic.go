// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"Noviterra/server/app/user/userapi/internal/svc"
	"Noviterra/server/app/user/userapi/internal/types"
	"Noviterra/server/app/user/userrpc/types/userrpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
)

type UpdateUserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserInfoLogic {
	return &UpdateUserInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateUserInfoLogic) UpdateUserInfo(req *types.UpdateUserInfoRequest) (resp *types.Response, err error) {
	resp = new(types.Response)

	if err := Validate.Struct(*req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			l.Errorw("更新个人信息：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return failResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("更新个人信息：参数校验失败",
			logx.Field("error", err),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	links := make([]*userrpc.SelfLink, 0, len(req.SelfLink))
	for _, item := range req.SelfLink {
		if err := validate.ValidateSelfLink(item.LinkName, item.Link); err != nil {
			return failResponse(resp, err.Error(), errcode.InvalidParam, errcode.Failed)
		}
		links = append(links, &userrpc.SelfLink{LinkName: item.LinkName, Link: item.Link})
	}

	// 从上下文中获取用户ID 经过了鉴权中间件获取
	id := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("更新个人信息：身份校验失败")
		return failResponse(resp, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", id,
	)

	rep, err := l.svcCtx.UserModel.UpdateSelfInfo(ctx, &userrpc.UpdateUserInfoRequest{
		ID:               id,
		UserName:         req.Username,
		Avatar:           req.Avatar,
		Age:              int64(req.Age),
		Gender:           int64(req.Gender),
		SelfIntroduction: req.SelfIntroduction,
		SelfLink:         links,
		ClearSelfLink:    req.SelfLink != nil && len(req.SelfLink) == 0,
	})
	if err != nil {
		l.Errorw("更新个人信息：RPC 调用失败",
			logx.Field("rpc", "UpdateSelfInfo"),
			logx.Field("user-id", id),
			logx.Field("error", err),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.Code != 0 {
		l.Errorw("更新个人信息：RPC 返回业务失败",
			logx.Field("rpc", "UpdateSelfInfo"),
			logx.Field("user-id", id),
			logx.Field("code", rep.Code),
			logx.Field("status", rep.Status),
		)
		return failResponse(resp, rep.Message, errcode.InvalidParam, int(rep.Code))
	}

	l.Infow("更新个人信息成功",
		logx.Field("user-id", id),
	)
	return successResponse(resp, "个人信息更新成功！")
}
