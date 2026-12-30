package logic

import (
	"context"
	"time"

	"Noviterra/server/domain/model"
	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/pkg/shared/logging"
	"Noviterra/server/rpc/agent/types/agentrpc"
	"Noviterra/server/rpc/article/svc"
	"Noviterra/server/rpc/article/types/articlerpc"

	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
)

type UpdateArticleLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateArticleLogic {
	return &UpdateArticleLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 修改文章
func (l *UpdateArticleLogic) UpdateArticle(in *articlerpc.UpdateArticleRequest) (*articlerpc.Response, error) {
	// 更新一篇文章必须满足：身份权限是管理员或者站主并且要更新的文章是本人发布的
	resp := new(articlerpc.Response)
	// 用户信息校验
	updaterID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if updaterID == "" {
		l.Error("上下文获取操作用户ID失败")
		return l.svcCtx.ArticleResponse.FailResponse(resp, "用户信息异常！",
			errcode.Unauthorized, errcode.GetUserInfoFail)
	}

	// 校验文章ID
	articleValidate := validate.NewArticleValidate(validate.NewIdentityValidate())
	articleID, err := articleValidate.ValidateSnowID(in.ArticleID)
	if err != nil {
		l.Error("校验文章ID参数失败",
			zap.Any("article-id", in.ArticleID),
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailResponse(resp, err.Error(),
			errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
	}
	if articleID == 0 {
		l.Error("校验文章ID失败：文章ID为空",
			zap.Any("article-id", in.ArticleID),
		)
		return l.svcCtx.ArticleResponse.FailResponse(resp, "请求的文章不存在或已经删除！",
			errcode.NotFound, errcode.ValidateArticleIDFail)
	}

	// 获取用户权限
	updaterRole, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, updaterID)
	if updaterRole < 1 {
		l.Error("操作者权限不足或查询用户身份权限等级失败",
			zap.Any("article-id", articleID),
			zap.Any("updater-info", updaterID),
			zap.Any("updater-role", updaterRole),
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailResponse(resp, "用户信息异常！",
			errcode.Forbidden, errcode.ArticleOperationOutOfBounds)
	}

	// 根据文章ID得到发布者ID
	publisherID, err := l.svcCtx.ArticleRepository.GetPublisherIDByArticleID(l.ctx, in.ArticleID)
	if err != nil {
		l.Error("数据库操作失败：根据文章ID查询发布者ID失败",
			zap.Any("article-id", articleID),
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailResponse(resp, "数据库操作失败！",
			errcode.InternalError, errcode.GetArticleInfoFail)
	}
	if publisherID == "" {
		l.Error("根据文章ID查询到的发布者ID为空",
			zap.Any("article-id", articleID),
		)
		return l.svcCtx.ArticleResponse.FailResponse(resp, "需要更新的文章不存在！",
			errcode.NotFound, errcode.ArticleNotFound)
	}

	// 更新者与发布者需要是同一个
	if updaterID != publisherID {
		l.Error("非文章发布者尝试修改文章，操作被拦截",
			zap.Any("article-id", articleID),
			zap.Any("updater-info", updaterID),
			zap.Any("publisher-info", publisherID),
		)
		return l.svcCtx.ArticleResponse.FailResponse(resp, "无法修改非本人发布的文章！",
			errcode.Forbidden, errcode.ArticleOperationOutOfBounds)
	}

	cover := ""
	if in.Cover != "" {
		cover, err = articleValidate.CheckArticleCover(in.Cover, updaterID)
		if err != nil {
			l.Error("校验文章封面失败",
				zap.Any("article-id", articleID),
				zap.Any("updater-info", updaterID),
				zap.Any("cover", in.Cover),
				zap.Any("error", err),
			)
			return l.svcCtx.ArticleResponse.FailResponse(resp, err.Error(),
				errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
		}
	}

	// 更新操作
	updateOPOK, err := l.svcCtx.ArticleRepository.UpdateArticleInfo(l.ctx, in.ArticleID, &model.UpdateArticle{
		Title:       in.Title,
		Information: in.Information,
		Content:     in.Content,
		Cover:       cover,
		Tags:        in.Tags,
		Category:    in.Category,
	})
	if err != nil {
		l.Error("数据库操作失败：更新文章信息失败",
			zap.Any("article-id", articleID),
			zap.Any("updater-info", updaterID),
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailResponse(resp, "数据库异常！",
			errcode.InternalError, errcode.UpdateArticleFail)
	}
	if !updateOPOK {
		l.Error("数据库更新文章信息影响行数为0，更新未生效",
			zap.Any("article-id", articleID),
			zap.Any("updater-info", updaterID),
		)
	}

	l.scheduleKnowledgeIndex(articleID, updaterID)

	l.Info("更新文章信息成功",
		zap.Any("article-id", articleID),
		zap.Any("updater-info", updaterID),
		zap.Any("updater-role", updaterRole),
	)
	return l.svcCtx.ArticleResponse.SuccessResponse(resp, "更新文章操作完成！")
}

// scheduleKnowledgeIndex 在文章修改成功后触发增量切片与向量存储。
func (l *UpdateArticleLogic) scheduleKnowledgeIndex(articleID int64, updaterID string) {
	if l.svcCtx.AgentModel == nil || l.svcCtx.ServiceTokenInterceptor == nil {
		l.Error("文章已更新，但知识库索引器未初始化",
			zap.Any("article-id", articleID),
		)
		return
	}

	baseCtx := metadata.AppendToOutgoingContext(
		context.WithoutCancel(l.ctx),
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", updaterID,
	)

	go func() {
		defer logging.Recover(baseCtx, "article.knowledge-sync", "update")
		ctx, cancel := context.WithTimeout(baseCtx, 10*time.Minute)
		defer cancel()

		startedAt := time.Now()
		rep, err := l.svcCtx.AgentModel.SyncKnowledge(ctx, &agentrpc.SyncKnowledgeRequest{Full: false})
		if err != nil {
			l.Error("文章修改后知识库增量索引失败",
				zap.Any("article-id", articleID),
				zap.Any("updater-info", updaterID),
				zap.Any("duration-ms", time.Since(startedAt).Milliseconds()),
				zap.Any("error", err),
			)
			return
		}
		if rep.GetResp() == nil || rep.GetResp().GetCode() != errcode.Success {
			l.Error("文章修改后知识库增量索引未完成",
				zap.Any("article-id", articleID),
				zap.Any("updater-info", updaterID),
				zap.Any("failed-count", rep.GetFailedCount()),
				zap.Any("duration-ms", time.Since(startedAt).Milliseconds()),
			)
			return
		}

		l.Info("文章修改后知识库增量索引完成",
			zap.Any("article-id", articleID),
			zap.Any("updater-info", updaterID),
			zap.Any("article-count", rep.GetArticleCount()),
			zap.Any("chunk-count", rep.GetChunkCount()),
			zap.Any("embedded-count", rep.GetEmbeddedCount()),
			zap.Any("duration-ms", time.Since(startedAt).Milliseconds()),
		)
	}()
}
