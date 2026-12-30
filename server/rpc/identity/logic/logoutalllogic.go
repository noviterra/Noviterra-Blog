package logic

import (
	"context"

	"Noviterra/server/rpc/identity/svc"
	"Noviterra/server/rpc/identity/types/identityrpc"
)

type LogoutAllLogic struct{ revokeTokenLogic }

func NewLogoutAllLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutAllLogic {
	return &LogoutAllLogic{newRevokeTokenLogic(ctx, svcCtx)}
}

func (l *LogoutAllLogic) LogoutAll(in *identityrpc.LogoutAllRequest) (*identityrpc.Response, error) {
	return l.revoke(in.GetAccessToken(), true)
}
