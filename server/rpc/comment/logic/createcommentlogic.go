package logic

import (
	"context"

	"Noviterra/server/domain/model"
	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/comment/svc"
	"Noviterra/server/rpc/comment/types/commentrpc"

	"go.uber.org/zap"
)

type CreateCommentLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCommentLogic {
	return &CreateCommentLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 发表评论
func (l *CreateCommentLogic) CreateComment(in *commentrpc.CommentRequest) (*commentrpc.CommentResponse, error) {

	resp := new(commentrpc.CommentResponse)
	// 身份校验
	id := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Error("上下文获取操作用户ID失败")
		return l.svcCtx.CommentResponse.FailCommentResponse(resp, "信息校验失败！",
			errcode.Unauthorized, errcode.CommentUserInfoInvalid)
	}

	// 参数校验
	identityValidate := validate.NewIdentityValidate()
	commentValidate := validate.NewCommentValidate(identityValidate, validate.NewArticleValidate(identityValidate))
	commentReq, err := commentValidate.ValidateComment(validate.InputComment{
		Address:   in.Address,
		ParentID:  in.ParentID,
		SpeakerID: in.SpeakerID,
		Content:   in.Content,
	})
	if err != nil {
		l.Error("校验发表评论参数失败",
			zap.Any("user-info", id),
			zap.Any("address", in.Address),
			zap.Any("parent-id", in.ParentID),
			zap.Any("speaker-id", in.SpeakerID),
			zap.Any("error", err),
		)
		return l.svcCtx.CommentResponse.FailCommentResponseWithErr(resp, err)
	}

	// 生成雪花ID作为评论的唯一ID
	commentID := l.svcCtx.Snowflake.GenerateSnowFlakeID()

	// 入库
	rootID, err := l.svcCtx.CommentRepository.InsertComment(l.ctx, &model.ArticleComment{
		CommentID: commentID,
		ParentID:  commentReq.ParentID,
		SpeakerID: commentReq.SpeakerID,
		Content:   commentReq.Content,
		Address:   commentReq.Address,
	})
	if err != nil {
		l.Error("数据库操作失败：发表评论失败",
			zap.Any("user-info", id),
			zap.Any("comment-id", commentID),
			zap.Any("address", commentReq.Address),
			zap.Any("speaker-id", commentReq.SpeakerID),
			zap.Any("error", err),
		)
		return l.svcCtx.CommentResponse.FailCommentResponse(resp, "系统繁忙，评论失败！",
			errcode.InternalError, errcode.CreateCommentFail)
	}

	// 评论发布后删除缓存：顶层列表的回复计数与评论树都需要失效
	err = l.svcCtx.CommentCache.DelTopComment(l.ctx, commentReq.Address)
	if err == nil && commentReq.ParentID != 0 {
		err = l.svcCtx.CommentCache.DelTreeComment(l.ctx, rootID)
	}
	if err != nil {
		l.Error("缓存操作失败：删除评论缓存失败",
			zap.Any("user-info", id),
			zap.Any("comment-id", commentID),
			zap.Any("root-id", rootID),
			zap.Any("address", commentReq.Address),
			zap.Any("error", err),
		)
	}

	l.Info("用户发表评论成功",
		zap.Any("user-info", id),
		zap.Any("comment-id", commentID),
		zap.Any("address", commentReq.Address),
	)
	return l.svcCtx.CommentResponse.SuccessCommentResponse(resp, commentID)
}
