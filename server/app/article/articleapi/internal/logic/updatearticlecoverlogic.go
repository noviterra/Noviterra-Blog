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

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type updateArticleCoverArticleModel interface {
	UpdateArticleCover(ctx context.Context, in *articlerpc.UpdateArticleCoverRequest, opts ...grpc.CallOption) (*articlerpc.UpdateArticleCoverResponse, error)
}

type updateArticleCoverctxdata interface {
	GetUserIDFromContext(ctx context.Context) string
	GetUserRoleFromContext(ctx context.Context) int
}

type updateArticleCoverServiceTokenInterceptor interface {
	GetServiceTokenInConf() string
}

type updatearticlecoverArticleValidate interface {
	SaveImageFile(header *multipart.FileHeader, file multipart.File, saveDir string, fileName int64) (string, error)
}

type UpdateArticleCoverLogic struct {
	logx.Logger
	ctx                     context.Context
	articleModel            updateArticleCoverArticleModel
	articleValidate         updatearticlecoverArticleValidate
	ctxdata                 updateArticleCoverctxdata
	serviceTokenInterceptor updateArticleCoverServiceTokenInterceptor
}

func NewUpdateArticleCoverLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateArticleCoverLogic {
	return &UpdateArticleCoverLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		articleModel:            svcCtx.ArticleModel,
		articleValidate:         svcCtx.ArticleValidate,
		ctxdata:                 svcCtx.CtxData,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
	}
}

func (l *UpdateArticleCoverLogic) UpdateArticleCover(req *types.UpdateArticleCoverRequest,
	header *multipart.FileHeader, file multipart.File) (resp *types.UpdateArticleCoverResponse, err error) {
	// todo: add your logic here and delete this line
	resp = new(types.UpdateArticleCoverResponse)

	if err := Validate.Struct(*req); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) && len(errs) > 0 {
			l.Errorw("更新文章封面：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return l.failUpdateArticleCoverResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("更新文章封面：参数校验失败",
			logx.Field("error", err),
		)
		return l.failUpdateArticleCoverResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	// 从上下文中获取用户ID
	publisherID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if publisherID == "" {
		l.Errorw("更新文章封面：身份校验失败",
			logx.Field("article-id", req.ArticleID),
		)
		return l.failUpdateArticleCoverResponse(resp, "用户ID为空！", errcode.InvalidParam, errcode.Failed)
	}

	// 获取用户身份权限
	role := l.ctxdata.GetUserRoleFromContext(l.ctx)
	if role < 1 {
		l.Errorw("更新文章封面：操作权限不足",
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
			logx.Field("article-id", req.ArticleID),
		)
		return l.failUpdateArticleCoverResponse(resp, "用户ID为空！", errcode.InvalidParam, errcode.Failed)
	}

	// 信息注入到metadata中
	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", publisherID,
	)

	// 文件校验 图片保存的名称格式为  cover*time*.*
	cover, err := l.articleValidate.SaveImageFile(header, file, "articlecover", req.ArticleID)
	if err != nil {
		l.Errorw("更新文章封面：保存封面文件失败",
			logx.Field("article-id", req.ArticleID),
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
			logx.Field("error", err),
		)
		return l.failUpdateArticleCoverResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if cover == "" {
		l.Errorw("更新文章封面：封面文件名为空",
			logx.Field("article-id", req.ArticleID),
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
		)
		return l.failUpdateArticleCoverResponse(resp, "封面为空！", errcode.InvalidParam, errcode.Failed)
	}

	// 调用rpc服务方法 执行核心业务
	rep, err := l.articleModel.UpdateArticleCover(ctx, &articlerpc.UpdateArticleCoverRequest{
		ArticleID: req.ArticleID,
		NewCover:  cover,
	})
	if err != nil {
		l.Errorw("更新文章封面：RPC 调用失败",
			logx.Field("rpc", "UpdateArticleCover"),
			logx.Field("article-id", req.ArticleID),
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
			logx.Field("error", err),
		)
		return l.failUpdateArticleCoverResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.Resp.Code != 0 {
		l.Errorw("更新文章封面：RPC 返回业务失败",
			logx.Field("rpc", "UpdateArticleCover"),
			logx.Field("article-id", req.ArticleID),
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
		)
		return l.failUpdateArticleCoverResponse(resp, rep.Resp.Message, errcode.InvalidParam, int(rep.Resp.Code))
	}

	l.Infow("更新文章封面成功",
		logx.Field("article-id", req.ArticleID),
		logx.Field("publisher-id", publisherID),
		logx.Field("publisher-role", role),
	)
	return l.successUpdateArticleCoverResponse(resp, rep)
}

func (l *UpdateArticleCoverLogic) failUpdateArticleCoverResponse(resp *types.UpdateArticleCoverResponse, msg string, status, code int) (*types.UpdateArticleCoverResponse, error) {
	resp.Cover = ""

	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

func (l *UpdateArticleCoverLogic) failUpdateArticleCoverResponseWithErr(resp *types.UpdateArticleCoverResponse, err error, status, code int) (*types.UpdateArticleCoverResponse, error) {
	resp.Cover = ""

	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: "服务失败：" + err.Error(),
	}

	return resp, nil
}

func (l *UpdateArticleCoverLogic) successUpdateArticleCoverResponse(resp *types.UpdateArticleCoverResponse, rep *articlerpc.UpdateArticleCoverResponse) (*types.UpdateArticleCoverResponse, error) {
	resp.Cover = rep.Cover

	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "封面更新完成！",
	}

	return resp, nil
}
