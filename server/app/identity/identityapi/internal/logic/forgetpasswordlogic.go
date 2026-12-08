// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/identity/identityapi/internal/svc"
	"Noviterra/server/app/identity/identityapi/internal/types"
	"Noviterra/server/app/identity/identityrpc/types/identityrpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type forgetPasswordIdentityModel interface {
	ForgetPassword(ctx context.Context, in *identityrpc.ForgetPasswordRequest, opts ...grpc.CallOption) (*identityrpc.Response, error)
}

type forgetPasswordServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
}
type ForgetPasswordLogic struct {
	logx.Logger
	ctx                     context.Context
	indetityModel           forgetPasswordIdentityModel
	serviceTokenInterceptor forgetPasswordServiceTokenInterceptor
}

func NewForgetPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ForgetPasswordLogic {
	return &ForgetPasswordLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		indetityModel:           svcCtx.IdentityModel,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *ForgetPasswordLogic) ForgetPassword(req *types.ForgetPasswordRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	resp = new(types.Response)

	if err := Validate.Struct(*req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			l.Errorw("重置密码：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return failResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("重置密码：参数校验失败")
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", req.ID,
	)

	rep, err := l.indetityModel.ForgetPassword(ctx, &identityrpc.ForgetPasswordRequest{
		ID:               req.ID,
		Email:            req.Email,
		VerificationCode: req.VerificationCode,
		NewPassword:      req.NewPassword,
		VerifPassword:    req.VerifPassowrd,
	})
	if err != nil {
		l.Errorw("重置密码：RPC 调用失败",
			logx.Field("rpc", "ForgetPassword"),
			logx.Field("user-id", req.ID),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.Code != 0 {
		l.Errorw("重置密码：RPC 返回业务失败",
			logx.Field("rpc", "ForgetPassword"),
			logx.Field("user-id", req.ID),
			logx.Field("code", rep.Code),
			logx.Field("status", rep.Status),
		)
		return failResponse(resp, rep.Message, errcode.InvalidParam, int(rep.Code))
	}

	l.Infow("重置密码成功",
		logx.Field("user-id", req.ID),
	)
	return successResponse(resp, "密码重置成功！")
}

func successResponse(resp *types.Response, msg string) (*types.Response, error) {
	if resp == nil {
		resp = new(types.Response)
	}

	resp.Code = errcode.Success
	resp.Message = msg
	resp.Status = errcode.RequestSuccess

	return resp, nil
}

func failResponse(resp *types.Response, msg string, status, code int) (*types.Response, error) {
	if resp == nil {
		resp = new(types.Response)
	}

	resp.Code = code
	resp.Status = status
	resp.Message = msg

	return resp, nil
}

func failResponseWithErr(resp *types.Response, err error, status, code int) (*types.Response, error) {
	if resp == nil {
		resp = new(types.Response)
	}

	resp.Code = code
	resp.Status = status
	resp.Message = "服务失败：" + err.Error()

	return resp, nil
}
