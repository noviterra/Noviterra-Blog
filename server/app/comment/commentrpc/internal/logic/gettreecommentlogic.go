package logic

import (
	"context"

	"Noviterra/server/app/comment/commentrpc/internal/svc"
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/common"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTreeCommentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetTreeCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTreeCommentLogic {
	return &GetTreeCommentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 得到某个评论的全部子评论
func (l *GetTreeCommentLogic) GetTreeComment(in *commentrpc.GetTreeCommentRequest) (*commentrpc.GetTreeCommentResponse, error) {
	// todo: add your logic here and delete this line
	resp := new(commentrpc.GetTreeCommentResponse)

	// 参数校验
	articleValidate := validate.NewArticleValidate(validate.NewIdentityValidate())
	commentID, err := articleValidate.ValidateSnowID(in.CommentID)
	if err != nil {
		l.Errorw("校验评论ID参数失败",
			logx.Field("comment-id", in.CommentID),
			logx.Field("error", err),
		)
		return l.svcCtx.CommentResponse.FailGetTreeResponseWithErr(resp, err)
	}

	var treeCommentList []model.CommentNode
	// 读取缓存
	treeCommentList, cacheOK, err := l.svcCtx.CommentCache.GetTreeComment(l.ctx, commentID)
	if err != nil {
		l.Errorw("缓存操作失败：查询评论树缓存失败",
			logx.Field("comment-id", commentID),
			logx.Field("error", err),
		)
		return l.svcCtx.CommentResponse.FailGetTreeResponse(resp, "系统繁忙，评论加载失败！",
			errcode.InternalError, errcode.GetTreeCommentCacheFail)
	}
	if !cacheOK { // 缓存未命中
		l.Infow("评论树缓存未命中，查询数据库",
			logx.Field("comment-id", commentID),
		)
		// 查库
		treeCommentList, err = l.svcCtx.CommentRepository.OpenComment(l.ctx, commentID)
		if err != nil {
			l.Errorw("数据库操作失败：查询评论树失败",
				logx.Field("comment-id", commentID),
				logx.Field("error", err),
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
		l.Errorw("缓存操作失败：写入评论树缓存失败",
			logx.Field("comment-id", commentID),
			logx.Field("comment-count", len(treeCommentList)),
			logx.Field("error", err),
		)
	}

	// 提取出用户列表
	speakerIDs := common.NewDataDeduplication().GetUserIDListsFromTreeComment(treeCommentList)

	// 查库 得到用户信息表
	treeCommentSpeakerInfo, err := l.svcCtx.UserRepository.GetUserInfoInComment(l.ctx, speakerIDs)
	if err != nil {
		l.Errorw("数据库操作失败：查询评论树用户信息失败",
			logx.Field("comment-id", commentID),
			logx.Field("speaker-count", len(speakerIDs)),
			logx.Field("error", err),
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

	l.Infow("查询评论树成功",
		logx.Field("comment-id", commentID),
		logx.Field("comment-count", len(treeCommentList)),
		logx.Field("speaker-count", len(treeCommentSpeakerInfo)),
	)
	return l.svcCtx.CommentResponse.SuccessGetTreeResponse(
		resp,
		treeCommentList,
		treeCommentSpeakerInfo,
		loginStatus && id != "",
	)
}
