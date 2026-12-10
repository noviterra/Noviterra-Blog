package logic

import (
	"context"

	"Noviterra/server/app/model"
	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type listFeedbackRepository interface {
	ListFeedback(
		ctx context.Context,
		status int,
		rootID int64,
		page, pageSize int,
	) ([]model.SiteFeedback, int64, error)
}

type ListFeedbackLogic struct {
	logx.Logger
	ctx      context.Context
	repo     listFeedbackRepository
	ctxdata  siteContextProvider
	identity siteRoleProvider
}

func NewListFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListFeedbackLogic {
	return &ListFeedbackLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		repo:     svcCtx.SiteRepository,
		ctxdata:  svcCtx.CtxData,
		identity: svcCtx.IdentityRepository,
	}
}

func (l *ListFeedbackLogic) ListFeedback(
	in *siterpc.ListFeedbackRequest,
) (*siterpc.ListFeedbackResponse, error) {
	out := &siterpc.ListFeedbackResponse{}
	status := model.FeedbackApproved
	if in.GetPending() {
		if denied := requireSiteModerator(
			l.Logger,
			l.ctx,
			l.ctxdata,
			l.identity,
			errcode.SiteFeedbackModerationFail,
		); denied != nil {
			out.Resp = denied
			return out, nil
		}
		status = model.FeedbackPending
	}
	page, size := in.GetPage(), in.GetPageSize()
	if page < 1 || page > 1000000 || size < 1 || size > 100 || in.GetRootID() < 0 {
		out.Resp = siteFailure("分页参数无效", errcode.InvalidParam, errcode.SiteFeedbackInvalid)
		return out, nil
	}
	rows, total, err := l.repo.ListFeedback(
		l.ctx,
		status,
		in.GetRootID(),
		int(page),
		int(size),
	)
	if err != nil {
		l.Errorw("读取评价列表失败",
			logx.Field("status", status),
			logx.Field("root-id", in.GetRootID()),
			logx.Field("error", err),
		)
		out.Resp = siteFailure("评价列表查询失败", errcode.InternalError, errcode.SiteFeedbackListFail)
		return out, nil
	}
	out.Feedbacks = make([]*siterpc.Feedback, 0, len(rows))
	for _, row := range rows {
		out.Feedbacks = append(out.Feedbacks, feedbackDTO(row))
	}
	out.TotalCount = total
	out.Resp = siteSuccess(l.Logger, "评价列表加载成功")
	return out, nil
}
