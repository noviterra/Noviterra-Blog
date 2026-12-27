// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"
	"errors"

	"Noviterra/server/app/article/articleapi/internal/svc"
	"Noviterra/server/app/article/articleapi/internal/types"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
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

func (l *GetArticleDetailLogic) GetArticleDetail(req *types.GetArticleDetailRequest) (resp *types.GetArticleDetailResponse, err error) {
	// todo: add your logic here and delete this line
	resp = new(types.GetArticleDetailResponse)

	if err := Validate.Struct(*req); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) && len(errs) > 0 {
			l.Errorw("获取文章详情：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return l.failGetArticleDetailResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("获取文章详情：参数校验失败",
			logx.Field("error", err),
		)
		return l.failGetArticleDetailResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	// 对于api层不需要鉴权的接口 也要将rpc服务凭证传入到metadata中
	ctx := metadata.AppendToOutgoingContext(l.ctx, "service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf())
	if userID := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx); userID != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "user-id", userID)
	} else {
		ctx = metadata.AppendToOutgoingContext(ctx, "skip-token", l.svcCtx.ServiceTokenInterceptor.GetSkipTokenInConf())
	}

	rep, err := l.svcCtx.ArticleModel.GetArticleDetail(ctx, &articlerpc.GetArticleDetailRequest{
		ArticleID: req.ArticleID,
	})
	if err != nil {
		l.Errorw("获取文章详情：RPC 调用失败",
			logx.Field("rpc", "GetArticleDetail"),
			logx.Field("article-id", req.ArticleID),
			logx.Field("error", err),
		)
		return l.failGetArticleDetailResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.GetResp() == nil {
		return l.failGetArticleDetailResponse(resp, "文章加载失败", errcode.InternalError, errcode.GetArticleInfoFail)
	}
	if rep.Resp.Code != errcode.Success {
		l.Errorw("获取文章详情：RPC 返回业务失败",
			logx.Field("rpc", "GetArticleDetail"),
			logx.Field("article-id", req.ArticleID),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
		)
		return l.failGetArticleDetailResponse(resp, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
	}

	if rep.GetA() == nil {
		return l.failGetArticleDetailResponse(resp, "文章加载失败", errcode.InternalError, errcode.GetArticleInfoFail)
	}
	l.Infow("获取文章详情成功",
		logx.Field("article-id", req.ArticleID),
	)
	return l.successGetArticleDetailResponse(resp, rep)
}

func (l *GetArticleDetailLogic) failGetArticleDetailResponse(resp *types.GetArticleDetailResponse, msg string, status, code int) (*types.GetArticleDetailResponse, error) {
	resp.Article = types.Article{}

	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

func (l *GetArticleDetailLogic) failGetArticleDetailResponseWithErr(resp *types.GetArticleDetailResponse, err error, status, code int) (*types.GetArticleDetailResponse, error) {
	resp.Article = types.Article{}

	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: "服务错误：" + err.Error(),
	}

	return resp, nil
}

func (l *GetArticleDetailLogic) successGetArticleDetailResponse(resp *types.GetArticleDetailResponse, rep *articlerpc.GetArticleDetailResponse) (*types.GetArticleDetailResponse, error) {
	// 数据映射
	resp.Article.PublisherID = rep.A.PublisherID
	resp.Article.Status = int(rep.A.Status)
	resp.Article.Title = rep.A.Title
	resp.Article.Cover = rep.A.Cover
	resp.Article.Content = rep.A.Content
	resp.Article.Information = rep.A.Information
	resp.Article.Tags = rep.A.Tags
	commonUtils := common.NewCommonUtils()
	resp.Article.CreatedAt = commonUtils.ToStringTime(rep.A.CreatedAt)
	resp.Article.UpdatedAt = commonUtils.ToStringTime(rep.A.UpdatedAt)
	resp.Article.ArticleID = rep.A.ArticleID

	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "文章加载完成！",
	}

	return resp, nil
}
