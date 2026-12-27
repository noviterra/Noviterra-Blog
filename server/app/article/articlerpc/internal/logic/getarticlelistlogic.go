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

type GetArticleListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetArticleListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArticleListLogic {
	return &GetArticleListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 查询文章列表
func (l *GetArticleListLogic) GetArticleList(in *articlerpc.GetArticleListRequest) (*articlerpc.GetArticleListResponse, error) {
	// 拦截器会将非法绕进rpc层的请求 不需要进行用户身份校验了
	resp := new(articlerpc.GetArticleListResponse)
	category, tag := strings.TrimSpace(in.GetCategory()), strings.TrimSpace(in.GetTag())
	order := in.GetSort()
	if utf8.RuneCountInString(category) > 100 || utf8.RuneCountInString(tag) > 20 || (order != "" && order != "latest" && order != "oldest") {
		return l.svcCtx.ArticleResponse.FailGetArticleListResponse(resp, "筛选条件无效", errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
	}
	// 参数校验
	articleValidate := validate.NewArticleValidate(validate.NewIdentityValidate())
	page, pageSize, err := articleValidate.ValidatePage(in.Page, in.PageSize)
	if err != nil { // 校验函数返回的为自定义err
		l.Errorw("请求参数校验失败：page/page-size",
			logx.Field("page", in.Page),
			logx.Field("page-size", in.PageSize),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleListResponseWithErr(resp, err)
	}
	if page == 0 || pageSize == 0 {
		l.Errorw("请求参数校验失败：page/page-size",
			logx.Field("page", in.Page),
			logx.Field("page-size", in.PageSize),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleListResponse(resp, "页码规模异常！",
			errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
	}

	// 查库
	articleList, totalCount, err := l.svcCtx.ArticleRepository.GetArticleList(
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
		return l.svcCtx.ArticleResponse.FailGetArticleListResponse(resp, "数据库查询失败！",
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
	return l.svcCtx.ArticleResponse.SuccessGetArticleListResponse(resp, "列表加载完成！", articleList, totalCount)
}
