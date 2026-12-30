package logic

import (
	"context"

	"Noviterra/server/domain/model"
	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/comment/svc"
	"Noviterra/server/rpc/comment/types/commentrpc"

	"go.uber.org/zap"
)

type GetTreeCommentLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetTreeCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTreeCommentLogic {
	return &GetTreeCommentLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 得到某个评论的全部子评论
func (l *GetTreeCommentLogic) GetTreeComment(in *commentrpc.GetTreeCommentRequest) (*commentrpc.GetTreeCommentResponse, error) {

	resp := new(commentrpc.GetTreeCommentResponse)

	// 参数校验
	articleValidate := validate.NewArticleValidate(validate.NewIdentityValidate())
	commentID, err := articleValidate.ValidateSnowID(in.CommentID)
	if err != nil {
		l.Error("校验评论ID参数失败",
			zap.Any("comment-id", in.CommentID),
			zap.Any("error", err),
		)
		return l.svcCtx.CommentResponse.FailGetTreeResponseWithErr(resp, err)
	}

	var treeCommentList []model.CommentNode
	// 读取缓存
	treeCommentList, cacheOK, err := l.svcCtx.CommentCache.GetTreeComment(l.ctx, commentID)
	if err != nil {
		l.Error("缓存操作失败：查询评论树缓存失败",
			zap.Any("comment-id", commentID),
			zap.Any("error", err),
		)
		return l.svcCtx.CommentResponse.FailGetTreeResponse(resp, "系统繁忙，评论加载失败！",
			errcode.InternalError, errcode.GetTreeCommentCacheFail)
	}
	if !cacheOK { // 缓存未命中
		l.Info("评论树缓存未命中，查询数据库",
			zap.Any("comment-id", commentID),
		)
		// 查库
		treeCommentList, err = l.svcCtx.CommentRepository.OpenComment(l.ctx, commentID)
		if err != nil {
			l.Error("数据库操作失败：查询评论树失败",
				zap.Any("comment-id", commentID),
				zap.Any("error", err),
			)
			return l.svcCtx.CommentResponse.FailGetTreeResponse(resp, "系统繁忙，评论加载失败！",
				errcode.InternalError, errcode.GetTreeCommentFail)
		}
	}
	if len(treeCommentList) == 0 {
		return l.svcCtx.CommentResponse.SuccessTreeResponseNoData(resp)
	}
	// 缓存回写
	err = l.svcCtx.CommentCache.SetTreeComment(l.ctx, commentID, treeCommentList)
	if err != nil {
		l.Error("缓存操作失败：写入评论树缓存失败",
			zap.Any("comment-id", commentID),
			zap.Any("comment-count", len(treeCommentList)),
			zap.Any("error", err),
		)
	}

	// 提取出用户列表
	speakerIDs := common.NewDataDeduplication().GetUserIDListsFromTreeComment(treeCommentList)

	// 查库 得到用户信息表
	treeCommentSpeakerInfo, err := l.svcCtx.UserRepository.GetUserInfoInComment(l.ctx, speakerIDs)
	if err != nil {
		l.Error("数据库操作失败：查询评论树用户信息失败",
			zap.Any("comment-id", commentID),
			zap.Any("speaker-count", len(speakerIDs)),
			zap.Any("error", err),
		)
		return l.svcCtx.CommentResponse.FailGetTreeResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetTreeCommentUserInfoFail)
	}
	if len(treeCommentSpeakerInfo) == 0 {
		return l.svcCtx.CommentResponse.SuccessTreeResponseNoData(resp)
	}

	// 获取用户登录状态
	id := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	loginStatus := l.svcCtx.CtxData.GetUserLoginStatus(l.ctx)

	l.Info("查询评论树成功",
		zap.Any("comment-id", commentID),
		zap.Any("comment-count", len(treeCommentList)),
		zap.Any("speaker-count", len(treeCommentSpeakerInfo)),
	)
	return l.svcCtx.CommentResponse.SuccessGetTreeResponse(
		resp,
		treeCommentList,
		treeCommentSpeakerInfo,
		loginStatus && id != "",
	)
}
