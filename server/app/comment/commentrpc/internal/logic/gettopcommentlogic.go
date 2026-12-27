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

type GetTopCommentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetTopCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTopCommentLogic {
	return &GetTopCommentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 得到某个位置的全部顶层评论
func (l *GetTopCommentLogic) GetTopComment(in *commentrpc.GetTopCommentRequest) (*commentrpc.GetTopCommentResponse, error) {
	// todo: add your logic here and delete this line
	resp := new(commentrpc.GetTopCommentResponse)
	// 参数校验
	identityValidate := validate.NewIdentityValidate()
	commentValidate := validate.NewCommentValidate(identityValidate, validate.NewArticleValidate(identityValidate))
	address, err := commentValidate.ValidateCommentAddress(in.Address)
	if err != nil {
		l.Errorw("校验评论地址参数失败",
			logx.Field("address", in.Address),
			logx.Field("error", err),
		)
		return l.svcCtx.CommentResponse.FailGetTopCommentResponseWithErr(resp, err)
	}

	var topCommentList []model.TopCommentNode
	// 读缓存
	topCommentList, cacheOK, err := l.svcCtx.CommentCache.GetTopComment(l.ctx, address)
	if err != nil {
		l.Errorw("缓存操作失败：查询顶层评论缓存失败",
			logx.Field("address", address),
			logx.Field("error", err),
		)
		return l.svcCtx.CommentResponse.FailGetTopCommentResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetTopCommentCacheFail)
	}
	if !cacheOK { // 缓存未命中
		l.Infow("顶层评论缓存未命中，查询数据库",
			logx.Field("address", address),
		)
		// 查库
		topCommentList, err = l.svcCtx.CommentRepository.FirstLoadTopComment(l.ctx, address)
		if err != nil {
			l.Errorw("数据库操作失败：查询顶层评论失败",
				logx.Field("address", address),
				logx.Field("error", err),
			)
			return l.svcCtx.CommentResponse.FailGetTopCommentResponse(resp, "系统繁忙，请稍后再试！",
				errcode.InternalError, errcode.GetTopCommentFail)
		}
	}
	if len(topCommentList) == 0 {
		return l.svcCtx.CommentResponse.SuccessGetTopCommentResponseDataNil(resp)
	}
	// 缓存回写
	err = l.svcCtx.CommentCache.SetTopComment(l.ctx, address, topCommentList)
	if err != nil {
		l.Errorw("缓存操作失败：写入顶层评论缓存失败",
			logx.Field("address", address),
			logx.Field("comment-count", len(topCommentList)),
			logx.Field("error", err),
		)
	}

	// 去重得到用户ID列表
	speakerIDs := common.NewDataDeduplication().GetUserIDListsFromTopComment(topCommentList)

	// 查询用户表 得到speaker info
	topCommentSpeakerInfo, err := l.svcCtx.UserRepository.GetUserInfoInComment(l.ctx, speakerIDs)
	if err != nil {
		l.Errorw("数据库操作失败：查询顶层评论用户信息失败",
			logx.Field("address", address),
			logx.Field("speaker-count", len(speakerIDs)),
			logx.Field("error", err),
		)
		return l.svcCtx.CommentResponse.FailGetTopCommentResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetTopCommentUserInfoFail)
	}
	if len(topCommentSpeakerInfo) == 0 {
		return l.svcCtx.CommentResponse.SuccessGetTopCommentResponseDataNil(resp)
	}

	// 登录状态校验
	loginStatus := l.svcCtx.CtxData.GetUserLoginStatus(l.ctx)
	id := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)

	l.Infow("查询顶层评论成功",
		logx.Field("address", address),
		logx.Field("comment-count", len(topCommentList)),
		logx.Field("speaker-count", len(topCommentSpeakerInfo)),
	)
	return l.svcCtx.CommentResponse.SuccessGetTopCommentResponse(
		resp,
		topCommentList,
		topCommentSpeakerInfo,
		loginStatus && id != "",
	)
}
