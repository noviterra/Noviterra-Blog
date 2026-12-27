// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"Noviterra/server/app/comment/commentapi/internal/svc"
	"Noviterra/server/app/comment/commentapi/internal/types"
	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
)

type GetTreeCommentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 展开某个评论
func NewGetTreeCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTreeCommentLogic {
	return &GetTreeCommentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTreeCommentLogic) GetTreeComment(req *types.GetTreeCommentRequest) (resp *types.GetTreeCommentResponse, err error) {
	// todo: add your logic here and delete this line
	resp = new(types.GetTreeCommentResponse)

	if err := Validate.Struct(*req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			l.Errorw("获取评论树：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return l.failGetTreeCommentResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		l.Errorw("获取评论树：参数校验失败",
			logx.Field("error", err),
		)
		return l.failGetTreeCommentResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}

	var ctx context.Context
	// 获取用户登录状态
	id := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	loginStatus := l.svcCtx.CtxData.GetUserLoginStatus(l.ctx)
	if id == "" || !loginStatus {
		ctx = metadata.AppendToOutgoingContext(l.ctx,
			"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
			"skip-token", l.svcCtx.ServiceTokenInterceptor.GetSkipTokenInConf(),
		)
	} else {
		ctx = metadata.AppendToOutgoingContext(l.ctx,
			"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
			"user-id", id,
		)
	}

	rep, err := l.svcCtx.CommentModel.GetTreeComment(ctx, &commentrpc.GetTreeCommentRequest{
		CommentID: req.CommentID,
	})
	if err != nil {
		l.Errorw("获取评论树：RPC 调用失败",
			logx.Field("rpc", "GetTreeComment"),
			logx.Field("comment-id", req.CommentID),
			logx.Field("authenticated", id != "" && loginStatus),
			logx.Field("error", err),
		)
		return l.failGetTreeCommentResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.Resp.Code != 0 {
		l.Errorw("获取评论树：RPC 返回业务失败",
			logx.Field("rpc", "GetTreeComment"),
			logx.Field("comment-id", req.CommentID),
			logx.Field("authenticated", id != "" && loginStatus),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
		)
		return l.failGetTreeCommentResponse(resp, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
	}

	l.Infow("获取评论树成功",
		logx.Field("comment-id", req.CommentID),
		logx.Field("authenticated", id != "" && loginStatus),
	)
	return l.successGetTreeCommentResponse(resp, rep)
}

func (l *GetTreeCommentLogic) failGetTreeCommentResponse(resp *types.GetTreeCommentResponse,
	msg string, status, code int) (*types.GetTreeCommentResponse, error) {
	if resp == nil {
		resp = new(types.GetTreeCommentResponse)
	}
	resp.Comments = nil
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

func (l *GetTreeCommentLogic) failGetTreeCommentResponseWithErr(resp *types.GetTreeCommentResponse,
	err error, status, code int) (*types.GetTreeCommentResponse, error) {
	if resp == nil {
		resp = new(types.GetTreeCommentResponse)
	}
	resp.Comments = nil
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: "服务失败：" + err.Error(),
	}

	return resp, nil
}

func (l *GetTreeCommentLogic) successGetTreeCommentResponse(resp *types.GetTreeCommentResponse,
	rep *commentrpc.GetTreeCommentResponse) (*types.GetTreeCommentResponse, error) {
	if resp == nil {
		resp = new(types.GetTreeCommentResponse)
	}
	if len(rep.Comments) == 0 {
		resp.Comments = []types.TreeCommentInfo{}
	} else {
		for _, comment := range rep.Comments {
			resp.Comments = append(resp.Comments, types.TreeCommentInfo{
				CommentID:     comment.CommentID,
				ParentID:      comment.ParentID,
				SpeakerID:     comment.GetSpeakerID(),
				SpeakerName:   comment.SpeakerName,
				SpeakerAvatar: comment.SpeakerAvatar,
				Content:       comment.Content,
				SpeakTime:     comment.SpeakTime,
			})
		}
	}
	resp.Resp = types.Response{
		Status:  int(rep.Resp.Status),
		Code:    int(rep.Resp.Code),
		Message: rep.Resp.Message,
	}

	return resp, nil
}
