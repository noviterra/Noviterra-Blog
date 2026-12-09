// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"Noviterra/server/app/comment/commentapi/internal/svc"
	"Noviterra/server/app/comment/commentapi/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetLegacyTopCommentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetLegacyTopCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetLegacyTopCommentLogic {
	return &GetLegacyTopCommentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetLegacyTopCommentLogic) GetLegacyTopComment(req *types.GetTopCommentRequest) (resp *types.GetTopCommentResponse, err error) {
	return NewGetTopCommentLogic(l.ctx, l.svcCtx).GetTopComment(req)
}
