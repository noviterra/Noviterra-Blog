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
	changePasswordByIDUserModel interface {
		ChangeSelfPasswordByID(ctx context.Context, in *userrpc.ChangePasswordRequest,
			opts ...grpc.CallOption) (*userrpc.Response, error)
	}
	changePasswordByIDCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	changePasswordByIDServiceTokenIntercptor interface {
		GetServiceTokenInConf() string
	}
)

type ChangePasswordByIDLogic struct {
	logx.Logger
	ctx                     context.Context
	userModel               changePasswordByIDUserModel
	ctxdata                 changePasswordByIDCtxData
	serviceTokenInterceptor changePasswordByIDServiceTokenIntercptor
}

func NewChangePasswordByIDLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangePasswordByIDLogic {
	return &ChangePasswordByIDLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		userModel:               svcCtx.UserModel,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *ChangePasswordByIDLogic) ChangePasswordByID(req *types.ChangePasswordByIDRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	resp = new(types.Response)

	if err := Validate.Struct(*req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			l.Errorw("通过账号修改密码：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return failResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("通过账号修改密码：参数校验失败")
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("通过账号修改密码：身份校验失败")
		return failResponse(resp, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", id,
	)

	rep, err := l.userModel.ChangeSelfPasswordByID(ctx, &userrpc.ChangePasswordRequest{
		ID:          id,
		OldPassword: req.OldPassword,
		NewPassword: req.NewPassword,
	})
	if err != nil {
		l.Errorw("通过账号修改密码：RPC 调用失败",
			logx.Field("rpc", "ChangeSelfPasswordByID"),
			logx.Field("user-id", id),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	if rep.Code != 0 {
		l.Errorw("通过账号修改密码：RPC 返回业务失败",
			logx.Field("rpc", "ChangeSelfPasswordByID"),
			logx.Field("user-id", id),
			logx.Field("code", rep.Code),
			logx.Field("status", rep.Status),
		)
		return failResponse(resp, resp.Message, errcode.InvalidParam, errcode.Failed)
	}

	l.Infow("通过账号修改密码成功",
		logx.Field("user-id", id),
	)
	return successResponse(resp, "密码修改成功！")
}
