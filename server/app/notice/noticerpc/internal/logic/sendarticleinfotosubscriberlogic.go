package logic

import (
	"context"
	"fmt"
	"strings"

	"Noviterra/server/app/notice/noticerpc/internal/svc"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	sendArticleInfoNoticeResponse interface {
		SuccessResponse(resp *noticerpc.Response, msg string) (*noticerpc.Response, error)
		FailResponse(resp *noticerpc.Response,
			msg string, status int32, code int64) (*noticerpc.Response, error)
		FailResponseWithErr(resp *noticerpc.Response, err error) (*noticerpc.Response, error)
	}
	sendArticleInfoEmailSender interface {
		SendTextEmails(emails []string, emailSubject, emailBody string) error
		TextPublishArticleTemplate(title, information string) (string, string)
	}
	sendArticleInfoSubscriptionRepository interface {
		ListSubscriptionEmails(ctx context.Context) ([]string, error)
	}
	SendArticleInfoToSubscriberLogic struct {
		ctx context.Context
		logx.Logger
		noticeResponse         sendArticleInfoNoticeResponse
		emailSender            sendArticleInfoEmailSender
		subscriptionRepository sendArticleInfoSubscriptionRepository
	}
)

func NewSendArticleInfoToSubscriberLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendArticleInfoToSubscriberLogic {
	return &SendArticleInfoToSubscriberLogic{
		ctx:                    ctx,
		Logger:                 logx.WithContext(ctx),
		noticeResponse:         svcCtx.NoticeResponse,
		emailSender:            svcCtx.EmailSender,
		subscriptionRepository: svcCtx.SiteRepository,
	}
}

// 给订阅者发布文章更新邮件
func (l *SendArticleInfoToSubscriberLogic) SendArticleInfoToSubscriber(in *noticerpc.SendArticleInfoToSubscribeRequest) (*noticerpc.Response, error) {
	resp := new(noticerpc.Response)
	if in == nil {
		l.Errorw("发布文章通知：请求参数为空")
		return l.noticeResponse.FailResponse(resp, "文章信息不能为空！",
			errcode.InvalidParam, errcode.Failed)
	}

	title := strings.TrimSpace(in.GetTitle())
	information := strings.TrimSpace(in.GetInformation())
	if title == "" || information == "" {
		l.Errorw("发布文章通知：标题或简介为空")
		return l.noticeResponse.FailResponse(resp, "文章标题和简介不能为空！",
			errcode.InvalidParam, errcode.Failed)
	}

	emails, err := l.subscriptionRepository.ListSubscriptionEmails(l.ctx)
	if err != nil {
		l.Errorw("发布文章通知：读取订阅邮箱失败",
			logx.Field("error", err),
		)
		return l.noticeResponse.FailResponse(resp, "读取订阅邮箱失败！",
			errcode.InternalError, errcode.Failed)
	}
	if len(emails) == 0 {
		l.Infow("发布文章通知：当前没有订阅用户",
			logx.Field("title", title),
		)
		return l.noticeResponse.SuccessResponse(resp, "暂无可发送的订阅邮箱！")
	}

	subject, body := l.emailSender.TextPublishArticleTemplate(title, information)
	if subject == "" || body == "" {
		l.Errorw("发布文章通知：邮件模板内容为空",
			logx.Field("title", title),
		)
		return l.noticeResponse.FailResponse(resp, "文章通知模板生成失败！",
			errcode.InternalError, errcode.Failed)
	}

	if err := l.emailSender.SendTextEmails(emails, subject, body); err != nil {
		l.Errorw("发布文章通知：批量发送邮件失败",
			logx.Field("title", title),
			logx.Field("recipient-count", len(emails)),
			logx.Field("error", err),
		)
		return l.noticeResponse.FailResponse(resp, "文章通知邮件发送失败！",
			errcode.InternalError, errcode.Failed)
	}

	l.Infow("发布文章通知邮件发送成功",
		logx.Field("title", title),
		logx.Field("recipient-count", len(emails)),
	)
	return l.noticeResponse.SuccessResponse(resp,
		fmt.Sprintf("文章更新通知已发送给%d位订阅者！", len(emails)))
}
