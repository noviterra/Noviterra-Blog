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
	unBlackListUserModel interface {
		UnBlackUser(ctx context.Context, in *userrpc.UnBlackUserRequest, opts ...grpc.CallOption) (*userrpc.Response, error)
	}
	unBlackListUserCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
		GetUserRoleFromContext(ctx context.Context) int
	}
	unBlackListUserServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
)

type UnblacklistUserLogic struct {
	logx.Logger
	ctx                     context.Context
	userModel               unBlackListUserModel
	ctxdata                 unBlackListUserCtxData
	serviceTokenInterceptor unBlackListUserServiceTokenInterceptor
}

func NewUnblacklistUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UnblacklistUserLogic {
	return &UnblacklistUserLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		userModel:               svcCtx.UserModel,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *UnblacklistUserLogic) UnblacklistUser(req *types.UnblacklistUserRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	resp = new(types.Response)

	if err := Validate.Struct(*req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			l.Errorw("解封用户：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return failResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("解封用户：参数校验失败",
			logx.Field("error", err),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	// 通过鉴权中间件 从上下文中获取操作人员的ID与身份
	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	role := l.ctxdata.GetUserRoleFromContext(l.ctx)
	if role == -1 || id == "" {
		l.Errorw("解封用户：身份校验失败",
			logx.Field("operator-id", id),
			logx.Field("operator-role", role),
		)
		return failResponse(resp, "未登录，身份验证失败！", errcode.Unauthorized, errcode.Failed)
	}
	if role < 1 {
		l.Errorw("解封用户：操作权限不足",
			logx.Field("operator-id", id),
			logx.Field("operator-role", role),
			logx.Field("target-user-id", req.ID),
		)
		return failResponse(resp, "权限不足，无法解封用户！", errcode.Unauthorized, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", id,
	)

	rep, err := l.userModel.UnBlackUser(ctx, &userrpc.UnBlackUserRequest{
		ID:       req.ID,
		Operator: id,
	})
	if err != nil {
		l.Errorw("解封用户：RPC 调用失败",
			logx.Field("rpc", "UnBlackUser"),
			logx.Field("operator-id", id),
			logx.Field("operator-role", role),
			logx.Field("target-user-id", req.ID),
			logx.Field("error", err),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.Code != 0 {
		l.Errorw("解封用户：RPC 返回业务失败",
			logx.Field("rpc", "UnBlackUser"),
			logx.Field("operator-id", id),
			logx.Field("operator-role", role),
			logx.Field("target-user-id", req.ID),
			logx.Field("code", rep.Code),
			logx.Field("status", rep.Status),
		)
		return failResponse(resp, rep.Message, errcode.InvalidParam, int(rep.Code))
	}

	l.Infow("解封用户成功",
		logx.Field("operator-id", id),
		logx.Field("operator-role", role),
		logx.Field("target-user-id", req.ID),
	)
	return successResponse(resp, "用户解封成功！")
}
