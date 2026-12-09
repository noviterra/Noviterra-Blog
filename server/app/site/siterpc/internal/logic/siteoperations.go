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

const subscriptionPrivacyNotice = "仅保存账号已验证的邮箱和订阅时间，用于站点更新通知；不会公开邮箱，退订后删除订阅记录。"

type siteOperationsRepository interface {
	SetSubscription(ctx context.Context, email string, subscribed bool) (bool, error)
	CreateFeedback(ctx context.Context, feedback *model.SiteFeedback) error
	ListFeedback(ctx context.Context, status int, rootID int64, page, pageSize int) ([]model.SiteFeedback, int64, error)
	ApproveFeedback(ctx context.Context, id int64) (bool, error)
	DeleteFeedback(ctx context.Context, id int64) (bool, error)
}

type siteOperationsIdentity interface {
	GetUserEmailByID(ctx context.Context, id string) (string, error)
	GetUserRole(ctx context.Context, id string) (int, error)
}

type siteOperationsResponse interface {
	SuccessResponse(resp *siterpc.Response, msg string) (*siterpc.Response, error)
	FailResponse(resp *siterpc.Response, msg string, status int32, code int64) (*siterpc.Response, error)
}

type siteOperations struct {
	logx.Logger
	ctx      context.Context
	repo     siteOperationsRepository
	identity siteOperationsIdentity
	response siteOperationsResponse
	ctxdata  interface{ GetUserIDFromContext(context.Context) string }
}

func newSiteOperations(ctx context.Context, svcCtx *svc.ServiceContext) siteOperations {
	return siteOperations{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		repo:     svcCtx.SiteRepository,
		identity: svcCtx.IdentityRepository,
		response: svcCtx.SiteResponse,
		ctxdata:  svcCtx.CtxData,
	}
}

func (l siteOperations) success(msg string) *siterpc.Response {
	resp, _ := l.response.SuccessResponse(nil, msg)
	return resp
}

func (l siteOperations) failure(msg string, status int32, code int64) *siterpc.Response {
	resp, _ := l.response.FailResponse(nil, msg, status, code)
	return resp
}

func (l siteOperations) setSubscription(
	in *siterpc.SubscriptionRequest,
	subscribed bool,
) *siterpc.SubscriptionResponse {
	out := &siterpc.SubscriptionResponse{PrivacyNotice: subscriptionPrivacyNotice}
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		out.Resp = l.failure("请先登录账号", errcode.Unauthorized, errcode.SiteSubscriptionInvalid)
		return out
	}
	email, err := l.identity.GetUserEmailByID(l.ctx, userID)
	if err != nil {
		l.Errorw("读取绑定邮箱失败", logx.Field("user-id", userID))
		out.Resp = l.failure("订阅操作失败", errcode.InternalError, errcode.SiteSubscriptionFail)
		return out
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 254 || !strings.EqualFold(email, strings.TrimSpace(in.GetEmail())) {
		out.Resp = l.failure("请使用账号已验证的邮箱", errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
		return out
	}
	changed, err := l.repo.SetSubscription(l.ctx, email, subscribed)
	if err != nil {
		// SQL 错误可能含邮箱，不写入日志。
		l.Errorw("保存订阅状态失败",
			logx.Field("user-id", userID),
			logx.Field("subscribed", subscribed),
		)
		out.Resp = l.failure("订阅操作失败", errcode.InternalError, errcode.SiteSubscriptionFail)
		return out
	}
	out.Subscribed = subscribed
	out.Changed = changed
	switch {
	case subscribed && changed:
		out.Resp = l.success("订阅成功")
	case subscribed:
		out.Resp = l.success("已订阅，无需重复操作")
	case changed:
		out.Resp = l.success("退订成功")
	default:
		out.Resp = l.success("当前未订阅，无需退订")
	}
	l.Infow("站点订阅请求处理成功",
		logx.Field("user-id", userID),
		logx.Field("subscribed", out.Subscribed),
		logx.Field("changed", out.Changed),
	)
	return out
}

func (l siteOperations) requireModerator() *siterpc.Response {
	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		return l.failure("请先登录账号", errcode.Unauthorized, errcode.SiteFeedbackModerationFail)
	}
	role, err := l.identity.GetUserRole(l.ctx, id)
	if err != nil {
		l.Errorw("查询审核人身份失败", logx.Field("error", err))
		return l.failure("身份校验失败", errcode.InternalError, errcode.SiteFeedbackModerationFail)
	}
	if role != model.RoleAdmin && role != model.RoleSuperAdmin {
		l.Infow("拒绝访问评价审核功能",
			logx.Field("user-id", id),
			logx.Field("role", role),
		)
		return l.failure("仅管理员可审核评价", errcode.Forbidden, errcode.SiteFeedbackModerationFail)
	}
	return nil
}

func feedbackDTO(row model.SiteFeedback) *siterpc.Feedback {
	return &siterpc.Feedback{
		ID:        row.ID,
		ParentID:  row.ParentID,
		RootID:    row.RootID,
		Comment:   row.Comment,
		Status:    int32(row.Status),
		CreatedAt: row.CreatedAt.Unix(),
	}
}

func (l siteOperations) moderate(id int64, approve bool) *siterpc.Response {
	if denied := l.requireModerator(); denied != nil {
		return denied
	}
	if id <= 0 {
		return l.failure("评价 ID 无效", errcode.InvalidParam, errcode.SiteFeedbackInvalid)
	}
	action := l.repo.DeleteFeedback
	message := "评价已删除"
	if approve {
		action, message = l.repo.ApproveFeedback, "评价已通过审核"
	}
	changed, err := action(l.ctx, id)
	if err != nil {
		l.Errorw("评价操作失败",
			logx.Field("feedback-id", id),
			logx.Field("approve", approve),
			logx.Field("error", err),
		)
		return l.failure("评价操作失败", errcode.InternalError, errcode.SiteFeedbackModerationFail)
	}
	if !changed {
		return l.failure("未找到可操作的评价", errcode.NotFound, errcode.SiteFeedbackNotFound)
	}
	l.Infow(message,
		logx.Field("feedback-id", id),
		logx.Field("moderator-id", l.ctxdata.GetUserIDFromContext(l.ctx)),
	)
	return l.success(message)
}

func (l siteOperations) createFeedback(in *siterpc.CreateFeedbackRequest) *siterpc.CreateFeedbackResponse {
	id := l.ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		return &siterpc.CreateFeedbackResponse{
			Resp: l.failure("请先登录账号", errcode.Unauthorized, errcode.SiteFeedbackInvalid),
		}
	}
	comment := strings.TrimSpace(in.GetComment())
	if comment == "" || utf8.RuneCountInString(comment) > 280 || in.GetParentID() < 0 {
		return &siterpc.CreateFeedbackResponse{
			Resp: l.failure("评论须为 1–280 字，父评论 ID 须为非负数", errcode.InvalidParam, errcode.SiteFeedbackInvalid),
		}
	}
	row := &model.SiteFeedback{
		AuthorID: id,
		ParentID: in.GetParentID(),
		Comment:  comment,
	}
	if err := l.repo.CreateFeedback(l.ctx, row); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			l.Infow("回复目标不可用",
				logx.Field("user-id", id),
				logx.Field("parent-id", row.ParentID),
			)
			return &siterpc.CreateFeedbackResponse{
				Resp: l.failure("回复的评论不存在或尚未通过审核", errcode.NotFound, errcode.SiteFeedbackNotFound),
			}
		}
		l.Errorw("保存用户评价失败",
			logx.Field("user-id", id),
			logx.Field("parent-id", row.ParentID),
			logx.Field("error", err),
		)
		return &siterpc.CreateFeedbackResponse{
			Resp: l.failure("评价提交失败", errcode.InternalError, errcode.SiteFeedbackCreateFail),
		}
	}
	l.Infow("提交用户评价成功",
		logx.Field("feedback-id", row.ID),
		logx.Field("parent-id", row.ParentID),
		logx.Field("root-id", row.RootID),
		logx.Field("status", row.Status),
	)
	return &siterpc.CreateFeedbackResponse{
		Feedback: feedbackDTO(*row),
		Resp:     l.success("评价已提交，等待审核"),
	}
}

func (l siteOperations) listFeedback(in *siterpc.ListFeedbackRequest) *siterpc.ListFeedbackResponse {
	out := &siterpc.ListFeedbackResponse{}
	status := model.FeedbackApproved
	if in.GetPending() {
		if denied := l.requireModerator(); denied != nil {
			out.Resp = denied
			return out
		}
		status = model.FeedbackPending
	}
	page, size := in.GetPage(), in.GetPageSize()
	if page < 1 || page > 1000000 || size < 1 || size > 100 || in.GetRootID() < 0 {
		out.Resp = l.failure("分页参数无效", errcode.InvalidParam, errcode.SiteFeedbackInvalid)
		return out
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
			logx.Field("page", page),
			logx.Field("page-size", size),
		)
		out.Resp = l.failure("评价列表查询失败", errcode.InternalError, errcode.SiteFeedbackListFail)
		return out
	}
	out.Feedbacks = make([]*siterpc.Feedback, 0, len(rows))
	for _, row := range rows {
		out.Feedbacks = append(out.Feedbacks, feedbackDTO(row))
	}
	out.TotalCount = total
	out.Resp = l.success("评价列表加载成功")
	return out
}
