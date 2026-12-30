package logic

import (
	"context"

	"Noviterra/server/domain/model"
	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/article/svc"
	"Noviterra/server/rpc/article/types/articlerpc"

	"go.uber.org/zap"
)

type GetUserLikeArticleListLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserLikeArticleListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserLikeArticleListLogic {
	return &GetUserLikeArticleListLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 得到用户点赞或收藏的全部文章列表
func (l *GetUserLikeArticleListLogic) GetUserLikeArticleList(in *articlerpc.GetUserLikeCollectArticleListRequest) (*articlerpc.GetArticleListResponse, error) {
	resp := new(articlerpc.GetArticleListResponse)

	// 参数校验
	identityValidate := validate.NewIdentityValidate()
	commentValidate := validate.NewCommentValidate(identityValidate, validate.NewArticleValidate(identityValidate))
	param, err := commentValidate.ValidateUserLikeCollectArticleList(validate.InputUserLikeCollectArticleList{
		UserID:   in.UserID,
		Page:     in.Page,
		PageSize: in.PageSize,
		Fileds:   in.Field,
	})
	if err != nil {
		l.Error("请求参数校验失败：用户点赞或收藏文章列表参数",
			zap.Any("user-info", in.UserID),
			zap.Any("page", in.Page),
			zap.Any("page-size", in.PageSize),
			zap.Any("field", in.Field),
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleListResponseWithErr(resp, err)
	}

	// 被查询用户ID校验 查询用户ID是否存在
	idExist, err := l.svcCtx.IdentityRepository.CheckIDExists(l.ctx, param.UserID)
	if err != nil {
		l.Error("数据库操作失败：校验用户ID是否存在失败",
			zap.Any("user-info", param.UserID),
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleListResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserInfoFail)
	}
	if !idExist {
		l.Error("用户账号不存在",
			zap.Any("user-info", param.UserID),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleListResponse(resp, "查看的用户信息异常！",
			errcode.InternalError, errcode.ValidateUserInfoFail)
	}

	// 查询缓存 得到用户全部点赞或收藏的文章ID
	ids, err := l.svcCtx.CommentCache.GetUserLikeCollectArticleList(l.ctx, param.UserID, param.Fileds)
	if err != nil {
		l.Error("缓存操作失败：查询用户点赞或收藏文章ID列表失败",
			zap.Any("user-info", param.UserID),
			zap.Any("field", param.Fileds),
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleListResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetArticleCacheFail)
	}
	if len(ids) == 0 {
		l.Info("用户点赞或收藏文章ID列表为空",
			zap.Any("user-info", param.UserID),
			zap.Any("field", param.Fileds),
		)
		return l.svcCtx.ArticleResponse.SuccessGetArticleListResponse(resp, "列表加载完成！",
			[]model.ArticleList{}, 0)
	}

	// ids不为空 查库
	articleList, total, err := l.svcCtx.ArticleRepository.GetArticleListByArticleID(l.ctx, ids, param.Page, param.PageSize)
	if err != nil {
		l.Error("数据库操作失败：根据文章ID列表查询文章列表失败",
			zap.Any("user-info", param.UserID),
			zap.Any("field", param.Fileds),
			zap.Any("page", param.Page),
			zap.Any("page-size", param.PageSize),
			zap.Any("article-id-count", len(ids)),
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailGetArticleListResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetArticleListFail)
	}

	l.Info("获取用户点赞或收藏文章列表成功",
		zap.Any("user-info", param.UserID),
		zap.Any("field", param.Fileds),
		zap.Any("page", param.Page),
		zap.Any("page-size", param.PageSize),
		zap.Any("article-count", total),
	)
	return l.svcCtx.ArticleResponse.SuccessGetArticleListResponse(resp, "列表加载完成！", articleList, total)
}
