package logic

import (
	"context"
	"time"
	"unicode/utf8"

	"Noviterra/server/domain/model"
	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/rpc/agent/types/agentrpc"
	"Noviterra/server/rpc/article/svc"
	"Noviterra/server/rpc/article/types/articlerpc"
	"Noviterra/server/rpc/notice/types/noticerpc"

	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type PublishArticleLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishArticleLogic {
	return &PublishArticleLogic{
		Logger: zap.L(),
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
		l.Error("上下文获取操作用户ID失败")
		return l.svcCtx.ArticleResponse.FailPublishArticleResponse(resp, "用户ID为空，请正常访问资源！",
			errcode.Unauthorized, errcode.GetUserInfoFail)
	}

	// 校验用户身份 查库
	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, publisherID)
	if err != nil {
		l.Error("数据库操作失败：根据用户ID查询用户身份权限等级失败",
			zap.Any("publisher-info", publisherID),
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailPublishArticleResponse(resp, "数据库查询失败！",
			errcode.InternalError, errcode.GetUserInfoFail)
	}
	if role < 1 {
		l.Error("用户权限不足，无法发布文章",
			zap.Any("publisher-info", publisherID),
			zap.Any("publisher-role", role),
		)
		return l.svcCtx.ArticleResponse.FailPublishArticleResponse(resp, "权限不足，请求失败！",
			errcode.Forbidden, errcode.ArticleOperationOutOfBounds)
	}

	// 封面文件名由file服务按当前发布者生成，发布时直接持久化
	articleValidate := validate.NewArticleValidate(validate.NewIdentityValidate())
	cover, err := articleValidate.CheckArticleCover(in.Cover, publisherID)
	if err != nil {
		l.Error("校验文章封面失败",
			zap.Any("publisher-info", publisherID),
			zap.Any("cover", in.Cover),
			zap.Any("error", err),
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
		l.Error("校验InputValidateArticle参数失败",
			zap.Any("publisher-info", publisherID),
			zap.Any("title-length", utf8.RuneCountInString(validateInput.Title)),
			zap.Any("content-length", utf8.RuneCountInString(validateInput.Content)),
			zap.Any("tag-count", len(validateInput.Tags)),
			zap.Any("error", err),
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
		l.Error("数据库操作失败：插入文章数据失败",
			zap.Any("article-id", articleID),
			zap.Any("publisher-info", publisherID),
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailPublishArticleResponse(resp, "数据库操作失败！",
			errcode.InternalError, errcode.PublishArticleFail)
	}

	// 加入到缓存中的zset中 根据访问量或点赞量或收藏量进行排行top 对应三个top榜
	err = l.svcCtx.ArticleCache.AddArticleToRank(l.ctx, articleID)
	if err != nil { // 全部缓存失败都不抛出 继续进行
		l.Error("缓存操作失败：文章加入排行榜失败",
			zap.Any("article-id", articleID),
			zap.Any("publisher-info", publisherID),
			zap.Any("error", err),
		)
	}

	// 加入到布隆过滤器中
	l.svcCtx.ArticleBloomFilter.AddArticle(articleID)
	l.scheduleKnowledgeIndex(articleID, publisherID)
	noticeCtx := metadata.AppendToOutgoingContext(l.ctx, "service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(), "user-id", publisherID)
	l.sendArticleNotice(noticeCtx, articleID, publisherID, in.Title, in.Information)

	l.Info("文章发布成功",
		zap.Any("article-id", articleID),
		zap.Any("publisher-info", publisherID),
		zap.Any("publisher-role", role),
	)
	return l.svcCtx.ArticleResponse.SuccessPublishArticleResponse(resp, "文章发布成功！", articleID)
}

// scheduleKnowledgeIndex 在文章发布成功后触发增量切片与向量存储。
func (l *PublishArticleLogic) scheduleKnowledgeIndex(articleID int64, publisherID string) {
	if l.svcCtx.AgentModel == nil || l.svcCtx.ServiceTokenInterceptor == nil {
		l.Error("文章已发布，但知识库索引器未初始化",
			zap.Any("article-id", articleID),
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
			l.Error("文章发布后知识库增量索引失败",
				zap.Any("article-id", articleID),
				zap.Any("publisher-id", publisherID),
				zap.Any("duration-ms", time.Since(startedAt).Milliseconds()),
				zap.Any("error", err),
			)
			return
		}
		if rep.GetResp() == nil || rep.GetResp().GetCode() != errcode.Success {
			l.Error("文章发布后知识库增量索引未完成",
				zap.Any("article-id", articleID),
				zap.Any("publisher-id", publisherID),
				zap.Any("failed-count", rep.GetFailedCount()),
				zap.Any("duration-ms", time.Since(startedAt).Milliseconds()),
			)
			return
		}

		l.Info("文章发布后知识库增量索引完成",
			zap.Any("article-id", articleID),
			zap.Any("publisher-id", publisherID),
			zap.Any("article-count", rep.GetArticleCount()),
			zap.Any("chunk-count", rep.GetChunkCount()),
			zap.Any("embedded-count", rep.GetEmbeddedCount()),
			zap.Any("duration-ms", time.Since(startedAt).Milliseconds()),
		)
	}()
}

// 文章发布后的订阅通知不影响发布结果，任何失败只记录日志。
func (l *PublishArticleLogic) sendArticleNotice(
	ctx context.Context,
	articleID int64,
	publisherID string,
	title string,
	information string,
) {
	rep, err := l.svcCtx.NoticeModel.SendArticleInfoToSubscriber(
		ctx,
		&noticerpc.SendArticleInfoToSubscribeRequest{
			Title:       title,
			Information: information,
		},
	)
	if err != nil {
		l.Error("发布文章：发送订阅通知 RPC 调用失败",
			zap.Any("rpc", "SendArticleInfoToSubscriber"),
			zap.Any("article-id", articleID),
			zap.Any("publisher-id", publisherID),
			zap.Any("grpc-code", status.Code(err).String()),
		)
		return
	}
	if rep == nil || rep.GetCode() != errcode.Success {
		l.Error("发布文章：发送订阅通知业务失败",
			zap.Any("rpc", "SendArticleInfoToSubscriber"),
			zap.Any("article-id", articleID),
			zap.Any("publisher-id", publisherID),
			zap.Any("status", rep.GetStatus()),
			zap.Any("code", rep.GetCode()),
		)
		return
	}
	l.Info("发布文章：订阅通知邮件发送成功",
		zap.Any("article-id", articleID),
		zap.Any("publisher-id", publisherID),
	)
}
