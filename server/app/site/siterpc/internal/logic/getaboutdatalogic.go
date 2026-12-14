package logic

import (
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	aboutSiteValidate interface {
		ValidateAbout(field string) string
	}
	aboutSiteResponse interface {
		SuccessAboutDataResponse(resp *siterpc.AboutDataResponse, field string) (*siterpc.AboutDataResponse, error)
		FailAboutDataResponse(resp *siterpc.AboutDataResponse,
			msg string, status int32, code int64) (*siterpc.AboutDataResponse, error)
	}
	GetAboutDataLogic struct {
		ctx context.Context
		logx.Logger
		siteValidate aboutSiteValidate
		siteResponse aboutSiteResponse
	}
)

func NewGetAboutDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAboutDataLogic {
	return &GetAboutDataLogic{
		ctx:          ctx,
		Logger:       logx.WithContext(ctx),
		siteValidate: svcCtx.SiteValidate,
		siteResponse: svcCtx.SiteResponse,
	}
}

// 返回关于一栏中的内容
func (l *GetAboutDataLogic) GetAboutData(in *siterpc.AboutRequest) (*siterpc.AboutDataResponse, error) {
	resp := new(siterpc.AboutDataResponse)

	field := l.siteValidate.ValidateAbout(in.Field)
	if field == "" {
		return l.siteResponse.FailAboutDataResponse(resp, "数据加载失败，不存在的路径！", errcode.InvalidParam, errcode.Failed)
	}

	return l.siteResponse.SuccessAboutDataResponse(resp, field)
}
