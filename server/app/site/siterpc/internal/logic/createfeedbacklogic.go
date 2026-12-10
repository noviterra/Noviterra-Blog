package logic

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"Noviterra/server/app/model"
	"Noviterra/server/app/site/siterpc/internal/svc"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type createFeedbackRepository interface {
	CreateFeedback(ctx context.Context, feedback *model.SiteFeedback) error
}

type CreateFeedbackLogic struct {
	logx.Logger
	ctx     context.Context
	ctxdata siteContextProvider
	repo    createFeedbackRepository
}

func NewCreateFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateFeedbackLogic {
	return &CreateFeedbackLogic{
		Logger:  logx.WithContext(ctx),
		ctx:     ctx,
		ctxdata: svcCtx.CtxData,
		repo:    svcCtx.SiteRepository,
	}
}

func (l *CreateFeedbackLogic) CreateFeedback(
	in *siterpc.CreateFeedbackRequest,
) (*siterpc.CreateFeedbackResponse, error) {
	out := &siterpc.CreateFeedbackResponse{}
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		out.Resp = siteFailure("请先登录账号", errcode.Unauthorized, errcode.SiteFeedbackInvalid)
		return out, nil
	}
	comment := strings.TrimSpace(in.GetComment())
	if comment == "" || utf8.RuneCountInString(comment) > 280 || in.GetParentID() < 0 {
		out.Resp = siteFailure(
			"评论须为 1–280 字，父评论 ID 须为非负数",
			errcode.InvalidParam,
			errcode.SiteFeedbackInvalid,
		)
		return out, nil
	}
	row := &model.SiteFeedback{
		AuthorID: userID,
		ParentID: in.GetParentID(),
		Comment:  comment,
	}
	if err := l.repo.CreateFeedback(l.ctx, row); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			out.Resp = siteFailure(
				"回复的评论不存在或尚未通过审核",
				errcode.NotFound,
				errcode.SiteFeedbackNotFound,
			)
			return out, nil
		}
		l.Errorw("保存用户评价失败",
			logx.Field("user-id", userID),
			logx.Field("parent-id", row.ParentID),
			logx.Field("error", err),
		)
		out.Resp = siteFailure("评价提交失败", errcode.InternalError, errcode.SiteFeedbackCreateFail)
		return out, nil
	}
	l.Infow("提交用户评价成功",
		logx.Field("feedback-id", row.ID),
		logx.Field("parent-id", row.ParentID),
		logx.Field("root-id", row.RootID),
	)
	out.Feedback = feedbackDTO(*row)
	out.Resp = siteSuccess(l.Logger, "评价已提交，等待审核")
	return out, nil
}
