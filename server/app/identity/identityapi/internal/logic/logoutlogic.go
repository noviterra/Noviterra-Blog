package logic

import (
	"context"

	"Noviterra/server/app/identity/identityapi/internal/svc"
	"Noviterra/server/app/identity/identityapi/internal/types"
)

type LogoutLogic struct{ revokeTokenLogic }

func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{newRevokeTokenLogic(ctx, svcCtx)}
}

func (l *LogoutLogic) Logout(req *types.LogoutRequest) (*types.Response, error) {
	return l.logout(req), nil
}
