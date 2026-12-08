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

type registerIdentityModel interface {
	Register(ctx context.Context, in *identityrpc.RegisterRequest, opts ...grpc.CallOption) (*identityrpc.Response, error)
}

type registerServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
	GetSkipTokenInConf() string
}

type RegisterLogic struct {
	logx.Logger
	ctx                     context.Context
	identityModel           registerIdentityModel
	serviceTokenInterceptor registerServiceTokenInterceptor
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		identityModel:           svcCtx.IdentityModel,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	//fmt.Println("======server/app/user/api/registerlogic.go======")
	resp = new(types.Response)

	// binding tag验证
	if err := Validate.Struct(*req); err != nil {
		// 解析错误类型
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			l.Errorw("注册账号：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return failResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("注册账号：参数校验失败")
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"skip-token", l.serviceTokenInterceptor.GetSkipTokenInConf(),
	)

	rep, err := l.identityModel.Register(ctx, &identityrpc.RegisterRequest{
		ID:               req.ID,
		Password:         req.Password,
		Email:            req.Email,
		VerifPassword:    req.VerifPassword,
		VerificationCode: req.VerificationCode,
	})

	if err != nil {
		l.Errorw("注册账号：RPC 调用失败",
			logx.Field("rpc", "Register"),
			logx.Field("user-id", req.ID),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.Code != 0 {
		l.Errorw("注册账号：RPC 返回业务失败",
			logx.Field("rpc", "Register"),
			logx.Field("user-id", req.ID),
			logx.Field("code", rep.Code),
			logx.Field("status", rep.Status),
		)
		return failResponse(resp, rep.Message, int(rep.Status), int(rep.Code))
	}

	l.Infow("注册账号成功",
		logx.Field("user-id", req.ID),
	)
	return successResponse(resp, "账号注册成功！")
}
