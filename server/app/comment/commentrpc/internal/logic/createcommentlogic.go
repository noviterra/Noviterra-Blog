package logic

import (
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/comment/commentrpc/internal/svc"
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/app/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	createCommentCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}

	createCommentValidate interface {
		ValidateComment(in validate.InputComment) (validate.OutputComment, error)
	}

	createCommentResponse interface {
		SuccessCommentResponse(resp *commentrpc.CommentResponse,
			commentID int64) (*commentrpc.CommentResponse, error)
		FailCommentResponse(resp *commentrpc.CommentResponse,
			msg string, status int32, code int64) (*commentrpc.CommentResponse, error)
		FailCommentResponseWithErr(resp *commentrpc.CommentResponse,
			err error) (*commentrpc.CommentResponse, error)
	}

	createCommentRepository interface {
		InsertComment(ctx context.Context, comment *model.ArticleComment) (int64, error)
	}

	createCommentSnowFlake interface {
		GenerateSnowFlakeID() int64
	}

	createCommentCache interface {
		DelTreeComment(ctx context.Context,
			rootID int64) error
		DelTopComment(ctx context.Context,
			address int64) error
	}
)

type CreateCommentLogic struct {
	ctx               context.Context
	commentResponse   createCommentResponse
	commentValidate   createCommentValidate
	ctxdata           createCommentCtxData
	commentRepository createCommentRepository
	snowflake         createCommentSnowFlake
	commentCache      createCommentCache
	logx.Logger
}

func NewCreateCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCommentLogic {
	return &CreateCommentLogic{
		ctx:               ctx,
		ctxdata:           svcCtx.CtxData,
		commentResponse:   svcCtx.CommentResponse,
		commentValidate:   svcCtx.CommentValidate,
		commentRepository: svcCtx.CommentRepository,
		snowflake:         svcCtx.Snowfake,
		commentCache:      svcCtx.CommentCache,
		Logger:            logx.WithContext(ctx),
	}
}

// 发表评论
func (l *CreateCommentLogic) CreateComment(in *commentrpc.CommentRequest) (*commentrpc.CommentResponse, error) {
	// todo: add your logic here and delete this line
	resp := new(commentrpc.CommentResponse)
	// 身份校验
	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("上下文获取操作用户ID失败")
		return l.commentResponse.FailCommentResponse(resp, "信息校验失败！",
			errcode.Unauthorized, errcode.CommentUserInfoInvalid)
	}

	// 参数校验
	commentReq, err := l.commentValidate.ValidateComment(validate.InputComment{
		Address:   in.Address,
		ParentID:  in.ParentID,
		SpeakerID: in.SpeakerID,
		Content:   in.Content,
	})
	if err != nil {
		l.Errorw("校验发表评论参数失败",
			logx.Field("user-info", id),
			logx.Field("address", in.Address),
			logx.Field("parent-id", in.ParentID),
			logx.Field("speaker-id", in.SpeakerID),
			logx.Field("error", err),
		)
		return l.commentResponse.FailCommentResponseWithErr(resp, err)
	}

	// 生成雪花ID作为评论的唯一ID
	commentID := l.snowflake.GenerateSnowFlakeID()

	// 入库
	rootID, err := l.commentRepository.InsertComment(l.ctx, &model.ArticleComment{
		CommentID: commentID,
		ParentID:  commentReq.ParentID,
		SpeakerID: commentReq.SpeakerID,
		Content:   commentReq.Content,
		Address:   commentReq.Address,
	})
	if err != nil {
		l.Errorw("数据库操作失败：发表评论失败",
			logx.Field("user-info", id),
			logx.Field("comment-id", commentID),
			logx.Field("address", commentReq.Address),
			logx.Field("speaker-id", commentReq.SpeakerID),
			logx.Field("error", err),
		)
		return l.commentResponse.FailCommentResponse(resp, "系统繁忙，评论失败！",
			errcode.InternalError, errcode.CreateCommentFail)
	}

	// 评论发布后删除缓存：顶层列表的回复计数与评论树都需要失效
	err = l.commentCache.DelTopComment(l.ctx, commentReq.Address)
	if err == nil && commentReq.ParentID != 0 {
		err = l.commentCache.DelTreeComment(l.ctx, rootID)
	}
	if err != nil {
		l.Errorw("缓存操作失败：删除评论缓存失败",
			logx.Field("user-info", id),
			logx.Field("comment-id", commentID),
			logx.Field("root-id", rootID),
			logx.Field("address", commentReq.Address),
			logx.Field("error", err),
		)
	}

	l.Infow("用户发表评论成功",
		logx.Field("user-info", id),
		logx.Field("comment-id", commentID),
		logx.Field("address", commentReq.Address),
	)
	return l.commentResponse.SuccessCommentResponse(resp, commentID)
}
