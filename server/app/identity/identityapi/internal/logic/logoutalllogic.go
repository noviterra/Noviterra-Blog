package logic

import (
	"context"

	"Noviterra/server/app/identity/identityapi/internal/svc"
	"Noviterra/server/app/identity/identityapi/internal/types"
)

type LogoutAllLogic struct{ revokeTokenLogic }

func NewLogoutAllLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutAllLogic {
	return &LogoutAllLogic{newRevokeTokenLogic(ctx, svcCtx)}
}

func (l *LogoutAllLogic) LogoutAll(req *types.LogoutAllRequest) (*types.Response, error) {
	return l.logoutAll(req), nil
}
