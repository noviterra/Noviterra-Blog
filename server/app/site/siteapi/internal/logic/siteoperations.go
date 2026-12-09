package logic

import (
	"context"
	"strings"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type siteOperationsClient interface {
	SubscribeNoviterra(context.Context, *siterpc.SubscriptionRequest, ...grpc.CallOption) (*siterpc.SubscriptionResponse, error)
	UnsubscribeNoviterra(context.Context, *siterpc.SubscriptionRequest, ...grpc.CallOption) (*siterpc.SubscriptionResponse, error)
	CreateFeedback(context.Context, *siterpc.CreateFeedbackRequest, ...grpc.CallOption) (*siterpc.CreateFeedbackResponse, error)
	ListFeedback(context.Context, *siterpc.ListFeedbackRequest, ...grpc.CallOption) (*siterpc.ListFeedbackResponse, error)
	ApproveFeedback(context.Context, *siterpc.FeedbackIDRequest, ...grpc.CallOption) (*siterpc.Response, error)
	DeleteFeedback(context.Context, *siterpc.FeedbackIDRequest, ...grpc.CallOption) (*siterpc.Response, error)
}

type siteOperations struct {
	logx.Logger
	ctx     context.Context
	client  siteOperationsClient
	ctxdata interface{ GetUserIDFromContext(context.Context) string }
	token   interface {
		GetServiceTokenInConf() string
		GetSkipTokenInConf() string
	}
}

func newSiteOperations(ctx context.Context, svcCtx *svc.ServiceContext) siteOperations {
	return siteOperations{
		Logger:  logx.WithContext(ctx),
		ctx:     ctx,
		client:  svcCtx.SiteModel,
		ctxdata: svcCtx.CtaData,
		token:   svcCtx.ServiceTokenInterceptor,
	}
}

func (l siteOperations) rpcContext(protected bool) context.Context {
	ctx := metadata.AppendToOutgoingContext(l.ctx, "service-token", l.token.GetServiceTokenInConf())
	if protected {
		return metadata.AppendToOutgoingContext(ctx, "user-id", l.ctxdata.GetUserIDFromContext(l.ctx))
	}
	return metadata.AppendToOutgoingContext(ctx, "skip-token", l.token.GetSkipTokenInConf())
}

func siteFailure(msg string, status, code int) types.Response {
	return types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}
}

func (l siteOperations) mapResponse(rep *siterpc.Response, err error, code int) types.Response {
	if err != nil || rep.GetStatus() == 0 {
		l.Errorw("站点 RPC 调用失败或响应不完整",
			logx.Field("code", code),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return siteFailure("站点服务暂不可用", errcode.InternalError, code)
	}
	return siteFailure(rep.Message, int(rep.Status), int(rep.Code))
}

func (l siteOperations) setSubscription(req *types.SubscribeNoviterraRequest, subscribe bool) *types.SubscriptionResponse {
	out := &types.SubscriptionResponse{}
	if Validate.Struct(req) != nil {
		out.Resp = siteFailure("邮箱格式无效", errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
		return out
	}
	action := l.client.UnsubscribeNoviterra
	if subscribe {
		action = l.client.SubscribeNoviterra
	}
	rep, err := action(
		l.rpcContext(true),
		&siterpc.SubscriptionRequest{Email: req.Email},
	)
	out.Resp = l.mapResponse(rep.GetResp(), err, errcode.SiteSubscriptionFail)
	out.Subscribed = rep.GetSubscribed()
	out.Changed = rep.GetChanged()
	out.PrivacyNotice = rep.GetPrivacyNotice()
	return out
}

func mapFeedback(row *siterpc.Feedback) types.Feedback {
	return types.Feedback{
		ID:        row.GetID(),
		ParentID:  row.GetParentID(),
		RootID:    row.GetRootID(),
		Comment:   row.GetComment(),
		Status:    int(row.GetStatus()),
		CreatedAt: row.GetCreatedAt(),
	}
}

func (l siteOperations) createFeedback(req *types.CreateFeedbackRequest) *types.CreateFeedbackResponse {
	out := &types.CreateFeedbackResponse{}
	req.Comment = strings.TrimSpace(req.Comment)
	if Validate.Struct(req) != nil {
		out.Resp = siteFailure("评论须为 1–280 字，父评论 ID 须为非负数", errcode.InvalidParam, errcode.SiteFeedbackInvalid)
		return out
	}
	rep, err := l.client.CreateFeedback(
		l.rpcContext(true),
		&siterpc.CreateFeedbackRequest{
			Comment:  req.Comment,
			ParentID: req.ParentID,
		},
	)
	out.Resp = l.mapResponse(rep.GetResp(), err, errcode.SiteFeedbackCreateFail)
	out.Feedback = mapFeedback(rep.GetFeedback())
	return out
}

func (l siteOperations) listFeedback(req *types.ListFeedbackRequest, pending bool) *types.ListFeedbackResponse {
	out := &types.ListFeedbackResponse{
		Feedbacks: make([]types.Feedback, 0),
	}
	if Validate.Struct(req) != nil {
		out.Resp = siteFailure("分页参数无效", errcode.InvalidParam, errcode.SiteFeedbackInvalid)
		return out
	}
	rep, err := l.client.ListFeedback(
		l.rpcContext(pending),
		&siterpc.ListFeedbackRequest{
			Page:     int32(req.Page),
			PageSize: int32(req.PageSize),
			Pending:  pending,
			RootID:   req.RootID,
		},
	)
	out.Resp = l.mapResponse(rep.GetResp(), err, errcode.SiteFeedbackListFail)
	if out.Resp.Code != errcode.Success {
		return out
	}
	for _, row := range rep.GetFeedbacks() {
		out.Feedbacks = append(out.Feedbacks, mapFeedback(row))
	}
	out.TotalCount = rep.GetTotalCount()
	return out
}

func (l siteOperations) moderate(req *types.FeedbackIDRequest, approve bool) *types.Response {
	if Validate.Struct(req) != nil {
		out := siteFailure("评价 ID 无效", errcode.InvalidParam, errcode.SiteFeedbackInvalid)
		return &out
	}
	action := l.client.DeleteFeedback
	if approve {
		action = l.client.ApproveFeedback
	}
	rep, err := action(
		l.rpcContext(true),
		&siterpc.FeedbackIDRequest{ID: req.ID},
	)
	out := l.mapResponse(rep, err, errcode.SiteFeedbackModerationFail)
	return &out
}
