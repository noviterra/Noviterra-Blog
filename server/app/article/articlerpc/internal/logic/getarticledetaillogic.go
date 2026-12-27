package logic

import (
	"context"

	"Noviterra/server/app/article/articlerpc/internal/svc"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetArticleDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetArticleDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArticleDetailLogic {
	return &GetArticleDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 查询文章详细信息
func (l *GetArticleDetailLogic) GetArticleDetail(in *articlerpc.GetArticleDetailRequest) (*articlerpc.GetArticleDetailResponse, error) {
	// todo: add your logic here and delete this line
	resp := new(articlerpc.GetArticleDetailResponse)
	// 游客可访问公开文章，草稿和私密文章只对发布者可见。
	// 参数校验
	articleValidate := validate.NewArticleValidate(validate.NewIdentityValidate())
	articleID, err := articleValidate.ValidateSnowID(in.GetArticleID())
	if err != nil {
		l.Errorw("校验文章ID参数失败",
			logx.Field("article-id", articleID),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleDetailResponseWithErr(resp, err)
	}
	if articleID == 0 {
		l.Errorw("校验文章ID失败：文章ID为空",
			logx.Field("article-id", articleID),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleDetailResponse(resp, "文章不存在",
			errcode.NotFound, errcode.ValidateArticleIDFail)
	}
	// 布隆过滤器 -> 缓存 -> 仓库
	isExistArticle := l.svcCtx.ArticleBloomFilter.IsExistArticle(articleID)
	if !isExistArticle { // 为false则表示一定不存在 true表示可能存在需要进一步校验
		l.Errorw("布隆过滤器校验失败：文章不存在",
			logx.Field("article-id", articleID),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleDetailResponse(resp, "文章不存在",
			errcode.NotFound, errcode.ArticleNotFound)
	}

	// 缓存
	articleCache, err := l.svcCtx.ArticleCache.HGetArticle(l.ctx, articleID)
	if err != nil {
		l.Errorw("缓存操作失败：根据文章ID查询文章缓存失败",
			logx.Field("article-id", articleID),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleDetailResponse(resp, "缓存操作异常",
			errcode.InternalError, errcode.GetArticleCacheFail)
	}
	if articleCache != nil { // 缓存命中
		l.Infow("文章缓存命中",
			logx.Field("article-id", articleID),
		)
		return l.visibleDetail(resp, articleCache)
	}

	// 缓存未命中
	// 数据库
	articleInfo, err := l.svcCtx.ArticleRepository.GetArticleDetail(l.ctx, articleID)
	if err != nil {
		l.Errorw("数据库操作失败：根据文章ID查询文章详情失败",
			logx.Field("article-id", articleID),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleDetailResponse(resp, "数据库操作失败！",
			errcode.InternalError, errcode.GetArticleInfoFail)
	}
	if articleInfo == nil {
		l.Errorw("数据库查询到的文章信息为空，文章不存在",
			logx.Field("article-id", articleID),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleDetailResponse(resp, "访问的文章不存在或已被删除！",
			errcode.NotFound, errcode.ArticleNotFound)
	}
	l.Infow("数据库查询文章详情成功",
		logx.Field("article-id", articleID),
	)

	return l.visibleDetail(resp, articleInfo)
}

func (l *GetArticleDetailLogic) visibleDetail(resp *articlerpc.GetArticleDetailResponse, article *model.Article) (*articlerpc.GetArticleDetailResponse, error) {
	userID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if article.Status != model.ArticlePublished &&
		((article.Status != model.ArticleDraft && article.Status != model.ArticlePrivate) ||
			userID == "" || userID != article.PublisherID) {
		return l.svcCtx.ArticleResponse.FailGetArticleDetailResponse(resp, "文章不存在",
			errcode.NotFound, errcode.ArticleNotFound)
	}
	return l.svcCtx.ArticleResponse.SuccessGetArticleDetailResponse(resp, "文章加载成功！", article)
}
