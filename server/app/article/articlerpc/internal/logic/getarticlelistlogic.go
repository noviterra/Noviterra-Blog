package logic

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"strings"
	"unicode/utf8"

	"Noviterra/server/app/article/articlerpc/internal/svc"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	getListArticleValidate interface {
		ValidatePage(page, pageSize int32) (int, int, error)
	}
	getListArticleResponse interface {
		SuccessGetArticleListResponse(resp *articlerpc.GetArticleListResponse,
			msg string, articles []model.ArticleList, totalCount int64) (*articlerpc.GetArticleListResponse, error)
		FailGetArticleListResponse(resp *articlerpc.GetArticleListResponse, msg string,
			status int32, code int64) (*articlerpc.GetArticleListResponse, error)
		FailGetArticleListResponseWithErr(resp *articlerpc.GetArticleListResponse, err error) (*articlerpc.GetArticleListResponse, error)
	}
	getListArticleRepository interface {
		GetArticleList(
			ctx context.Context,
			page, pageSize int,
			category, tag, sortBy string,
		) ([]model.ArticleList, int64, error)
	}
)

type GetArticleListLogic struct {
	ctx context.Context

	logx.Logger
	articleValidate getListArticleValidate
	articleResponse getListArticleResponse
	repository      getListArticleRepository
}

func NewGetArticleListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArticleListLogic {
	return &GetArticleListLogic{
		ctx:             ctx,
		Logger:          logx.WithContext(ctx),
		articleValidate: svcCtx.ArticleValidate,
		articleResponse: svcCtx.ArticleResponse,
		repository:      svcCtx.ArticleRepository,
	}
}

// 查询文章列表
func (l *GetArticleListLogic) GetArticleList(in *articlerpc.GetArticleListRequest) (*articlerpc.GetArticleListResponse, error) {
	// todo: add your logic here and delete this line
	// 拦截器会将非法绕进rpc层的请求 不需要进行用户身份校验了
	resp := new(articlerpc.GetArticleListResponse)
	category, tag := strings.TrimSpace(in.GetCategory()), strings.TrimSpace(in.GetTag())
	order := in.GetSort()
	if utf8.RuneCountInString(category) > 100 || utf8.RuneCountInString(tag) > 20 || (order != "" && order != "latest" && order != "oldest") {
		return l.articleResponse.FailGetArticleListResponse(resp, "筛选条件无效", errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
	}
	// 参数校验
	page, pageSize, err := l.articleValidate.ValidatePage(in.Page, in.PageSize)
	if err != nil { // 校验函数返回的为自定义err
		l.Errorw("请求参数校验失败：page/page-size",
			logx.Field("page", in.Page),
			logx.Field("page-size", in.PageSize),
			logx.Field("error", err),
		)
		return l.articleResponse.FailGetArticleListResponseWithErr(resp, err)
	}
	if page == 0 || pageSize == 0 {
		l.Errorw("请求参数校验失败：page/page-size",
			logx.Field("page", in.Page),
			logx.Field("page-size", in.PageSize),
		)
		return l.articleResponse.FailGetArticleListResponse(resp, "页码规模异常！",
			errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
	}

	// 查库
	articleList, totalCount, err := l.repository.GetArticleList(
		l.ctx,
		page,
		pageSize,
		category,
		tag,
		order,
	)
	if err != nil {
		l.Errorw("数据库操作失败：分页查询文章列表失败",
			logx.Field("page", page),
			logx.Field("page-size", pageSize),
			logx.Field("error", err),
		)
		return l.articleResponse.FailGetArticleListResponse(resp, "数据库查询失败！",
			errcode.InternalError, errcode.GetArticleListFail)
	}
	if totalCount == 0 {
		l.Infow("分页查询文章列表结果为空",
			logx.Field("page", page),
			logx.Field("page-size", pageSize),
			logx.Field("article-count", totalCount),
		)
	}

	l.Infow("分页查询文章列表成功",
		logx.Field("page", page),
		logx.Field("page-size", pageSize),
		logx.Field("article-count", totalCount),
	)
	return l.articleResponse.SuccessGetArticleListResponse(resp, "列表加载完成！", articleList, totalCount)
}
