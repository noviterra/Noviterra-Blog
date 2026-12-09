package logic

import (
	"context"

	"Noviterra/server/app/comment/commentapi/internal/svc"
	"Noviterra/server/app/comment/commentapi/internal/types"
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type getArticleInteractionCommentModel interface {
	GetArticleInteraction(ctx context.Context, in *commentrpc.GetArticleInteractionRequest, opts ...grpc.CallOption) (*commentrpc.GetArticleInteractionResponse, error)
}
type getArticleInteractionCtxData interface {
	GetUserIDFromContext(ctx context.Context) string
}
type getArticleInteractionServiceToken interface {
	GetServiceTokenInConf() string
	GetSkipTokenInConf() string
}

type GetArticleInteractionLogic struct {
	logx.Logger
	ctx          context.Context
	commentModel getArticleInteractionCommentModel
	ctxdata      getArticleInteractionCtxData
	serviceToken getArticleInteractionServiceToken
}

func NewGetArticleInteractionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArticleInteractionLogic {
	return &GetArticleInteractionLogic{
		Logger:       logx.WithContext(ctx),
		ctx:          ctx,
		commentModel: svcCtx.CommentModel,
		ctxdata:      svcCtx.CtxData,
		serviceToken: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *GetArticleInteractionLogic) GetArticleInteraction(
	req *types.GetArticleInteractionRequest,
) (*types.GetArticleInteractionResponse, error) {
	resp := &types.GetArticleInteractionResponse{}
	if err := Validate.Struct(req); err != nil {
		resp.Resp = types.Response{
			Status:  errcode.InvalidParam,
			Code:    errcode.GetArticleInteractionFail,
			Message: "文章ID无效",
		}
		return resp, nil
	}
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	ctx := metadata.AppendToOutgoingContext(l.ctx, "service-token", l.serviceToken.GetServiceTokenInConf())
	if userID == "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "skip-token", l.serviceToken.GetSkipTokenInConf())
	} else {
		ctx = metadata.AppendToOutgoingContext(ctx, "user-id", userID)
	}
	rep, err := l.commentModel.GetArticleInteraction(
		ctx,
		&commentrpc.GetArticleInteractionRequest{ArticleID: req.ArticleID},
	)
	if err != nil || rep.GetResp().GetStatus() == 0 {
		l.Errorw("查询文章互动状态：RPC 调用失败或响应不完整",
			logx.Field("article-id", req.ArticleID),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		resp.Resp = types.Response{
			Status:  errcode.InternalError,
			Code:    errcode.GetArticleInteractionFail,
			Message: "互动状态查询失败",
		}
		return resp, nil
	}
	if rep.GetResp().GetCode() != errcode.Success {
		resp.Resp = types.Response{
			Status:  int(rep.GetResp().GetStatus()),
			Code:    int(rep.GetResp().GetCode()),
			Message: rep.GetResp().GetMessage(),
		}
		return resp, nil
	}
	resp.LoggedIn = rep.LoggedIn
	resp.Liked = rep.Liked
	resp.Collected = rep.Collected
	resp.LikeCount = rep.LikeCount
	resp.CollectCount = rep.CollectCount
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: rep.GetResp().GetMessage(),
	}
	return resp, nil
}
