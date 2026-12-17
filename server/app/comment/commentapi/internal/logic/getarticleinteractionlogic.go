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

func (l *GetArticleInteractionLogic) GetArticleInteraction(req *types.GetArticleInteractionRequest) (*types.GetArticleInteractionResponse, error) {
	resp := new(types.GetArticleInteractionResponse)
	articleID := int64(0)
	if req != nil {
		articleID = req.ArticleID
	}

	if err := Validate.Struct(req); err != nil {
		l.Errorw("获取文章互动信息：参数校验失败",
			logx.Field("article-id", articleID),
			logx.Field("error", err),
		)
		resp.Resp = types.Response{
			Status:  errcode.InvalidParam,
			Code:    errcode.GetArticleInteractionFail,
			Message: "文章ID无效",
		}
		return resp, nil
	}

	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	ctx := metadata.AppendToOutgoingContext(
		l.ctx,
		"service-token", l.serviceToken.GetServiceTokenInConf(),
	)

	authenticated := userID != ""
	if userID == "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "skip-token", l.serviceToken.GetSkipTokenInConf())
	} else {
		ctx = metadata.AppendToOutgoingContext(ctx, "user-id", userID)
	}

	rep, err := l.commentModel.GetArticleInteraction(ctx, &commentrpc.GetArticleInteractionRequest{
		ArticleID: req.ArticleID,
	})
	if err != nil {
		l.Errorw("获取文章互动信息：RPC 调用失败",
			logx.Field("rpc", "GetArticleInteraction"),
			logx.Field("article-id", req.ArticleID),
			logx.Field("authenticated", authenticated),
			logx.Field("grpc-code", status.Code(err).String()),
			logx.Field("error", err),
		)
		return l.failGetArticleInteractionResponse(resp, err.Error(),
			errcode.InvalidParam, errcode.Failed)
	}
	if rep.Resp.Code != errcode.Success {
		l.Errorw("获取文章互动信息：RPC 返回业务失败",
			logx.Field("rpc", "GetArticleInteraction"),
			logx.Field("article-id", req.ArticleID),
			logx.Field("authenticated", authenticated),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
			logx.Field("message", rep.Resp.Message),
		)
		resp.Resp = types.Response{
			Status:  int(rep.GetResp().GetStatus()),
			Code:    int(rep.GetResp().GetCode()),
			Message: rep.GetResp().GetMessage(),
		}
		return l.failGetArticleInteractionResponse(resp, rep.Resp.Message,
			int(rep.Resp.Status), int(rep.Resp.Code))
	}

	interaction := rep.GetArticleInteraction()
	l.Infow("获取文章互动信息成功",
		logx.Field("article-id", req.ArticleID),
		logx.Field("authenticated", authenticated),
		logx.Field("liked", interaction.GetLiked()),
		logx.Field("collected", interaction.GetCollected()),
		logx.Field("like-count", interaction.GetLikeCount()),
		logx.Field("collect-count", interaction.GetCollectCount()),
		logx.Field("view-count", interaction.GetViewCount()),
		logx.Field("data-err", interaction.GetErr()),
	)
	return l.successGetArticleInteractionResponse(resp, rep)
}

func (l *GetArticleInteractionLogic) successGetArticleInteractionResponse(resp *types.GetArticleInteractionResponse,
	rep *commentrpc.GetArticleInteractionResponse) (*types.GetArticleInteractionResponse, error) {

	resp.ArticleInteraction.ArticleID = rep.ArticleInteraction.ArticleID
	resp.ArticleInteraction.Liked = rep.ArticleInteraction.Liked
	resp.ArticleInteraction.Collected = rep.ArticleInteraction.Collected
	resp.ArticleInteraction.LikeCount = rep.ArticleInteraction.LikeCount
	resp.ArticleInteraction.CollectCount = rep.ArticleInteraction.CollectCount
	resp.ArticleInteraction.ViewCount = rep.ArticleInteraction.ViewCount
	resp.ArticleInteraction.Err = rep.ArticleInteraction.Err

	resp.LoggedIn = rep.LoggedIn

	resp.Resp = types.Response{
		Message: "数据加载完成！",
		Code:    errcode.Success,
		Status:  errcode.RequestSuccess,
	}

	return resp, nil
}

func (l *GetArticleInteractionLogic) failGetArticleInteractionResponse(resp *types.GetArticleInteractionResponse,
	msg string, status, code int) (*types.GetArticleInteractionResponse, error) {
	resp.Resp = types.Response{
		Message: msg,
		Code:    code,
		Status:  status,
	}

	return resp, nil
}
