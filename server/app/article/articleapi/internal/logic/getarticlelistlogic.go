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

type getArticleListArticleModel interface {
	GetArticleList(ctx context.Context, in *articlerpc.GetArticleListRequest, opts ...grpc.CallOption) (*articlerpc.GetArticleListResponse, error)
}

type getArticleListServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
	GetSkipTokenInConf() string
}

type GetArticleListLogic struct {
	logx.Logger
	ctx                     context.Context
	articleModel            getArticleListArticleModel
	serviceTokenInterceptor getArticleListServiceTokenInterceptor
}

func NewGetArticleListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArticleListLogic {
	return &GetArticleListLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		articleModel:            svcCtx.ArticleModel,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *GetArticleListLogic) GetArticleList(req *types.GetArticleListRequest) (resp *types.GetArticleListResponse, err error) {
	resp = new(types.GetArticleListResponse)

	if err := Validate.Struct(*req); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) && len(errs) > 0 {
			l.Errorw("获取文章列表：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return l.failGetArticleListResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("获取文章列表：参数校验失败",
			logx.Field("error", err),
		)
		return l.failGetArticleListResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	// 对于api层不需要鉴权的接口 也要将rpc服务凭证传入到metadata中
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"skip-token", l.serviceTokenInterceptor.GetSkipTokenInConf(),
	)

	rep, err := l.articleModel.GetArticleList(ctx, &articlerpc.GetArticleListRequest{
		Page:     int32(req.Page),
		PageSize: int32(req.PageSize),
		Category: req.Category,
		Tag:      req.Tag,
		Sort:     req.Sort,
	})
	if err != nil {
		l.Errorw("获取文章列表：RPC 调用失败",
			logx.Field("rpc", "GetArticleList"),
			logx.Field("page", req.Page),
			logx.Field("page-size", req.PageSize),
			logx.Field("error", err),
		)
		return l.failGetArticleListResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.GetResp() == nil {
		return l.failGetArticleListResponse(resp, "文章列表查询失败", errcode.InternalError, errcode.GetArticleListFail)
	}
	if rep.Resp.Code != errcode.Success {
		l.Errorw("获取文章列表：RPC 返回业务失败",
			logx.Field("rpc", "GetArticleList"),
			logx.Field("page", req.Page),
			logx.Field("page-size", req.PageSize),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
		)
		return l.failGetArticleListResponse(resp, rep.Resp.Message, errcode.InvalidParam, int(rep.Resp.Code))
	}

	l.Infow("获取文章列表成功",
		logx.Field("page", req.Page),
		logx.Field("page-size", req.PageSize),
	)
	return l.successGetArticleListResponse(resp, rep)
}

func (l *GetArticleListLogic) failGetArticleListResponse(resp *types.GetArticleListResponse, msg string, status, code int) (*types.GetArticleListResponse, error) {
	resp.ArticlesList = nil

	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

func (l *GetArticleListLogic) failGetArticleListResponseWithErr(resp *types.GetArticleListResponse, err error, status, code int) (*types.GetArticleListResponse, error) {
	resp.ArticlesList = nil

	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: "服务失败：" + err.Error(),
	}

	return resp, nil
}

func (l *GetArticleListLogic) successGetArticleListResponse(resp *types.GetArticleListResponse,
	rep *articlerpc.GetArticleListResponse) (*types.GetArticleListResponse, error) {
	resp.ArticlesList = make([]types.ArticleList, 0, len(rep.Articles))
	// 文章列表内容映射
	for _, a := range rep.Articles {
		var elem types.ArticleList
		elem.ArticleID = a.ArticleID
		elem.PublisherID = a.PublisherID
		elem.Title = a.Title
		elem.Cover = a.Cover
		elem.Category = a.Category
		elem.Tags = a.Tags
		elem.Information = a.Information
		elem.CreatedAt = a.CreatedAt

		resp.ArticlesList = append(resp.ArticlesList, elem)
	}

	resp.TotalCount = rep.TotalCount
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "文章列表加载完成！",
	}

	return resp, nil
}
