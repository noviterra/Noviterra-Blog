package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type (
	browseMiddlewareCommentCache interface {
		View(ctx context.Context, articleID int64) error
	}
	browseMiddlewareArticleRepository interface {
		CheckArticleExist(ctx context.Context, articleID int64) (bool, error)
	}
	browseMiddlewareArticleValidate interface {
		ValidateSnowID(articleID int64) (int64, error)
	}
	BrowseMiddleware struct {
		commentCache      browseMiddlewareCommentCache
		articleRepository browseMiddlewareArticleRepository
		articleValidate   browseMiddlewareArticleValidate
	}
)

func NewBrowseMiddleware(commentCache browseMiddlewareCommentCache,
	articleRepository browseMiddlewareArticleRepository,
	articleValidate browseMiddlewareArticleValidate) *BrowseMiddleware {
	return &BrowseMiddleware{
		commentCache:      commentCache,
		articleRepository: articleRepository,
		articleValidate:   articleValidate,
	}
}

func (bm *BrowseMiddleware) BrowseMiddleware() rest.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// 使用请求的 ctx，这样 logx.WithContext 才能带上 traceId
			ctx := r.Context()
			logger := logx.WithContext(ctx)
			start := time.Now()

			var articlePath struct {
				ArticleID int64 `path:"article"`
			}
			if err := httpx.ParseForm(r, &articlePath); err != nil {
				logger.Errorf("解析路径参数失败, path=%s, err=%v", r.URL.Path, err)
				httpx.ErrorCtx(ctx, w, fmt.Errorf("路径异常:%w", err))
				return
			}

			// 格式校验
			articleID, err := bm.articleValidate.ValidateSnowID(articlePath.ArticleID)
			if err != nil {
				logger.Errorf("文章ID格式校验失败, articleID=%d, err=%v", articlePath.ArticleID, err)
				httpx.ErrorCtx(ctx, w, fmt.Errorf("路径参数有误：%w", err))
				return
			}

			// 查库
			exist, err := bm.articleRepository.CheckArticleExist(ctx, articleID)
			if err != nil {
				logger.Errorf("查询文章是否存在失败, articleID=%d, err=%v", articleID, err)
				httpx.ErrorCtx(ctx, w, fmt.Errorf("数据库操作异常；%w", err))
				return
			}
			if !exist {
				logger.Infof("文章不存在, articleID=%d", articleID)
				httpx.ErrorCtx(ctx, w, fmt.Errorf("文章不存在！"))
				return
			}

			// 开始记录文章的浏览次数
			if err = bm.commentCache.View(ctx, articleID); err != nil {
				logger.Errorf("记录文章浏览量失败, articleID=%d, err=%v", articleID, err)
				httpx.ErrorCtx(ctx, w, fmt.Errorf("缓存操作异常；%w", err))
				return
			}

			logger.Infof("文章浏览成功, articleID=%d, path=%s, cost=%v",
				articleID, r.URL.Path, time.Since(start))

			next(w, r)
		}
	}
}
