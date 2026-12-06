package logic

import (
	"context"

	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type AccessDashboardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAccessDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AccessDashboardLogic {
	return &AccessDashboardLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 访问后台界面
func (l *AccessDashboardLogic) AccessDashboard(in *siterpc.AccessDashboardRequest) (*siterpc.Response, error) {
	// todo: add your logic here and delete this line

	return &siterpc.Response{}, nil
}
