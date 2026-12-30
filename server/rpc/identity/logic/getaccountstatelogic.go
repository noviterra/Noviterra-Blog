package logic

import (
	"context"

	"Noviterra/server/rpc/identity/svc"
	"Noviterra/server/rpc/identity/types/identityrpc"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetAccountStateLogic struct {
	ctx context.Context
	svc *svc.ServiceContext
}

func NewGetAccountStateLogic(ctx context.Context, s *svc.ServiceContext) *GetAccountStateLogic {
	return &GetAccountStateLogic{ctx: ctx, svc: s}
}

func (l *GetAccountStateLogic) GetAccountState(*identityrpc.GetAccountStateRequest) (*identityrpc.GetAccountStateResponse, error) {
	id := l.svc.Ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		return nil, status.Error(codes.Unauthenticated, "缺少账号身份")
	}
	repo := l.svc.IdentityRepository
	failed := status.Error(codes.Internal, "账号校验失败")
	exists, err := repo.CheckIDExists(l.ctx, id)
	if err != nil {
		return nil, failed
	}
	out := &identityrpc.GetAccountStateResponse{Exists: exists}
	if !exists {
		return out, nil
	}
	state, err := repo.GetUserAccountStatus(l.ctx, id)
	if err != nil {
		return nil, failed
	}
	if state != 0 {
		out.Disabled = true
		return out, nil
	}
	role, err := repo.GetUserRole(l.ctx, id)
	if err != nil {
		return nil, failed
	}
	out.Role = int32(role)
	return out, nil
}
