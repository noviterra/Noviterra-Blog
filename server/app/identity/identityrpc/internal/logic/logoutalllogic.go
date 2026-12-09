package logic

import (
	"context"

	"Noviterra/server/app/identity/identityrpc/internal/svc"
	"Noviterra/server/app/identity/identityrpc/types/identityrpc"
)

type LogoutAllLogic struct{ revokeTokenLogic }

func NewLogoutAllLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutAllLogic {
	return &LogoutAllLogic{newRevokeTokenLogic(ctx, svcCtx)}
}

func (l *LogoutAllLogic) LogoutAll(in *identityrpc.LogoutAllRequest) (*identityrpc.Response, error) {
	return l.revoke(in.GetAccessToken(), true)
}
