package logic

import (
	"context"

	"Noviterra/server/app/comment/commentrpc/internal/svc"
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCommentAdminListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCommentAdminListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCommentAdminListLogic {
	return &GetCommentAdminListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 后台读取全部有效评论
func (l *GetCommentAdminListLogic) GetCommentAdminList(in *commentrpc.GetCommentAdminListRequest) (*commentrpc.GetCommentAdminListResponse, error) {
	out := &commentrpc.GetCommentAdminListResponse{
		Comments: make([]*commentrpc.CommentAdminInfo, 0),
	}
	if denied := requireCommentModerator(
		l.Logger,
		l.ctx,
		l.svcCtx,
		errcode.GetCommentAdminListFail,
	); denied != nil {
		out.Resp = denied
		return out, nil
	}
	if in.GetPage() < 1 || in.GetPageSize() < 1 || in.GetPageSize() > 100 {
		out.Resp = commentFailure(
			"分页参数无效",
			errcode.InvalidParam,
			errcode.GetCommentAdminListFail,
		)
		return out, nil
	}
	rows, total, err := l.svcCtx.CommentRepository.ListCommentsAdmin(
		l.ctx,
		int(in.GetPage()),
		int(in.GetPageSize()),
	)
	if err != nil {
		l.Errorw("后台读取评论列表失败",
			logx.Field("page", in.GetPage()),
			logx.Field("page-size", in.GetPageSize()),
			logx.Field("error", err),
		)
		out.Resp = commentFailure(
			"评论列表加载失败",
			errcode.InternalError,
			errcode.GetCommentAdminListFail,
		)
		return out, nil
	}
	out.Comments = make([]*commentrpc.CommentAdminInfo, 0, len(rows))
	for _, row := range rows {
		out.Comments = append(out.Comments, commentAdminDTO(row))
	}
	out.TotalCount = total
	out.Resp = commentSuccess(l.Logger, "评论列表加载成功")
	return out, nil
}
