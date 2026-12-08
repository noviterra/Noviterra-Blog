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
	"google.golang.org/grpc/status"
)

type (
	changPasswordByEmailUserModel interface {
		ChangeSelfPasswordByEmail(ctx context.Context, resp *userrpc.ChangePasswordByEmailRequest,
			opts ...grpc.CallOption) (*userrpc.Response, error)
	}
	changePasswordByEmailCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	changePasswordByEmailServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
)

type ChangePasswordByEmailLogic struct {
	logx.Logger
	ctx                     context.Context
	userModel               changPasswordByEmailUserModel
	ctxdata                 changePasswordByEmailCtxData
	serviceTokenInterceptor changePasswordByEmailServiceTokenInterceptor
}

func NewChangePasswordByEmailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangePasswordByEmailLogic {
	return &ChangePasswordByEmailLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		userModel:               svcCtx.UserModel,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *ChangePasswordByEmailLogic) ChangePasswordByEmail(req *types.ChangePasswordByEmailRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	resp = new(types.Response)

	if err := Validate.Struct(*req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			l.Errorw("通过邮箱修改密码：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return failResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("通过邮箱修改密码：参数校验失败")
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("通过邮箱修改密码：身份校验失败")
		return failResponse(resp, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
	}

	// 需保证请求用户与被操作用户是同一个 则传入id
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", id,
	)

	rep, err := l.userModel.ChangeSelfPasswordByEmail(ctx, &userrpc.ChangePasswordByEmailRequest{
		ID:               id,
		Email:            req.Email,
		VerificationCode: req.VerificationCode,
		NewPassword:      req.NewPassword,
	})

	if err != nil {
		l.Errorw("通过邮箱修改密码：RPC 调用失败",
			logx.Field("rpc", "ChangeSelfPasswordByEmail"),
			logx.Field("user-id", id),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	if rep.Code != 0 {
		l.Errorw("通过邮箱修改密码：RPC 返回业务失败",
			logx.Field("rpc", "ChangeSelfPasswordByEmail"),
			logx.Field("user-id", id),
			logx.Field("code", rep.Code),
			logx.Field("status", rep.Status),
		)
		return failResponse(resp, resp.Message, errcode.InvalidParam, errcode.Failed)
	}

	l.Infow("通过邮箱修改密码成功",
		logx.Field("user-id", id),
	)
	return successResponse(resp, "密码修改成功！")
}
