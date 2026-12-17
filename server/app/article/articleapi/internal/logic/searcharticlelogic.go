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

type searchArticleModel interface {
	SearchArticle(ctx context.Context, in *articlerpc.SearchArticleRequest, opts ...grpc.CallOption) (*articlerpc.SearchArticleResponse, error)
}

type searchArticleServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
	GetSkipTokenInConf() string
}
type SearchArticleLogic struct {
	logx.Logger
	ctx                     context.Context
	articleModel            searchArticleModel
	serviceTokenInterceptor searchArticleServiceTokenInterceptor
}

func NewSearchArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SearchArticleLogic {
	return &SearchArticleLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		articleModel:            svcCtx.ArticleModel,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *SearchArticleLogic) SearchArticle(req *types.SearchArticleRequest) (resp *types.SearchArticleResponse, err error) {
	// todo: add your logic here and delete this line
	resp = new(types.SearchArticleResponse)

	if err := Validate.Struct(*req); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) && len(errs) > 0 {
			l.Errorw("搜索文章：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return l.failSearchArticleResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("搜索文章：参数校验失败",
			logx.Field("error", err),
		)
		return l.failSearchArticleResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	// 对于api层不需要鉴权的接口 也要将rpc服务凭证传入到metadata中
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"skip-token", l.serviceTokenInterceptor.GetSkipTokenInConf(),
	)

	rep, err := l.articleModel.SearchArticle(ctx, &articlerpc.SearchArticleRequest{
		Query:    req.Query,
		Page:     int32(req.Page),
		PageSize: int32(req.PageSize),
		Category: req.Category,
		Tag:      req.Tag,
		Sort:     req.Sort,
	})
	if err != nil {
		l.Errorw("搜索文章：RPC 调用失败",
			logx.Field("rpc", "SearchArticle"),
			logx.Field("page", req.Page),
			logx.Field("page-size", req.PageSize),
			logx.Field("error", err),
		)
		return l.failSearchArticleResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.GetResp() == nil {
		return l.failSearchArticleResponse(resp, "文章列表查询失败", errcode.InternalError, errcode.GetArticleListFail)
	}
	if rep.Resp.Code != errcode.Success {
		l.Errorw("搜索文章：RPC 返回业务失败",
			logx.Field("rpc", "SearchArticle"),
			logx.Field("page", req.Page),
			logx.Field("page-size", req.PageSize),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
		)
		return l.failSearchArticleResponse(resp, rep.Resp.Message, errcode.InvalidParam, int(rep.Resp.Code))
	}

	l.Infow("搜索文章成功",
		logx.Field("page", req.Page),
		logx.Field("page-size", req.PageSize),
	)
	return l.successSearchArticleResponse(resp, rep)
}

func (l *SearchArticleLogic) failSearchArticleResponse(resp *types.SearchArticleResponse, msg string, status, code int) (*types.SearchArticleResponse, error) {
	resp.ArticlesList = nil

	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

func (l *SearchArticleLogic) failSearchArticleResponseWithErr(resp *types.SearchArticleResponse, err error, status, code int) (*types.SearchArticleResponse, error) {
	resp.ArticlesList = nil

	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: "服务错误：" + err.Error(),
	}

	return resp, nil
}

func (l *SearchArticleLogic) successSearchArticleResponse(resp *types.SearchArticleResponse, rep *articlerpc.SearchArticleResponse) (*types.SearchArticleResponse, error) {
	resp.ArticlesList = make([]types.ArticleList, 0, len(rep.Articles))
	// 文章列表内容映射
	for _, a := range rep.Articles {
		var elem types.ArticleList
		elem.ArticleID = a.ArticleID
		elem.PublisherID = a.PublisherID
		elem.Category = a.Category
		elem.Title = a.Title
		elem.Cover = a.Cover
		elem.Tags = a.Tags
		elem.Information = a.Information
		elem.CreatedAt = a.CreatedAt

		resp.ArticlesList = append(resp.ArticlesList, elem)
	}

	resp.TotalCount = rep.TotalCount
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "搜索完成！",
	}

	return resp, nil
}
