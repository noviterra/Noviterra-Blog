package logic

import (
	"context"
	"strings"
	"unicode/utf8"

	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/article/svc"
	"Noviterra/server/rpc/article/types/articlerpc"

	"go.uber.org/zap"
)

type SearchArticleLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSearchArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SearchArticleLogic {
	return &SearchArticleLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 搜索文章
func (l *SearchArticleLogic) SearchArticle(in *articlerpc.SearchArticleRequest) (*articlerpc.SearchArticleResponse, error) {

	resp := new(articlerpc.SearchArticleResponse)
	category, tag := strings.TrimSpace(in.GetCategory()), strings.TrimSpace(in.GetTag())
	order := in.GetSort()
	if utf8.RuneCountInString(category) > 100 || utf8.RuneCountInString(tag) > 20 || (order != "" && order != "latest" && order != "oldest") {
		return l.svcCtx.ArticleResponse.FailSearchArticleResponse(resp, "筛选条件无效", errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
	}
	// 参数校验
	articleValidate := validate.NewArticleValidate(validate.NewIdentityValidate())
	page, pageSize, err := articleValidate.ValidatePage(in.Page, in.PageSize)
	if err != nil {
		l.Error("请求参数校验失败：page/page-size",
			zap.Any("page", in.Page),
			zap.Any("page-size", in.PageSize),
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailSearchArticleResponseWithErr(resp, err)
	}
	if page == 0 || pageSize == 0 {
		l.Error("请求参数校验失败：page/page-size",
			zap.Any("page", in.Page),
			zap.Any("page-size", in.PageSize),
		)
		return l.svcCtx.ArticleResponse.FailSearchArticleResponse(resp, "参数异常！", errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
	}

	like, err := articleValidate.ValidateQuery(in.Query)
	if err != nil {
		l.Error("校验查询参数失败",
			zap.Any("query", in.Query),
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailSearchArticleResponseWithErr(resp, err)
	}
	if like == "" {
		l.Error("校验查询参数失败：模糊匹配模板为空",
			zap.Any("query", in.Query),
		)
		return l.svcCtx.ArticleResponse.FailSearchArticleResponse(resp, "参数异常！", errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
	}
	// 查库
	searchArticleList, total, err := l.svcCtx.ArticleRepository.SearchArticle(
		l.ctx,
		like,
		page,
		pageSize,
		category,
		tag,
		order,
	)
	if err != nil {
		l.Error("数据库操作失败：搜索文章失败",
			zap.Any("query", in.Query),
			zap.Any("page", page),
			zap.Any("page-size", pageSize),
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailSearchArticleResponse(resp, "数据库操作异常！", errcode.InternalError, errcode.SearchArticleFail)
	}
	if searchArticleList == nil || total == 0 {
		l.Info("搜索文章结果为空",
			zap.Any("query", in.Query),
			zap.Any("article-count", total),
		)
		return l.svcCtx.ArticleResponse.SuccessSearchArticleResponse(resp, "未查询到相关文章！", nil, total)
	}

	// 数据映射
	resultList := make([]*articlerpc.ArticleList, 0, total)
	for _, list := range searchArticleList {
		ls := new(articlerpc.ArticleList)

		ls.ArticleID = list.ArticleID
		ls.PublisherID = list.PublisherID
		ls.Title = list.Title
		ls.Information = list.Information
		ls.Cover = list.Cover
		ls.Tags = list.Tags
		ls.Category = list.Category
		ls.CreatedAt = list.CreatedAt.Unix()

		resultList = append(resultList, ls)
	}

	l.Info("搜索文章成功",
		zap.Any("query", in.Query),
		zap.Any("page", page),
		zap.Any("page-size", pageSize),
		zap.Any("article-count", total),
	)
	return l.svcCtx.ArticleResponse.SuccessSearchArticleResponse(resp, "查询列表加载完成！", resultList, total)
}
