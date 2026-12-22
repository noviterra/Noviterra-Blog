package middleware

import (
	"context"
	"errors"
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

// BrowseMiddleware 记录文章浏览量 中间件只做计数 任何失败都只落日志 不阻断用户阅读
func (bm *BrowseMiddleware) BrowseMiddleware() rest.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// 使用请求的 ctx，这样 logx.WithContext 才能带上 traceId
			ctx := r.Context()
			logger := logx.WithContext(ctx)
			start := time.Now()

			// 前端带 t=edit 即进行编辑文章的时候 跳过浏览量统计
			q := r.URL.Query().Get("t")
			if q == "edit" {
				logger.Infof("编辑场景跳过浏览量统计, path=%s", r.URL.Path)
				next(w, r)
				return
			}

			// 路径参数只存在于 pathvar.Vars 中，必须用 ParsePath 读取
			// ParseForm 只解析 query/form，会把 ArticleID 静默解析成 0
			var articlePath struct {
				ArticleID int64 `path:"article"`
			}
			// 路径解析失败 拦截
			if err := httpx.ParsePath(r, &articlePath); err != nil {
				logger.Errorf("解析路径参数失败, path=%s, err=%v", r.URL.Path, err)
				httpx.ErrorCtx(ctx, w, fmt.Errorf("路径异常:%w", err))
				return
			}

			// 格式校验 文章ID校验失败也拦截
			articleID, err := bm.articleValidate.ValidateSnowID(articlePath.ArticleID)
			if err != nil {
				logger.Errorf("文章ID格式校验失败, articleID=%d, err=%v", articlePath.ArticleID, err)
				httpx.ErrorCtx(ctx, w, fmt.Errorf("路径异常:%w", err))
				return
			}

			// 查库
			exist, err := bm.articleRepository.CheckArticleExist(ctx, articleID)
			if err != nil {
				logger.Errorf("查询文章是否存在失败, articleID=%d, err=%v", articleID, err)
				next(w, r)
				return
			}
			// 文章不存在拦截
			if !exist {
				logger.Infof("文章不存在, 跳过浏览量记录, articleID=%d", articleID)
				httpx.ErrorCtx(ctx, w, errors.New("要访问的文章不存在！"))
				return
			}

			// 开始记录文章的浏览次数 累加失败只记录日志 浏览量允许少计一次
			if err = bm.commentCache.View(ctx, articleID); err != nil {
				logger.Errorf("记录文章浏览量失败, articleID=%d, err=%v", articleID, err)
			} else {
				logger.Infof("文章浏览成功, articleID=%d, path=%s, cost=%v",
					articleID, r.URL.Path, time.Since(start))
			}

			next(w, r)
		}
	}
}
