package logic

import (
	"context"

	"Noviterra/server/app/identity/identityrpc/internal/svc"
	"Noviterra/server/app/identity/identityrpc/types/identityrpc"
)

type LogoutLogic struct{ revokeTokenLogic }

func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{newRevokeTokenLogic(ctx, svcCtx)}
}

func (l *LogoutLogic) Logout(in *identityrpc.LogoutRequest) (*identityrpc.Response, error) {
	return l.revoke(in.GetRefreshToken(), false)
}
