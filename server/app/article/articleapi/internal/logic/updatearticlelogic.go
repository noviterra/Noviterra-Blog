// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/article/articleapi/internal/svc"
	"Noviterra/server/app/article/articleapi/internal/types"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type updateArticleModel interface {
	UpdateArticle(ctx context.Context, in *articlerpc.UpdateArticleRequest, opts ...grpc.CallOption) (*articlerpc.Response, error)
}

type updateArticlectxdata interface {
	GetUserIDFromContext(ctx context.Context) string
	GetUserRoleFromContext(ctx context.Context) int
}

type updateArticleServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
}
type UpdateArticleLogic struct {
	logx.Logger
	ctx                     context.Context
	articleModel            updateArticleModel
	ctxdata                 updateArticlectxdata
	serviceTokenInterceptor updateArticleServiceTokenInterceptor
}

func NewUpdateArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateArticleLogic {
	return &UpdateArticleLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		articleModel:            svcCtx.ArticleModel,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *UpdateArticleLogic) UpdateArticle(req *types.UpdateArticleRequest) (resp *types.Response, err error) {
	resp = new(types.Response)

	if err := Validate.Struct(*req); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) && len(errs) > 0 {
			l.Errorw("更新文章：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return failResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("更新文章：参数校验失败",
			logx.Field("error", err),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	// 从上下文中获取用户ID
	publisherID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if publisherID == "" {
		l.Errorw("更新文章：身份校验失败",
			logx.Field("article-id", req.ArticleID),
		)
		return failResponse(resp, "用户ID为空！", errcode.InvalidParam, errcode.Failed)
	}

	// 获取用户身份权限
	role := l.ctxdata.GetUserRoleFromContext(l.ctx)
	if role < 1 { // 0为用户权限最低
		l.Errorw("更新文章：操作权限不足",
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
			logx.Field("article-id", req.ArticleID),
		)
		return failResponse(resp, "用户身份权限不足！", errcode.InvalidParam, errcode.Failed)
	}

	// 信息注入到metadata中
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", publisherID,
	)

	// 调用rpc服务方法 执行核心业务
	rep, err := l.articleModel.UpdateArticle(ctx, &articlerpc.UpdateArticleRequest{
		ArticleID:   req.ArticleID,
		Title:       req.Title,
		Content:     req.Content,
		Cover:       req.Cover,
		Tags:        req.Tags,
		Information: req.Information,
		Category:    req.Category,
	})
	if err != nil {
		l.Errorw("更新文章：RPC 调用失败",
			logx.Field("rpc", "UpdateArticle"),
			logx.Field("article-id", req.ArticleID),
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
			logx.Field("error", err),
		)
		return failResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.Code != 0 {
		l.Errorw("更新文章：RPC 返回业务失败",
			logx.Field("rpc", "UpdateArticle"),
			logx.Field("article-id", req.ArticleID),
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
			logx.Field("code", rep.Code),
			logx.Field("status", rep.Status),
		)
		return failResponse(resp, rep.Message, errcode.InvalidParam, int(rep.Code))
	}

	l.Infow("更新文章成功",
		logx.Field("article-id", req.ArticleID),
		logx.Field("publisher-id", publisherID),
		logx.Field("publisher-role", role),
	)
	return successResponse(resp, "文章更新成功！")
}
