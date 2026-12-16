// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/user/userapi/internal/svc"
	"Noviterra/server/app/user/userapi/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetServerOwnerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 返回当前网站站主账号
func NewGetServerOwnerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetServerOwnerLogic {
	return &GetServerOwnerLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetServerOwnerLogic) GetServerOwner() (resp *types.GetHostIDResponse, err error) {
	var hostID string
	if l.svcCtx.Config.Station.ServerOwner != "" {
		hostID = l.svcCtx.Config.Station.ServerOwner
	} else {
		hostID = "noviterra"
	}

	err = nil
	resp = &types.GetHostIDResponse{
		HostID: hostID,
		Resp: types.Response{
			Status:  errcode.RequestSuccess,
			Code:    errcode.Success,
			Message: "站主ID返回成功！",
		},
	}

	return resp, nil
}
