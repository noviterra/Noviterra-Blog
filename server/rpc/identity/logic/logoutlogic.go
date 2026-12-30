package logic

import (
	"context"

	"Noviterra/server/rpc/identity/svc"
	"Noviterra/server/rpc/identity/types/identityrpc"
)

type LogoutLogic struct{ revokeTokenLogic }

func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{newRevokeTokenLogic(ctx, svcCtx)}
}

func (l *LogoutLogic) Logout(in *identityrpc.LogoutRequest) (*identityrpc.Response, error) {
	return l.revoke(in.GetRefreshToken(), false)
}
