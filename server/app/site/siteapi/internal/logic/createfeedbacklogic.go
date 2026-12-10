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
)

type createFeedbackClient interface {
	CreateFeedback(
		context.Context,
		*siterpc.CreateFeedbackRequest,
		...grpc.CallOption,
	) (*siterpc.CreateFeedbackResponse, error)
}

type CreateFeedbackLogic struct {
	logx.Logger
	ctx     context.Context
	client  createFeedbackClient
	ctxdata siteContextProvider
	token   siteTokenProvider
}

func NewCreateFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateFeedbackLogic {
	return &CreateFeedbackLogic{
		Logger:  logx.WithContext(ctx),
		ctx:     ctx,
		client:  svcCtx.SiteModel,
		ctxdata: svcCtx.CtaData,
		token:   svcCtx.ServiceTokenInterceptor,
	}
}

func (l *CreateFeedbackLogic) CreateFeedback(
	req *types.CreateFeedbackRequest,
) (*types.CreateFeedbackResponse, error) {
	out := &types.CreateFeedbackResponse{}
	req.Comment = strings.TrimSpace(req.Comment)
	if Validate.Struct(req) != nil {
		out.Resp = siteFailure(
			"评论须为 1–280 字，父评论 ID 须为非负数",
			errcode.InvalidParam,
			errcode.SiteFeedbackInvalid,
		)
		return out, nil
	}
	rep, err := l.client.CreateFeedback(
		siteRPCContext(l.ctx, l.ctxdata, l.token, true),
		&siterpc.CreateFeedbackRequest{
			Comment:  req.Comment,
			ParentID: req.ParentID,
		},
	)
	out.Resp = mapSiteResponse(l.Logger, rep.GetResp(), err, errcode.SiteFeedbackCreateFail)
	out.Feedback = feedbackDTO(rep.GetFeedback())
	return out, nil
}
