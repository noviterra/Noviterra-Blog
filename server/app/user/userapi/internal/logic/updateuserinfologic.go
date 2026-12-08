// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/user/userapi/internal/svc"
	"Noviterra/server/app/user/userapi/internal/types"
	"Noviterra/server/app/user/userrpc/types/userrpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type (
	updateUserInfoUserModel interface {
		UpdateSelfInfo(ctx context.Context, in *userrpc.UpdateUserInfoRequest, opts ...grpc.CallOption) (*userrpc.Response, error)
	}
	updateUserInfoCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	updateUserServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
)

type UpdateUserInfoLogic struct {
	logx.Logger
	ctx                     context.Context
	userModel               updateUserInfoUserModel
	ctxdata                 updateUserInfoCtxData
	serviceTokenInterceptor updateUserServiceTokenInterceptor
}

func NewUpdateUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserInfoLogic {
	return &UpdateUserInfoLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		userModel:               svcCtx.UserModel,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *UpdateUserInfoLogic) UpdateUserInfo(req *types.UpdateUserInfoRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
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

	// 从上下文中获取用户ID 经过了鉴权中间件获取
	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("更新个人信息：身份校验失败")
		return failResponse(resp, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", id,
	)

	rep, err := l.userModel.UpdateSelfInfo(ctx, &userrpc.UpdateUserInfoRequest{
		ID:               id,
		UserName:         req.Username,
		Avatar:           req.Avatar,
		Age:              int64(req.Age),
		Gender:           int64(req.Gender),
		SelfIntroduction: req.SelfIntroduction,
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
	return successResponse(resp, "文章信息更新成功！")
}
