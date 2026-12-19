package logic

import (
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"strings"

	"Noviterra/server/app/notice/noticerpc/internal/svc"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	sendSubscribeNoticeResponse interface {
		SuccessResponse(resp *noticerpc.Response, msg string) (*noticerpc.Response, error)
		FailResponse(resp *noticerpc.Response,
			msg string, status int32, code int64) (*noticerpc.Response, error)
		FailResponseWithErr(resp *noticerpc.Response, err error) (*noticerpc.Response, error)
	}
	sendSubscribeNoticeValidate interface {
		ValidateFriendEmail(email string) (string, error)
	}
	sendSubscribeEmailSender interface {
		SendTextEmails(emails []string, emailSubject, emailBody string) error
		TextSubscribeTemplate(t string) (string, string)
	}
	SendSubscribeStatusLogic struct {
		ctx context.Context
		logx.Logger
		noticeValidate sendSubscribeNoticeValidate
		noticeResponse sendSubscribeNoticeResponse
		emailSender    sendSubscribeEmailSender
	}
)

func NewSendSubscribeStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendSubscribeStatusLogic {
	return &SendSubscribeStatusLogic{
		ctx:            ctx,
		Logger:         logx.WithContext(ctx),
		noticeValidate: svcCtx.NoticeValidate,
		noticeResponse: svcCtx.NoticeResponse,
		emailSender:    svcCtx.EmailSender,
	}
}

// 发送订阅状态邮件
func (l *SendSubscribeStatusLogic) SendSubscribeStatus(in *noticerpc.SendSubscribeRequest) (*noticerpc.Response, error) {
	resp := new(noticerpc.Response)

	email, err := l.noticeValidate.ValidateFriendEmail(in.Email)
	if err != nil {
		l.Errorw("发送订阅状态邮件：邮箱校验失败",
			logx.Field("error", err),
		)
		return l.noticeResponse.FailResponseWithErr(resp, err)
	}

	process := strings.TrimSpace(in.Process)
	if process != "Subscribe" && process != "Unsubscribe" {
		l.Errorw("发送订阅状态邮件：处理类型不合法",
			logx.Field("process", process),
		)
		return l.noticeResponse.FailResponse(resp, "信息领域不合法！",
			errcode.InvalidParam, errcode.Failed)
	}

	subject, object := l.emailSender.TextSubscribeTemplate(process)
	if subject == "" || object == "" {
		l.Errorw("发送订阅状态邮件：邮件模板内容为空",
			logx.Field("process", process),
		)
		return l.noticeResponse.FailResponse(resp, "发布信息为空！",
			errcode.InvalidParam, errcode.Failed)
	}

	err = l.emailSender.SendTextEmails([]string{email}, subject, object)
	if err != nil {
		l.Errorw("发送订阅状态邮件失败",
			logx.Field("process", process),
			logx.Field("error", err),
		)
		return l.noticeResponse.FailResponse(resp, "信息发送失败！",
			errcode.InternalError, errcode.Failed)
	}

	l.Infow("发送订阅状态邮件成功",
		logx.Field("process", process),
	)
	return l.noticeResponse.SuccessResponse(resp, "订阅信息发送成功！")
}
