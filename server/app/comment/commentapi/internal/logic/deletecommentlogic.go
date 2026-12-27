// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"Noviterra/server/app/comment/commentapi/internal/svc"
	"Noviterra/server/app/comment/commentapi/internal/types"
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type DeleteCommentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 后台删除评论及其回复树
func NewDeleteCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCommentLogic {
	return &DeleteCommentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteCommentLogic) DeleteComment(req *types.DeleteCommentRequest) (resp *types.Response, err error) {
	out := new(types.Response)
	if err := Validate.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			return failResponse(
				out,
				TypeName[errs[0].Field()]+"格式错误！",
				errcode.InvalidParam,
				errcode.DeleteCommentFail,
			)
		}
		return failResponseWithErr(out, err, errcode.InvalidParam, errcode.DeleteCommentFail)
	}
	userID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if userID == "" {
		return failResponse(out, "请先登录账号", errcode.Unauthorized, errcode.DeleteCommentFail)
	}
	ctx := metadata.AppendToOutgoingContext(
		l.ctx,
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", userID,
	)
	rep, err := l.svcCtx.CommentModel.DeleteComment(ctx, &commentrpc.DeleteCommentRequest{
		CommentID: req.ID,
	})
	if err != nil {
		l.Errorw("后台删除评论：RPC 调用失败",
			logx.Field("rpc", "DeleteComment"),
			logx.Field("comment-id", req.ID),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return failResponse(out, "评论删除失败", errcode.InternalError, errcode.DeleteCommentFail)
	}
	if rep == nil || rep.GetStatus() == 0 {
		l.Errorw("后台删除评论：RPC 响应为空或状态无效",
			logx.Field("comment-id", req.ID),
		)
		return failResponse(out, "评论删除失败", errcode.InternalError, errcode.DeleteCommentFail)
	}
	if rep.GetCode() != errcode.Success {
		l.Errorw("后台删除评论：RPC 返回业务失败",
			logx.Field("comment-id", req.ID),
			logx.Field("code", rep.GetCode()),
			logx.Field("status", rep.GetStatus()),
		)
		return failResponse(
			out,
			rep.GetMessage(),
			int(rep.GetStatus()),
			int(rep.GetCode()),
		)
	}
	l.Infow("后台删除评论成功", logx.Field("comment-id", req.ID))
	return successResponse(out, rep.GetMessage())
}
