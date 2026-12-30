package logic

import (
	"context"

	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/site/svc"
	"Noviterra/server/rpc/site/types/siterpc"

	"go.uber.org/zap"
)

type GetAboutDataLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAboutDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAboutDataLogic {
	return &GetAboutDataLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 返回关于一栏中的内容
func (l *GetAboutDataLogic) GetAboutData(in *siterpc.AboutRequest) (*siterpc.AboutDataResponse, error) {
	resp := new(siterpc.AboutDataResponse)

	field := validate.NewSiteValidate().ValidateAbout(in.Field)
	if field == "" {
		return l.svcCtx.SiteResponse.FailAboutDataResponse(resp, "数据加载失败，不存在的路径！", errcode.InvalidParam, errcode.Failed)
	}

	return l.svcCtx.SiteResponse.SuccessAboutDataResponse(resp, field)
}
