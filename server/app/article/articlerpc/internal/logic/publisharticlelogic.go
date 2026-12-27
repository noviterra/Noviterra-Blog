package logic

import (
	"context"
	"time"
	"unicode/utf8"

	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/article/articlerpc/internal/svc"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/pkg/shared/logging"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
)

type PublishArticleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishArticleLogic {
	return &PublishArticleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 发布文章
func (l *PublishArticleLogic) PublishArticle(in *articlerpc.PublishArticleRequest) (*articlerpc.PublishArticleResponse, error) {
	// 身份权限是站主或是管理员都可以发布文章
	resp := new(articlerpc.PublishArticleResponse)
	// 从上下文中获取用户信息
	publisherID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if publisherID == "" {
		l.Errorw("上下文获取操作用户ID失败")
		return l.svcCtx.ArticleResponse.FailPublishArticleResponse(resp, "用户ID为空，请正常访问资源！",
			errcode.Unauthorized, errcode.GetUserInfoFail)
	}

	// 校验用户身份 查库
	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, publisherID)
	if err != nil {
		l.Errorw("数据库操作失败：根据用户ID查询用户身份权限等级失败",
			logx.Field("publisher-info", publisherID),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailPublishArticleResponse(resp, "数据库查询失败！",
			errcode.InternalError, errcode.GetUserInfoFail)
	}
	if role < 1 {
		l.Errorw("用户权限不足，无法发布文章",
			logx.Field("publisher-info", publisherID),
			logx.Field("publisher-role", role),
		)
		return l.svcCtx.ArticleResponse.FailPublishArticleResponse(resp, "权限不足，请求失败！",
			errcode.Forbidden, errcode.ArticleOperationOutOfBounds)
	}

	// 封面文件名由file服务按当前发布者生成，发布时直接持久化
	articleValidate := validate.NewArticleValidate(validate.NewIdentityValidate())
	cover, err := articleValidate.CheckArticleCover(in.Cover, publisherID)
	if err != nil {
		l.Errorw("校验文章封面失败",
			logx.Field("publisher-info", publisherID),
			logx.Field("cover", in.Cover),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailPublishArticleResponse(resp, err.Error(),
			errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
	}

	// 校验与清洁文章内容
	validateInput := validate.InputValidateArticle{
		Title:       in.Title,
		Information: in.Information,
		Content:     in.Content,
		Tags:        in.Tags,
		Category:    in.Category,
	}
	cleanArticle, err := articleValidate.ValidateArticle(validateInput)
	if err != nil { // 该方法返回的err全是自定义 是手动校验后硬编码的 因此可以直接返回error
		l.Errorw("校验InputValidateArticle参数失败",
			logx.Field("publisher-info", publisherID),
			logx.Field("title-length", utf8.RuneCountInString(validateInput.Title)),
			logx.Field("content-length", utf8.RuneCountInString(validateInput.Content)),
			logx.Field("tag-count", len(validateInput.Tags)),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailPublishArticleResponse(resp, err.Error(),
			errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
	}

	// 生成文章对应的唯一ID
	articleID := l.svcCtx.SnowFlake.GenerateSnowFlakeID()

	// 插入到数据库中
	err = l.svcCtx.ArticleRepository.PublishArticle(l.ctx, &model.ArticleInfo{
		ArticleID:   articleID,
		PublisherID: publisherID,
		Title:       cleanArticle.Title,
		Content:     cleanArticle.Content,
		Cover:       cover,
		Information: cleanArticle.Information,
		Tags:        cleanArticle.Tags,
		Category:    cleanArticle.Category,
		Status:      model.ArticlePublished,
	}, &model.ArticleStat{
		ArticleID:    articleID,
		ViewCount:    0,
		LikeCount:    0,
		CollectCount: 0,
	})
	if err != nil {
		l.Errorw("数据库操作失败：插入文章数据失败",
			logx.Field("article-id", articleID),
			logx.Field("publisher-info", publisherID),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailPublishArticleResponse(resp, "数据库操作失败！",
			errcode.InternalError, errcode.PublishArticleFail)
	}

	// 加入到缓存中的zset中 根据访问量或点赞量或收藏量进行排行top 对应三个top榜
	err = l.svcCtx.ArticleCache.AddArticleToRank(l.ctx, articleID)
	if err != nil { // 全部缓存失败都不抛出 继续进行
		l.Errorw("缓存操作失败：文章加入排行榜失败",
			logx.Field("article-id", articleID),
			logx.Field("publisher-info", publisherID),
			logx.Field("error", err),
		)
	}

	// 加入到布隆过滤器中
	l.svcCtx.ArticleBloomFilter.AddArticle(articleID)
	l.scheduleKnowledgeIndex(articleID, publisherID)

	l.Infow("文章发布成功",
		logx.Field("article-id", articleID),
		logx.Field("publisher-info", publisherID),
		logx.Field("publisher-role", role),
	)
	return l.svcCtx.ArticleResponse.SuccessPublishArticleResponse(resp, "文章发布成功！", articleID)
}

// scheduleKnowledgeIndex 在文章发布成功后触发增量切片与向量存储。
func (l *PublishArticleLogic) scheduleKnowledgeIndex(articleID int64, publisherID string) {
	if l.svcCtx.AgentModel == nil || l.svcCtx.ServiceTokenInterceptor == nil {
		l.Errorw("文章已发布，但知识库索引器未初始化",
			logx.Field("article-id", articleID),
		)
		return
	}

	baseCtx := metadata.AppendToOutgoingContext(
		context.WithoutCancel(l.ctx),
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", publisherID,
	)

	go func() {
		defer logging.Recover(baseCtx, "article.knowledge-sync", "publish")
		ctx, cancel := context.WithTimeout(baseCtx, 10*time.Minute)
		defer cancel()

		startedAt := time.Now()
		rep, err := l.svcCtx.AgentModel.SyncKnowledge(ctx, &agentrpc.SyncKnowledgeRequest{Full: false})
		if err != nil {
			l.Errorw("文章发布后知识库增量索引失败",
				logx.Field("article-id", articleID),
				logx.Field("publisher-id", publisherID),
				logx.Field("duration-ms", time.Since(startedAt).Milliseconds()),
				logx.Field("error", err),
			)
			return
		}
		if rep.GetResp() == nil || rep.GetResp().GetCode() != errcode.Success {
			l.Errorw("文章发布后知识库增量索引未完成",
				logx.Field("article-id", articleID),
				logx.Field("publisher-id", publisherID),
				logx.Field("failed-count", rep.GetFailedCount()),
				logx.Field("duration-ms", time.Since(startedAt).Milliseconds()),
			)
			return
		}

		l.Infow("文章发布后知识库增量索引完成",
			logx.Field("article-id", articleID),
			logx.Field("publisher-id", publisherID),
			logx.Field("article-count", rep.GetArticleCount()),
			logx.Field("chunk-count", rep.GetChunkCount()),
			logx.Field("embedded-count", rep.GetEmbeddedCount()),
			logx.Field("duration-ms", time.Since(startedAt).Milliseconds()),
		)
	}()
}
