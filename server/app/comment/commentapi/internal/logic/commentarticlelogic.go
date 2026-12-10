// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/comment/commentapi/internal/svc"
	"Noviterra/server/app/comment/commentapi/internal/types"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type (
	commentArticleCommentModel interface {
		CreateComment(ctx context.Context, in *commentrpc.CommentRequest, opts ...grpc.CallOption) (*commentrpc.CommentResponse, error)
	}

	commentArticleCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}

	commentArticleServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
)

type CommentArticleLogic struct {
	logx.Logger
	ctx                     context.Context
	commentModel            commentArticleCommentModel
	ctxdata                 collectArticleCtxData
	serviceTokenInterceptor commentArticleServiceTokenInterceptor
}

// 对一篇文章进行评论
func NewCommentArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CommentArticleLogic {
	return &CommentArticleLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		commentModel:            svcCtx.CommentModel,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *CommentArticleLogic) CommentArticle(req *types.CommentArticleRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	resp = new(types.Response)

	if err := Validate.Struct(*req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			l.Errorw("发表评论：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return failResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("发表评论：参数校验失败",
			logx.Field("error", err),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	// 身份校验
	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("发表评论：身份校验失败")
		return failResponse(resp, "信息校验失败！", errcode.InvalidParam, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", id,
	)

	rep, err := l.commentModel.CreateComment(ctx, &commentrpc.CommentRequest{
		Address:   req.Comment.Address,
		ParentID:  req.Comment.ParentID,
		SpeakerID: id,
		Content:   req.Comment.Content,
	})
	if err != nil {
		l.Errorw("发表评论：RPC 调用失败",
			logx.Field("rpc", "CreateComment"),
			logx.Field("user-id", id),
			logx.Field("address", req.Comment.Address),
			logx.Field("parent-id", req.Comment.ParentID),
			logx.Field("error", err),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.Resp.Code != 0 {
		l.Errorw("发表评论：RPC 返回业务失败",
			logx.Field("rpc", "CreateComment"),
			logx.Field("user-id", id),
			logx.Field("address", req.Comment.Address),
			logx.Field("parent-id", req.Comment.ParentID),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
		)
		return failResponse(resp, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
	}

	l.Infow("发表评论成功",
		logx.Field("user-id", id),
		logx.Field("address", req.Comment.Address),
		logx.Field("parent-id", req.Comment.ParentID),
	)
	return successResponse(resp, rep.Resp.Message)
}
