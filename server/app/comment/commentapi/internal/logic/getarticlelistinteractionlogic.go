// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/comment/commentapi/internal/svc"
	"Noviterra/server/app/comment/commentapi/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type (
	getArticleListInteractionServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
		GetSkipTokenInConf() string
	}
	getArticleListInteractioCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	getArticleListInteractionCommentModel interface {
		GetArticleListInteraction(ctx context.Context,
			in *commentrpc.GetArticleListInteractionRequest, opts ...grpc.CallOption) (*commentrpc.GetArticleListInteractionResponse, error)
	}
	GetArticleListInteractionLogic struct {
		logx.Logger
		ctx                     context.Context
		serviceTokenInterceptor getArticleListInteractionServiceTokenInterceptor
		commentModel            getArticleListInteractionCommentModel
		ctxdata                 getArticleListInteractioCtxdata
	}
)

// 得到文章列表的互动信息内容
func NewGetArticleListInteractionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArticleListInteractionLogic {
	return &GetArticleListInteractionLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		commentModel:            svcCtx.CommentModel,
		ctxdata:                 svcCtx.CtxData,
	}
}

func (l *GetArticleListInteractionLogic) GetArticleListInteraction(req *types.GetArticleListInteractionRequest) (resp *types.GetArticleListInteractionResponse, err error) {
	resp = new(types.GetArticleListInteractionResponse)
	articleCount := 0
	if req != nil {
		articleCount = len(req.ArticleIDs)
	}

	if err := Validate.Struct(req); err != nil {
		l.Errorw("获取文章列表互动信息：参数校验失败",
			logx.Field("article-count", articleCount),
			logx.Field("error", err),
		)
		return l.failGetArticleListInteraction(resp, err.Error(),
			errcode.InvalidParam, errcode.GetArticleInteractionFail)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
	)

	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	authenticated := userID != ""
	if userID == "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "skip-token", l.serviceTokenInterceptor.GetSkipTokenInConf())
	} else {
		ctx = metadata.AppendToOutgoingContext(ctx, "user-id", userID)
	}

	rep, err := l.commentModel.GetArticleListInteraction(ctx, &commentrpc.GetArticleListInteractionRequest{
		ArticleIDs: req.ArticleIDs,
	})

	if err != nil {
		l.Errorw("获取文章列表互动信息：RPC 调用失败",
			logx.Field("rpc", "GetArticleListInteraction"),
			logx.Field("article-count", articleCount),
			logx.Field("authenticated", authenticated),
			logx.Field("error", err),
		)
		return l.failGetArticleListInteraction(resp, err.Error(),
			errcode.InvalidParam, errcode.InvalidParam)
	}

	if rep.Resp.Code != errcode.Success {
		l.Errorw("获取文章列表互动信息：RPC 返回业务失败",
			logx.Field("rpc", "GetArticleListInteraction"),
			logx.Field("article-count", articleCount),
			logx.Field("authenticated", authenticated),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
			logx.Field("message", rep.Resp.Message),
		)
		return l.failGetArticleListInteraction(resp, rep.Resp.Message,
			int(rep.Resp.Status), int(rep.Resp.Code))
	}

	failedCount := 0
	for _, articleInteraction := range rep.ArticleInteractions {
		if articleInteraction.Err {
			failedCount++
		}
	}
	l.Infow("获取文章列表互动信息成功",
		logx.Field("article-count", articleCount),
		logx.Field("result-count", len(rep.ArticleInteractions)),
		logx.Field("failed-count", failedCount),
		logx.Field("authenticated", authenticated),
	)
	return l.successGetArticleListInteraction(resp, rep)
}

func (l *GetArticleListInteractionLogic) successGetArticleListInteraction(resp *types.GetArticleListInteractionResponse,
	rep *commentrpc.GetArticleListInteractionResponse) (*types.GetArticleListInteractionResponse, error) {
	resp.Logined = rep.Logined

	for _, articleInteraction := range rep.ArticleInteractions {
		var a types.ArticleInteraction
		a.ArticleID = articleInteraction.ArticleID
		a.Liked = articleInteraction.Liked
		a.Collected = articleInteraction.Collected
		a.LikeCount = articleInteraction.LikeCount
		a.CollectCount = articleInteraction.CollectCount
		a.ViewCount = articleInteraction.ViewCount
		a.Err = articleInteraction.Err

		resp.ArticleInteractions = append(resp.ArticleInteractions, a)
	}

	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "数据加载完成！",
	}

	return resp, nil
}

func (l *GetArticleListInteractionLogic) failGetArticleListInteraction(resp *types.GetArticleListInteractionResponse,
	msg string, status, code int) (*types.GetArticleListInteractionResponse, error) {
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}
