// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"Noviterra/server/app/user/userapi/internal/svc"
	"Noviterra/server/app/user/userapi/internal/types"
	"Noviterra/server/app/user/userrpc/types/userrpc"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/pkg/storage/cache"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type GetPublicUserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取公开用户资料
func NewGetPublicUserInfoLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *GetPublicUserInfoLogic {
	return &GetPublicUserInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetPublicUserInfoLogic) GetPublicUserInfo(
	req *types.PublicUserInfoRequest,
) (*types.PublicUserInfoResponse, error) {
	resp := new(types.PublicUserInfoResponse)
	if err := Validate.Struct(req); err != nil {
		l.Debugw("获取公开用户资料：参数校验失败",
			logx.Field("user-id", req.ID),
		)
		return l.fail(resp, "用户 ID 无效", errcode.InvalidParam, errcode.ValidateUserInfoFail), nil
	}

	ctx := metadata.AppendToOutgoingContext(
		l.ctx,
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"skip-token", l.svcCtx.ServiceTokenInterceptor.GetSkipTokenInConf(),
	)
	rep, err := l.svcCtx.UserModel.GetPublicUserInfo(
		ctx,
		&userrpc.GetUserInfoRequest{ID: req.ID},
	)
	if err != nil || rep.GetResp().GetStatus() == 0 {
		l.Errorw("获取公开用户资料：RPC 调用失败",
			logx.Field("user-id", req.ID),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return l.fail(
			resp,
			"用户资料暂时不可用",
			errcode.BadGateway,
			errcode.GetUserInfoFail,
		), nil
	}
	if rep.GetResp().GetCode() != errcode.Success {
		l.Debugw("获取公开用户资料：RPC 返回业务失败",
			logx.Field("user-id", req.ID),
			logx.Field("status", rep.GetResp().GetStatus()),
			logx.Field("code", rep.GetResp().GetCode()),
		)
		return l.fail(
			resp,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		), nil
	}

	data := rep.GetData()
	resp.Info = types.PublicUserInfo{
		ID:               data.GetID(),
		Role:             int(data.GetRole()),
		Username:         data.GetUserName(),
		Avatar:           data.GetAvatar(),
		Age:              int(data.GetAge()),
		Gender:           int(data.GetGender()),
		SelfIntroduction: data.GetSelfIntroduction(),
		SelfLink:         apiSelfLinks(data.GetSelfLink()),
	}
	// 公开资料只读作者本人的省市缓存，不对访问者进行定位。
	if store := l.svcCtx.LocationCache; store != nil {
		location, err := loadProfileExtra(l.ctx, locationTimeout, func(ctx context.Context) (cache.IPLocation, error) {
			return store.GetUserLocation(ctx, data.GetID())
		})
		if err != nil {
			l.Errorw("获取公开用户资料：读取省市失败", logx.Field("user-id", data.GetID()), logx.Field("error", err))
		} else {
			resp.Info.Province, resp.Info.City = location.Province, location.City
		}
	} else {
		l.Errorw("获取公开用户资料：省市缓存未初始化", logx.Field("user-id", data.GetID()))
	}
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "用户资料加载完成",
	}
	l.Debugw("获取公开用户资料成功",
		logx.Field("user-id", resp.Info.ID),
	)
	return resp, nil
}

func (l *GetPublicUserInfoLogic) fail(
	resp *types.PublicUserInfoResponse,
	msg string,
	status, code int,
) *types.PublicUserInfoResponse {
	resp.Info = types.PublicUserInfo{}
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}
	return resp
}
