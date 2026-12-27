package logic

import (
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetAboutDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAboutDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAboutDataLogic {
	return &GetAboutDataLogic{
		Logger: logx.WithContext(ctx),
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
