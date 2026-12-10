package logic

import (
	"context"

	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
)

type listFeedbackClient interface {
	ListFeedback(
		context.Context,
		*siterpc.ListFeedbackRequest,
		...grpc.CallOption,
	) (*siterpc.ListFeedbackResponse, error)
}

type ListFeedbackLogic struct {
	logx.Logger
	ctx     context.Context
	client  listFeedbackClient
	ctxdata siteContextProvider
	token   siteTokenProvider
}

func NewListFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListFeedbackLogic {
	return &ListFeedbackLogic{
		Logger:  logx.WithContext(ctx),
		ctx:     ctx,
		client:  svcCtx.SiteModel,
		ctxdata: svcCtx.CtaData,
		token:   svcCtx.ServiceTokenInterceptor,
	}
}

func (l *ListFeedbackLogic) ListFeedback(
	req *types.ListFeedbackRequest,
) (*types.ListFeedbackResponse, error) {
	out := &types.ListFeedbackResponse{Feedbacks: make([]types.Feedback, 0)}
	if Validate.Struct(req) != nil {
		out.Resp = siteFailure("分页参数无效", errcode.InvalidParam, errcode.SiteFeedbackInvalid)
		return out, nil
	}
	rep, err := l.client.ListFeedback(
		siteRPCContext(l.ctx, l.ctxdata, l.token, false),
		&siterpc.ListFeedbackRequest{
			Page:     int32(req.Page),
			PageSize: int32(req.PageSize),
			RootID:   req.RootID,
		},
	)
	out.Resp = mapSiteResponse(l.Logger, rep.GetResp(), err, errcode.SiteFeedbackListFail)
	if out.Resp.Code != errcode.Success {
		return out, nil
	}
	for _, row := range rep.GetFeedbacks() {
		out.Feedbacks = append(out.Feedbacks, feedbackDTO(row))
	}
	out.TotalCount = rep.GetTotalCount()
	return out, nil
}
