// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type (
	getAboutSiteModel interface {
		GetAboutData(ctx context.Context, in *siterpc.AboutRequest,
			opts ...grpc.CallOption) (*siterpc.AboutDataResponse, error)
	}
	getAboutServiveTokenInterceptor interface {
		GetServiceTokenInConf() string
		GetSkipTokenInConf() string
	}
	GetAboutDataLogic struct {
		logx.Logger
		ctx                     context.Context
		siteModel               getAboutSiteModel
		serviceTokenInterceptor getAboutServiveTokenInterceptor
	}
)

func NewGetAboutDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAboutDataLogic {
	return &GetAboutDataLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		siteModel:               svcCtx.SiteModel,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *GetAboutDataLogic) GetAboutData(req *types.GetAboutDataRequest) (resp *types.GetAboutDataResponse, err error) {
	resp = new(types.GetAboutDataResponse)

	if err := Validate.Struct(*req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			l.Errorw("获取关于数据：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return l.failGetAboutDataResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("获取关于数据：参数校验失败")
		return l.failGetAboutDataResponse(resp, err.Error(), errcode.InvalidParam, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"skip-token", l.serviceTokenInterceptor.GetSkipTokenInConf(),
	)

	rep, err := l.siteModel.GetAboutData(ctx, &siterpc.AboutRequest{Field: req.Field})
	if err != nil {
		l.Errorw("返回关于数据：RPC 返回业务失败",
			logx.Field("rpc", "GetAboutData"),
			logx.Field("field", req.Field),
			logx.Field("error", err),
		)
		return l.failGetAboutDataResponse(resp, err.Error(), errcode.InvalidParam, errcode.Failed)
	}

	if rep == nil || rep.Resp == nil {
		l.Errorw("返回关于数据：RPC 响应为空", logx.Field("field", req.Field))
		return l.failGetAboutDataResponse(resp, "站点服务未返回数据", errcode.InternalError, errcode.ServerFailure)
	}

	if rep.Resp.Code != errcode.Success {
		l.Errorw("返回关于数据：RPC 返回业务失败",
			logx.Field("rpc", "GetAboutData"),
			logx.Field("field", req.Field),
			logx.Field("message", rep.Resp.Message),
			logx.Field("status", rep.Resp.Status),
			logx.Field("code", rep.Resp.Code),
		)
		return l.failGetAboutDataResponse(resp, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
	}

	if rep.AboutData == nil {
		l.Errorw("返回关于数据：RPC 数据体为空", logx.Field("field", req.Field))
		return l.failGetAboutDataResponse(resp, "站点服务未返回内容", errcode.InternalError, errcode.ServerFailure)
	}

	l.Info("关于数据返回成功！",
		logx.Field("field", req.Field),
	)
	return l.successGetAboutDataResponse(resp, rep)
}

func (l *GetAboutDataLogic) successGetAboutDataResponse(resp *types.GetAboutDataResponse,
	rep *siterpc.AboutDataResponse) (*types.GetAboutDataResponse, error) {
	if resp == nil {
		resp = new(types.GetAboutDataResponse)
	}

	resp.Field = rep.AboutData.Field
	resp.Information = rep.AboutData.Information
	resp.Title = rep.AboutData.Title
	resp.Content = rep.AboutData.Content

	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "数据加载完成！",
	}

	return resp, nil
}

func (l *GetAboutDataLogic) failGetAboutDataResponse(resp *types.GetAboutDataResponse,
	msg string, status, code int) (*types.GetAboutDataResponse, error) {
	if resp == nil {
		resp = new(types.GetAboutDataResponse)
	}

	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}
