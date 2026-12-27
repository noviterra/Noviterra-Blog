package logic

import (
	"context"

	"Noviterra/server/app/article/articlerpc/internal/svc"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserArticleListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserArticleListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserArticleListLogic {
	return &GetUserArticleListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 得到用户发布的全部文章列表
func (l *GetUserArticleListLogic) GetUserArticleList(in *articlerpc.GetUserArticleListRequest) (*articlerpc.GetArticleListResponse, error) {
	resp := new(articlerpc.GetArticleListResponse)
	// 参数校验
	articleValidate := validate.NewArticleValidate(validate.NewIdentityValidate())
	data, err := articleValidate.ValidateUserArticleList(validate.InputValidateUserArticleList{
		UserID:   in.UserID,
		Page:     in.Page,
		PageSize: in.PageSize,
	})
	if err != nil {
		l.Errorw("请求参数校验失败：用户文章列表参数",
			logx.Field("user-info", in.UserID),
			logx.Field("page", in.Page),
			logx.Field("page-size", in.PageSize),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleListResponseWithErr(resp, err)
	}

	// 校验userID的权限
	// 只有role>=1 即管理员或超级管理员才能进行发布文章
	// 普通用户的该列表直接返回空就行
	userRole, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, data.UserID)
	if err != nil {
		l.Errorw("数据库操作失败：根据用户ID查询用户身份权限等级失败",
			logx.Field("user-info", data.UserID),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleListResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserInfoFail)
	}
	if userRole < 1 { // 查看的是普通用户
		l.Infow("用户身份权限为普通用户，返回空文章列表",
			logx.Field("user-info", data.UserID),
			logx.Field("user-role", userRole),
		)
		return l.svcCtx.ArticleResponse.SuccessGetArticleListResponse(resp, "列表加载完成！",
			[]model.ArticleList{}, 0)
	}

	// 查询缓存

	// 查询用户发布的文章列表
	articleList, count, err := l.svcCtx.ArticleRepository.GetUserPublishArticleList(l.ctx, data.Page,
		data.PageSize, data.UserID)
	if err != nil {
		l.Errorw("数据库操作失败：查询用户发布的文章列表失败",
			logx.Field("user-info", data.UserID),
			logx.Field("page", data.Page),
			logx.Field("page-size", data.PageSize),
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleListResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetArticleListFail)
	}

	// 回写缓存

	l.Infow("获取用户发布的文章列表成功",
		logx.Field("user-info", data.UserID),
		logx.Field("page", data.Page),
		logx.Field("page-size", data.PageSize),
		logx.Field("article-count", count),
	)
	return l.svcCtx.ArticleResponse.SuccessGetArticleListResponse(resp, "文章列表加载完成！", articleList, count)
}
