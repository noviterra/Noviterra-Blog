package logic

import (
	"context"
	"strings"
	"unicode/utf8"

	"Noviterra/server/app/article/articlerpc/internal/svc"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type SearchArticleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSearchArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SearchArticleLogic {
	return &SearchArticleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 搜索文章
func (l *SearchArticleLogic) SearchArticle(in *articlerpc.SearchArticleRequest) (*articlerpc.SearchArticleResponse, error) {
	// todo: add your logic here and delete this line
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
		l.Errorw("请求参数校验失败：page/page-size",
			logx.Field("page", in.Page),
			logx.Field("page-size", in.PageSize),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailSearchArticleResponseWithErr(resp, err)
	}
	if page == 0 || pageSize == 0 {
		l.Errorw("请求参数校验失败：page/page-size",
			logx.Field("page", in.Page),
			logx.Field("page-size", in.PageSize),
		)
		return l.svcCtx.ArticleResponse.FailSearchArticleResponse(resp, "参数异常！", errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
	}

	like, err := articleValidate.ValidateQuery(in.Query)
	if err != nil {
		l.Errorw("校验查询参数失败",
			logx.Field("query", in.Query),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailSearchArticleResponseWithErr(resp, err)
	}
	if like == "" {
		l.Errorw("校验查询参数失败：模糊匹配模板为空",
			logx.Field("query", in.Query),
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
		l.Errorw("数据库操作失败：搜索文章失败",
			logx.Field("query", in.Query),
			logx.Field("page", page),
			logx.Field("page-size", pageSize),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailSearchArticleResponse(resp, "数据库操作异常！", errcode.InternalError, errcode.SearchArticleFail)
	}
	if searchArticleList == nil || total == 0 {
		l.Infow("搜索文章结果为空",
			logx.Field("query", in.Query),
			logx.Field("article-count", total),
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

	l.Infow("搜索文章成功",
		logx.Field("query", in.Query),
		logx.Field("page", page),
		logx.Field("page-size", pageSize),
		logx.Field("article-count", total),
	)
	return l.svcCtx.ArticleResponse.SuccessSearchArticleResponse(resp, "查询列表加载完成！", resultList, total)
}
