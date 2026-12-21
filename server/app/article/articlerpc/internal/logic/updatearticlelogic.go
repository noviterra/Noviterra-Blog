package logic

import (
	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/pkg/shared/logging"
	"context"
	"time"

	"Noviterra/server/app/article/articlerpc/internal/svc"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type (
	updateArticleRepository interface {
		GetPublisherIDByArticleID(ctx context.Context, articleID int64) (string, error)
		UpdateArticleInfo(ctx context.Context, articleID int64, article *model.UpdateArticle) (bool, error)
	}
	updateArticleCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	updateArticleIdentityRepository interface {
		GetUserRole(ctx context.Context, userID string) (int, error)
	}
	updateArticleResponse interface {
		SuccessResponse(resp *articlerpc.Response, msg string) (*articlerpc.Response, error)
		FailResponse(resp *articlerpc.Response, msg string, status int32, code int64) (*articlerpc.Response, error)
	}
	updateArticleValidate interface {
		ValidateSnowID(id int64) (int64, error)
		CheckArticleCover(cover, operatorID string) (string, error)
	}
	updateArticleKnowledgeIndexer interface {
		SyncKnowledge(ctx context.Context, in *agentrpc.SyncKnowledgeRequest,
			opts ...grpc.CallOption) (*agentrpc.SyncKnowledgeResponse, error)
	}
	updateArticleServiceToken interface {
		GetServiceTokenInConf() string
	}
)

type UpdateArticleLogic struct {
	ctx context.Context
	logx.Logger
	articleRepository  updateArticleRepository
	ctxdata            updateArticleCtxData
	articleResponse    updateArticleResponse
	articleValidate    updateArticleValidate
	identityRepository updateArticleIdentityRepository
	knowledgeIndexer   updateArticleKnowledgeIndexer
	serviceToken       updateArticleServiceToken
}

func NewUpdateArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateArticleLogic {
	return &UpdateArticleLogic{
		ctx:                ctx,
		Logger:             logx.WithContext(ctx),
		articleRepository:  svcCtx.ArticleRepository,
		ctxdata:            svcCtx.CtxData,
		articleResponse:    svcCtx.ArticleResponse,
		articleValidate:    svcCtx.ArticleValidate,
		identityRepository: svcCtx.IdentityRepository,
		knowledgeIndexer:   svcCtx.AgentModel,
		serviceToken:       svcCtx.ServiceTokenInterceptor,
	}
}

// 修改文章
func (l *UpdateArticleLogic) UpdateArticle(in *articlerpc.UpdateArticleRequest) (*articlerpc.Response, error) {
	// 更新一篇文章必须满足：身份权限是管理员或者站主并且要更新的文章是本人发布的
	resp := new(articlerpc.Response)
	// 用户信息校验
	updaterID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if updaterID == "" {
		l.Errorw("上下文获取操作用户ID失败")
		return l.articleResponse.FailResponse(resp, "用户信息异常！",
			errcode.Unauthorized, errcode.GetUserInfoFail)
	}

	// 校验文章ID
	articleID, err := l.articleValidate.ValidateSnowID(in.ArticleID)
	if err != nil {
		l.Errorw("校验文章ID参数失败",
			logx.Field("article-id", in.ArticleID),
			logx.Field("error", err),
		)
		return l.articleResponse.FailResponse(resp, err.Error(),
			errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
	}
	if articleID == 0 {
		l.Errorw("校验文章ID失败：文章ID为空",
			logx.Field("article-id", in.ArticleID),
		)
		return l.articleResponse.FailResponse(resp, "请求的文章不存在或已经删除！",
			errcode.NotFound, errcode.ValidateArticleIDFail)
	}

	// 获取用户权限
	updaterRole, err := l.identityRepository.GetUserRole(l.ctx, updaterID)
	if updaterRole < 1 {
		l.Errorw("操作者权限不足或查询用户身份权限等级失败",
			logx.Field("article-id", articleID),
			logx.Field("updater-info", updaterID),
			logx.Field("updater-role", updaterRole),
			logx.Field("error", err),
		)
		return l.articleResponse.FailResponse(resp, "用户信息异常！",
			errcode.Forbidden, errcode.ArticleOperationOutOfBounds)
	}

	// 根据文章ID得到发布者ID
	publisherID, err := l.articleRepository.GetPublisherIDByArticleID(l.ctx, in.ArticleID)
	if err != nil {
		l.Errorw("数据库操作失败：根据文章ID查询发布者ID失败",
			logx.Field("article-id", articleID),
			logx.Field("error", err),
		)
		return l.articleResponse.FailResponse(resp, "数据库操作失败！",
			errcode.InternalError, errcode.GetArticleInfoFail)
	}
	if publisherID == "" {
		l.Errorw("根据文章ID查询到的发布者ID为空",
			logx.Field("article-id", articleID),
		)
		return l.articleResponse.FailResponse(resp, "需要更新的文章不存在！",
			errcode.NotFound, errcode.ArticleNotFound)
	}

	// 更新者与发布者需要是同一个
	if updaterID != publisherID {
		l.Errorw("非文章发布者尝试修改文章，操作被拦截",
			logx.Field("article-id", articleID),
			logx.Field("updater-info", updaterID),
			logx.Field("publisher-info", publisherID),
		)
		return l.articleResponse.FailResponse(resp, "无法修改非本人发布的文章！",
			errcode.Forbidden, errcode.ArticleOperationOutOfBounds)
	}

	cover := ""
	if in.Cover != "" {
		cover, err = l.articleValidate.CheckArticleCover(in.Cover, updaterID)
		if err != nil {
			l.Errorw("校验文章封面失败",
				logx.Field("article-id", articleID),
				logx.Field("updater-info", updaterID),
				logx.Field("cover", in.Cover),
				logx.Field("error", err),
			)
			return l.articleResponse.FailResponse(resp, err.Error(),
				errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
		}
	}

	// 更新操作
	updateOPOK, err := l.articleRepository.UpdateArticleInfo(l.ctx, in.ArticleID, &model.UpdateArticle{
		Title:       in.Title,
		Information: in.Information,
		Content:     in.Content,
		Cover:       cover,
		Tags:        in.Tags,
		Category:    in.Category,
	})
	if err != nil {
		l.Errorw("数据库操作失败：更新文章信息失败",
			logx.Field("article-id", articleID),
			logx.Field("updater-info", updaterID),
			logx.Field("error", err),
		)
		return l.articleResponse.FailResponse(resp, "数据库异常！",
			errcode.InternalError, errcode.UpdateArticleFail)
	}
	if !updateOPOK {
		l.Errorw("数据库更新文章信息影响行数为0，更新未生效",
			logx.Field("article-id", articleID),
			logx.Field("updater-info", updaterID),
		)
	}

	l.scheduleKnowledgeIndex(articleID, updaterID)

	l.Infow("更新文章信息成功",
		logx.Field("article-id", articleID),
		logx.Field("updater-info", updaterID),
		logx.Field("updater-role", updaterRole),
	)
	return l.articleResponse.SuccessResponse(resp, "更新文章操作完成！")
}

// scheduleKnowledgeIndex 在文章修改成功后触发增量切片与向量存储。
func (l *UpdateArticleLogic) scheduleKnowledgeIndex(articleID int64, updaterID string) {
	if l.knowledgeIndexer == nil || l.serviceToken == nil {
		l.Errorw("文章已更新，但知识库索引器未初始化",
			logx.Field("article-id", articleID),
		)
		return
	}

	baseCtx := metadata.AppendToOutgoingContext(
		context.WithoutCancel(l.ctx),
		"service-token", l.serviceToken.GetServiceTokenInConf(),
		"user-id", updaterID,
	)

	go func() {
		defer logging.Recover(baseCtx, "article.knowledge-sync", "update")
		ctx, cancel := context.WithTimeout(baseCtx, 10*time.Minute)
		defer cancel()

		startedAt := time.Now()
		rep, err := l.knowledgeIndexer.SyncKnowledge(ctx, &agentrpc.SyncKnowledgeRequest{Full: false})
		if err != nil {
			l.Errorw("文章修改后知识库增量索引失败",
				logx.Field("article-id", articleID),
				logx.Field("updater-info", updaterID),
				logx.Field("duration-ms", time.Since(startedAt).Milliseconds()),
				logx.Field("error", err),
			)
			return
		}
		if rep.GetResp() == nil || rep.GetResp().GetCode() != errcode.Success {
			l.Errorw("文章修改后知识库增量索引未完成",
				logx.Field("article-id", articleID),
				logx.Field("updater-info", updaterID),
				logx.Field("failed-count", rep.GetFailedCount()),
				logx.Field("duration-ms", time.Since(startedAt).Milliseconds()),
			)
			return
		}

		l.Infow("文章修改后知识库增量索引完成",
			logx.Field("article-id", articleID),
			logx.Field("updater-info", updaterID),
			logx.Field("article-count", rep.GetArticleCount()),
			logx.Field("chunk-count", rep.GetChunkCount()),
			logx.Field("embedded-count", rep.GetEmbeddedCount()),
			logx.Field("duration-ms", time.Since(startedAt).Milliseconds()),
		)
	}()
}
