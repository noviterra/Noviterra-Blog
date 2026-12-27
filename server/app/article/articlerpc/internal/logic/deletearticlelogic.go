package logic

import (
	"context"
	"time"

	"Noviterra/server/app/agent/agentrpc/types/agentrpc"
	"Noviterra/server/app/article/articlerpc/internal/svc"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/pkg/shared/logging"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
)

type DeleteArticleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteArticleLogic {
	return &DeleteArticleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 删除文章
func (l *DeleteArticleLogic) DeleteArticle(in *articlerpc.DeleteArticleRequest) (*articlerpc.Response, error) {
	// 删除规则 必须满足其一：身份权限是站主 或 身份权限是管理员并且要删除的文章是自己发布的
	resp := new(articlerpc.Response)
	// 删除文章 需要身份校验
	deleterID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if deleterID == "" {
		l.Errorw("上下文获取操作用户ID失败")
		return l.svcCtx.ArticleResponse.FailResponse(resp, "用户ID为空，请正常访问资源！",
			errcode.Unauthorized, errcode.GetUserInfoFail)
	}

	// 校验发起删除请求者的用户权限 至少管理员能操作
	deleterRole, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, deleterID)
	if deleterRole < 1 { // 1管理员 2站主
		l.Errorw("操作者权限不足或查询用户身份权限等级失败",
			logx.Field("operator-info", deleterID),
			logx.Field("operator-role", deleterRole),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailResponse(resp, "权限不足",
			errcode.Forbidden, errcode.ArticleOperationOutOfBounds)
	}

	// 校验文章ID
	articleValidate := validate.NewArticleValidate(validate.NewIdentityValidate())
	articleID, err := articleValidate.ValidateSnowID(in.ArticleID)
	if err != nil {
		l.Errorw("校验文章ID参数失败",
			logx.Field("article-id", in.ArticleID),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailResponseWithErr(resp, err)
	}
	if articleID == 0 {
		l.Errorw("校验文章ID失败：文章ID为空",
			logx.Field("article-id", in.ArticleID),
		)
		return l.svcCtx.ArticleResponse.FailResponse(resp, "文章不存在！",
			errcode.NotFound, errcode.ValidateArticleIDFail)
	}

	// 根据文章ID获取文章发布者（此操作也可以侧面测出文章ID是否存在） 并得到文章发布者的身份权限
	publisherID, err := l.svcCtx.ArticleRepository.GetPublisherIDByArticleID(l.ctx, in.ArticleID)
	if err != nil {
		l.Errorw("数据库操作失败：根据文章ID查询发布者ID失败",
			logx.Field("article-id", in.ArticleID),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailResponse(resp, "数据库操作失败！",
			errcode.InternalError, errcode.GetArticleInfoFail)
	}
	if publisherID == "" {
		l.Errorw("根据文章ID查询到的发布者ID为空",
			logx.Field("article-id", in.ArticleID),
		)
		return l.svcCtx.ArticleResponse.FailResponse(resp, "要删除的文章不存在！",
			errcode.NotFound, errcode.ArticleNotFound)
	}

	// 判断删除者与发布者是否是同一个
	if deleterID != publisherID { // 不是同一个则对比权限
		// 获取发布者的身份权限
		publisherRole, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, publisherID)
		if err != nil {
			l.Errorw("数据库操作失败：根据发布者ID查询用户身份权限等级失败",
				logx.Field("publisher-info", publisherID),
				logx.Field("error", err),
			)
			return l.svcCtx.ArticleResponse.FailResponse(resp, "数据库操作失败！",
				errcode.InternalError, errcode.GetUserInfoFail)
		}
		if deleterRole <= publisherRole { // 相同权限不可删除 只有高一级才可执行
			l.Errorw("操作者权限不高于发布者，删除操作被拦截",
				logx.Field("operator-info", deleterID),
				logx.Field("operator-role", deleterRole),
				logx.Field("publisher-info", publisherID),
				logx.Field("publisher-role", publisherRole),
			)
			return l.svcCtx.ArticleResponse.FailResponse(resp, "权限不高于发布者，删除失败！",
				errcode.Forbidden, errcode.ArticleOperationOutOfBounds)
		}
		// 过滤得到的是 删除者的权限大于发布者
	}
	// 执行删除操作
	deleteOK, err := l.svcCtx.ArticleRepository.DeleteArticle(l.ctx, in.ArticleID, deleterID)
	if err != nil {
		l.Errorw("数据库操作失败：删除文章失败",
			logx.Field("article-id", in.ArticleID),
			logx.Field("operator-info", deleterID),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailResponse(resp, "数据库操作失败！",
			errcode.InternalError, errcode.DeleteArticleFail)
	}
	if !deleteOK {
		l.Errorw("数据库删除文章影响行数为0，删除未生效",
			logx.Field("article-id", in.ArticleID),
		)
	}

	l.scheduleKnowledgeIndex(articleID, deleterID)

	l.Infow("删除文章成功",
		logx.Field("article-id", in.ArticleID),
		logx.Field("operator-info", deleterID),
		logx.Field("operator-role", deleterRole),
	)
	return l.svcCtx.ArticleResponse.SuccessResponse(resp, "文章删除成功！")
}

// scheduleKnowledgeIndex 在文章删除成功后触发增量清理切片与向量存储。
func (l *DeleteArticleLogic) scheduleKnowledgeIndex(articleID int64, deleterID string) {
	if l.svcCtx.AgentModel == nil || l.svcCtx.ServiceTokenInterceptor == nil {
		l.Errorw("文章已删除，但知识库索引器未初始化",
			logx.Field("article-id", articleID),
		)
		return
	}

	baseCtx := metadata.AppendToOutgoingContext(
		context.WithoutCancel(l.ctx),
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", deleterID,
	)

	go func() {
		defer logging.Recover(baseCtx, "article.knowledge-sync", "delete")
		ctx, cancel := context.WithTimeout(baseCtx, 10*time.Minute)
		defer cancel()

		startedAt := time.Now()
		rep, err := l.svcCtx.AgentModel.SyncKnowledge(ctx, &agentrpc.SyncKnowledgeRequest{Full: false})
		if err != nil {
			l.Errorw("文章删除后知识库增量索引失败",
				logx.Field("article-id", articleID),
				logx.Field("operator-info", deleterID),
				logx.Field("duration-ms", time.Since(startedAt).Milliseconds()),
				logx.Field("error", err),
			)
			return
		}
		if rep.GetResp() == nil || rep.GetResp().GetCode() != errcode.Success {
			l.Errorw("文章删除后知识库增量索引未完成",
				logx.Field("article-id", articleID),
				logx.Field("operator-info", deleterID),
				logx.Field("skipped-count", rep.GetSkippedCount()),
				logx.Field("failed-count", rep.GetFailedCount()),
				logx.Field("duration-ms", time.Since(startedAt).Milliseconds()),
			)
			return
		}

		l.Infow("文章删除后知识库增量索引完成",
			logx.Field("article-id", articleID),
			logx.Field("operator-info", deleterID),
			logx.Field("article-count", rep.GetArticleCount()),
			logx.Field("chunk-count", rep.GetChunkCount()),
			logx.Field("skipped-count", rep.GetSkippedCount()),
			logx.Field("duration-ms", time.Since(startedAt).Milliseconds()),
		)
	}()
}
