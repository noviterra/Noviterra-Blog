// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/article/articleapi/internal/svc"
	"Noviterra/server/app/article/articleapi/internal/types"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"errors"
	"mime/multipart"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type publishArticleModel interface {
	PublishArticle(ctx context.Context,
		in *articlerpc.PublishArticleRequest, opts ...grpc.CallOption) (*articlerpc.PublishArticleResponse, error)
	UpdateArticleCover(ctx context.Context, in *articlerpc.UpdateArticleCoverRequest, opts ...grpc.CallOption) (*articlerpc.UpdateArticleCoverResponse, error)
}

type publishArticleValidate interface {
	ValidateCoverUpload(header *multipart.FileHeader, file multipart.File) error
	SaveImageFile(header *multipart.FileHeader, file multipart.File, fileDie string, articleID int64) (string, error)
}

type publishArticlectxdata interface {
	GetUserIDFromContext(ctx context.Context) string
	GetUserRoleFromContext(ctx context.Context) int
}

type publishArticleServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
}
type PublishArticleLogic struct {
	logx.Logger
	ctx                     context.Context
	articleModel            publishArticleModel
	commentValidate         publishArticleValidate
	ctxdata                 publishArticlectxdata
	serciceTokenInterceptor publishArticleServiceTokenInterceptor
}

func NewPublishArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishArticleLogic {
	return &PublishArticleLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		articleModel:            svcCtx.ArticleModel,
		commentValidate:         svcCtx.ArticleValidate,
		ctxdata:                 svcCtx.CtxData,
		serciceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *PublishArticleLogic) PublishArticle(req *types.PublishArticleRequest,
	header *multipart.FileHeader, file multipart.File) (resp *types.PublishArticleResponse, err error) {
	// todo: add your logic here and delete this line
	resp = new(types.PublishArticleResponse)

	// 参数格式校验
	if err := Validate.Struct(*req); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) && len(errs) > 0 {
			l.Errorw("发布文章：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return failPublishArticle(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("发布文章：参数校验失败",
			logx.Field("error", err),
		)
		return failPublishArticle(resp, "文章发布失败", errcode.InternalError, errcode.PublishArticleFail)
	}

	// 从上下文中获取用户ID
	publisherID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if publisherID == "" {
		l.Errorw("发布文章：身份校验失败")
		return failPublishArticle(resp, "用户ID为空！", errcode.InvalidParam, errcode.Failed)
	}

	// 获取用户身份权限
	role := l.ctxdata.GetUserRoleFromContext(l.ctx)
	if role < 1 { // 1管理员 2超级管理员
		l.Errorw("发布文章：操作权限不足",
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
		)
		return failPublishArticle(resp, "用户身份权限不足！", errcode.InvalidParam, errcode.Failed)
	}

	if err := l.commentValidate.ValidateCoverUpload(header, file); err != nil {
		return failPublishArticle(resp, err.Error(), errcode.InvalidParam, errcode.ValidateArticleCoverFail)
	}

	// 将用户信息注入metadata
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serciceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", publisherID,
	)

	// 调用rpc服务方法 执行发布文章核心业务
	rep, err := l.articleModel.PublishArticle(ctx, &articlerpc.PublishArticleRequest{
		Tags:        req.Tags,
		Title:       req.Title,
		Content:     req.Content,
		Information: req.Information,
		Category:    req.Category,
	})
	if err != nil {
		l.Errorw("发布文章：RPC 调用失败",
			logx.Field("rpc", "PublishArticle"),
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
			logx.Field("error", err),
		)
		return failPublishArticle(resp, "文章发布失败", errcode.InternalError, errcode.PublishArticleFail)
	}
	if rep.GetResp() == nil || (rep.GetResp().GetCode() == errcode.Success && rep.GetArticleID() <= 0) {
		l.Errorw("发布文章：RPC 响应缺少状态或有效文章 ID",
			logx.Field("rpc", "PublishArticle"),
			logx.Field("publisher-id", publisherID),
		)
		return failPublishArticle(resp, "文章发布失败", errcode.InternalError, errcode.PublishArticleFail)
	}
	if rep.Resp.Code != errcode.Success {
		l.Errorw("发布文章：RPC 返回业务失败",
			logx.Field("rpc", "PublishArticle"),
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
		)
		return failPublishArticle(resp, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
	}

	resp.ArticleID = strconv.FormatInt(rep.ArticleID, 10)

	// 文件校验 图片保存的名称格式为  cover*time*.* 保证进入数据库更新操作时rowAffected不为0
	cover, err := l.commentValidate.SaveImageFile(header, file, "articlecover", rep.ArticleID)
	if err != nil {
		l.Errorw("发布文章：保存封面文件失败",
			logx.Field("article-id", rep.ArticleID),
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
			logx.Field("error", err),
		)
		return failPublishArticle(resp, "文章已发布，但保存封面失败", errcode.InternalError, errcode.UpdateArticleCoverFail)
	}
	if cover == "" {
		l.Errorw("发布文章：封面文件名为空",
			logx.Field("article-id", rep.ArticleID),
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
		)
		return failPublishArticle(resp, "文章已发布，但保存封面失败", errcode.InternalError, errcode.UpdateArticleCoverFail)
	}
	// 更新cover字段  使用注入了metadata数据的ctx
	rep2, err := l.articleModel.UpdateArticleCover(ctx, &articlerpc.UpdateArticleCoverRequest{
		NewCover:  cover,
		ArticleID: rep.ArticleID,
	})
	if err != nil {
		l.Errorw("发布文章后更新封面：RPC 调用失败",
			logx.Field("rpc", "UpdateArticleCover"),
			logx.Field("article-id", rep.ArticleID),
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
			logx.Field("error", err),
		)
		return failPublishArticle(resp, "文章已发布，但封面更新失败", errcode.InternalError, errcode.UpdateArticleCoverFail)
	}
	if rep2.GetResp() == nil {
		l.Errorw("发布文章后更新封面：RPC 响应缺少状态",
			logx.Field("rpc", "UpdateArticleCover"),
			logx.Field("article-id", rep.ArticleID),
		)
		return failPublishArticle(resp, "文章已发布，但封面更新失败", errcode.InternalError, errcode.UpdateArticleCoverFail)
	}
	if rep2.Resp.Code != errcode.Success {
		l.Errorw("发布文章后更新封面：RPC 返回业务失败",
			logx.Field("rpc", "UpdateArticleCover"),
			logx.Field("article-id", rep.ArticleID),
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
			logx.Field("code", rep2.Resp.Code),
			logx.Field("status", rep2.Resp.Status),
		)
		return failPublishArticle(resp, "文章已发布，但封面更新失败", int(rep2.Resp.Status), errcode.UpdateArticleCoverFail)
	}

	l.Infow("发布文章成功",
		logx.Field("article-id", rep.ArticleID),
		logx.Field("publisher-id", publisherID),
		logx.Field("publisher-role", role),
	)
	resp.Response = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "文章发布成功！",
	}
	return resp, nil
}

func failPublishArticle(
	resp *types.PublishArticleResponse,
	msg string,
	status, code int,
) (*types.PublishArticleResponse, error) {
	resp.Response = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}
	return resp, nil
}
