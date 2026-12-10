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
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type getCommentAdminListClient interface {
	GetCommentAdminList(
		context.Context,
		*commentrpc.GetCommentAdminListRequest,
		...grpc.CallOption,
	) (*commentrpc.GetCommentAdminListResponse, error)
}

type getCommentAdminListCtxData interface {
	GetUserIDFromContext(ctx context.Context) string
}

type getCommentAdminListToken interface {
	GetServiceTokenInConf() string
}

type GetCommentAdminListLogic struct {
	logx.Logger
	ctx     context.Context
	client  getCommentAdminListClient
	ctxdata getCommentAdminListCtxData
	token   getCommentAdminListToken
}

// 后台读取全部评论
func NewGetCommentAdminListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCommentAdminListLogic {
	return &GetCommentAdminListLogic{
		Logger:  logx.WithContext(ctx),
		ctx:     ctx,
		client:  svcCtx.CommentModel,
		ctxdata: svcCtx.CtxData,
		token:   svcCtx.ServiceTokenInterceptor,
	}
}

func (l *GetCommentAdminListLogic) GetCommentAdminList(req *types.GetCommentAdminListRequest) (resp *types.GetCommentAdminListResponse, err error) {
	out := &types.GetCommentAdminListResponse{
		Comments: make([]types.CommentAdminInfo, 0),
	}
	if err := Validate.Struct(*req); err != nil {
		message := "分页参数无效"
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			message = TypeName[errs[0].Field()] + "格式错误！"
		}
		out.Resp = types.Response{
			Status:  errcode.InvalidParam,
			Code:    errcode.GetCommentAdminListFail,
			Message: message,
		}
		return out, nil
	}
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		out.Resp = types.Response{
			Status:  errcode.Unauthorized,
			Code:    errcode.GetCommentAdminListFail,
			Message: "请先登录账号",
		}
		return out, nil
	}
	ctx := metadata.AppendToOutgoingContext(
		l.ctx,
		"service-token", l.token.GetServiceTokenInConf(),
		"user-id", userID,
	)
	rep, err := l.client.GetCommentAdminList(ctx, &commentrpc.GetCommentAdminListRequest{
		Page:     int32(req.Page),
		PageSize: int32(req.PageSize),
	})
	if err != nil {
		l.Errorw("后台读取评论列表：RPC 调用失败",
			logx.Field("rpc", "GetCommentAdminList"),
			logx.Field("page", req.Page),
			logx.Field("page-size", req.PageSize),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		out.Resp = types.Response{
			Status:  errcode.InternalError,
			Code:    errcode.GetCommentAdminListFail,
			Message: "评论列表加载失败",
		}
		return out, nil
	}
	out.Resp = mapCommentRPCResponse(rep.GetResp())
	if out.Resp.Code != errcode.Success {
		l.Errorw("后台读取评论列表：RPC 返回业务失败",
			logx.Field("code", out.Resp.Code),
			logx.Field("status", out.Resp.Status),
		)
		return out, nil
	}
	out.TotalCount = rep.GetTotalCount()
	out.Comments = make([]types.CommentAdminInfo, 0, len(rep.GetComments()))
	for _, row := range rep.GetComments() {
		out.Comments = append(out.Comments, types.CommentAdminInfo{
			CommentID: row.GetCommentID(),
			Address:   row.GetAddress(),
			ParentID:  row.GetParentID(),
			RootID:    row.GetRootID(),
			SpeakerID: row.GetSpeakerID(),
			Content:   row.GetContent(),
			Status:    int(row.GetStatus()),
			CreatedAt: row.GetCreatedAt(),
		})
	}
	l.Infow("后台读取评论列表成功",
		logx.Field("page", req.Page),
		logx.Field("page-size", req.PageSize),
		logx.Field("total", out.TotalCount),
	)
	return out, nil
}

func mapCommentRPCResponse(rep *commentrpc.Response) types.Response {
	if rep == nil {
		return types.Response{
			Status:  errcode.InternalError,
			Code:    errcode.Failed,
			Message: "评论服务响应为空",
		}
	}
	return types.Response{
		Status:  int(rep.GetStatus()),
		Code:    int(rep.GetCode()),
		Message: rep.GetMessage(),
	}
}
